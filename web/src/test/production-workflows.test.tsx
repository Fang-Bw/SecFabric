import { useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import App from '../App'
import i18n from '../lib/i18n'
import '../data-search/i18n'
import { safeRedirectTarget } from '../pages/auth'
import { sourceCatalog } from '../data-search/api'
import { createTab, investigate, parseDeepLinkSearch } from '../data-search/model'
import { legalSearchPlaceholder } from '../data-search/filters'
import { QuerySelectors } from '../data-search/query-controls'
import { SourceBar } from '../data-search/source-results'
import { ResultsTable } from '../data-search/table'
import { SchemaFields } from '../components/schema-form'
import { DeviceSupport } from '../components/device-support'
import { TokensPage } from '../pages/tokens'
import type { DataField, DataKind, Source, SourceCatalog } from '../data-search/types'

function wrap(ui: React.ReactElement, initialEntries = ['/']) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

function LocationEcho() {
  const loc = useLocation()
  return <div data-testid="loc">{loc.pathname + loc.search}</div>
}

describe('production workflows end-to-end regressions', () => {
  it('validates safe redirect targets and round-trips deep-linked login', async () => {
    expect(safeRedirectTarget('//evil.example')).toBe('/')
    expect(safeRedirectTarget('https://evil.example')).toBe('/')
    expect(safeRedirectTarget('/login')).toBe('/')
    expect(safeRedirectTarget('/data-search?kind=manage_object&excludeInternal=1')).toBe(
      '/data-search?kind=manage_object&excludeInternal=1',
    )

    let signedIn = false
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/auth/me')) {
          if (!signedIn) {
            return Response.json(
              { code: 'SF_UNAUTHENTICATED', message: 'Sign in' },
              { status: 401 },
            )
          }
          return Response.json({
            user: { id: 1, username: 'admin', mustChangePassword: false },
            permissions: ['data:search'],
          })
        }
        if (url.endsWith('/auth/login')) {
          signedIn = true
          return Response.json({
            user: { id: 1, username: 'admin', mustChangePassword: false },
          })
        }
        if (url.endsWith('/data/kinds')) {
          return Response.json({
            items: [
              {
                key: 'manage_object',
                title: { en: 'Managed Objects', zh: '管理对象' },
                reserved: false,
                data_types: [],
                fields: [{ key: 'agent_ip', title: { en: 'Agent IP' }, type: 'IP', tier: 'core', facet: true, default_column: true, operators: ['eq'] }],
              },
            ],
          })
        }
        if (url.endsWith('/data/sources')) {
          return Response.json({ sources: [], total: 0 })
        }
        if (url.endsWith('/data/parse')) {
          return Response.json({ q: '', diagnostics: [], filter: {}, representable: true })
        }
        return Response.json({ items: [] })
      }),
    )

    await i18n.changeLanguage('en')
    wrap(
      <>
        <App />
        <LocationEcho />
      </>,
      ['/data-search?kind=manage_object&excludeInternal=1'],
    )

    const user = userEvent.setup()
    expect(await screen.findByRole('button', { name: 'Sign in' })).toBeVisible()
    expect(screen.getByTestId('loc').textContent).toContain('/login?redirect=')

    await user.type(screen.getByLabelText('Username'), 'admin')
    await user.type(screen.getByLabelText('Password'), 'fake-pass-123')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    await waitFor(() =>
      expect(screen.getByTestId('loc').textContent).toBe(
        '/data-search?kind=manage_object&excludeInternal=1',
      ),
    )
    expect(
      await screen.findByRole('heading', { name: 'Data search' }, { timeout: 5000 }),
    ).toBeVisible()
  })

  it('uses single-request GET /data/sources when permitted only for data:search', async () => {
    const urls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        urls.push(url)
        return Response.json({
          sources: [
            {
              deviceId: 7,
              deviceName: 'Doris-XDR',
              packageName: 'apache-doris',
              packageVersion: '1.1.0',
              vendor: 'apache',
              deviceLabels: { 'sf.role': 'xdr-internal', 'xdr.data_domain': 'prod' },
              healthStatus: 'healthy',
              datasetId: 'doris-hosts',
              kind: 'manage_object',
              dataTypes: ['manage_object_host'],
              timePushdown: false,
              pushdown: { agent_ip: ['eq'] },
              maxRows: 5000,
            },
          ],
          total: 1,
        })
      }),
    )
    const catalog = await sourceCatalog(false)
    expect(catalog).toHaveLength(1)
    expect(catalog[0].vendor).toBe('apache')
    expect(catalog[0].device.labels).toEqual({
      'sf.role': 'xdr-internal',
      'xdr.data_domain': 'prod',
    })
    expect(urls.some((u) => /\/devices|\/packages/.test(u))).toBe(false)
  })

  it('parses deep-link query params, computes legal XDR placeholders and XDR investigations', () => {
    const parsed = parseDeepLinkSearch(
      '?kind=manage_object&dataTypes=manage_object_host&xdr_domain=prod&excludeInternal=1&autorun=1',
    )
    expect(parsed.autorun).toBe(true)
    expect(parsed.spec).toMatchObject({
      kind: 'manage_object',
      dataTypes: ['manage_object_host'],
      selector: {
        labels: { 'xdr.data_domain': 'prod' },
        excludeLabels: { 'sf.role': 'xdr-internal' },
      },
    })

    const xdrFields: DataField[] = [
      { key: 'agent_ip', title: { en: 'Agent IP' }, type: 'IP', tier: 'core', facet: true, default_column: true, operators: ['eq'] },
      { key: 'host_name', title: { en: 'Host' }, type: 'STRING', tier: 'core', facet: true, default_column: true, operators: ['eq'] },
    ]
    expect(legalSearchPlaceholder(xdrFields, 'fallback')).toBe(
      'agent_ip=192.0.2.10 host_name="SRV-01"',
    )

    const xdrKinds: DataKind[] = [
      { key: 'manage_object', title: { en: 'Managed' }, reserved: false, data_types: [], fields: xdrFields },
      { key: 'asset', title: { en: 'Asset' }, reserved: false, data_types: [], fields: xdrFields },
      { key: 'vul', title: { en: 'Vul' }, reserved: false, data_types: [], fields: xdrFields },
      { key: 'detect', title: { en: 'Detect' }, reserved: false, data_types: [], fields: xdrFields },
      { key: 'event', title: { en: 'Event' }, reserved: false, data_types: [], fields: [] },
    ]
    const actions = investigate({ agent_ip: '192.0.2.31', host_name: 'SRV-01' }, xdrKinds)
    expect(actions.filter((a) => a.kind).map((a) => a.kind)).toEqual(
      expect.arrayContaining(['manage_object', 'asset', 'vul', 'detect', 'event']),
    )
  })

  it('filters subtypes by Category, preserves selector on Kind switches, renders quick required filters and RowDetail non-empty toggle', async () => {
    await i18n.changeLanguage('en')
    const kinds: DataKind[] = [
      {
        key: 'asset',
        title: { en: 'Asset' },
        reserved: false,
        categories: [
          { key: 'pkg', title: { en: 'Packages' } },
          { key: 'port', title: { en: 'Ports' } },
        ],
        data_types: [
          { key: 'asset_rpm', category: 'pkg', title: { en: 'RPM' } },
          { key: 'asset_port', category: 'port', title: { en: 'TCP Port' } },
        ],
        fields: [],
      },
      {
        key: 'manage_object',
        title: { en: 'Managed Objects' },
        reserved: false,
        data_types: [],
        fields: [],
      },
    ]
    const sources: SourceCatalog[] = [
      {
        device: {
          id: 10,
          name: 'ThirdParty-EDR',
          packageName: 'edr',
          packageVersion: '1.0.0',
          labels: { 'xdr.data_domain': 'prod' },
          enabled: true,
          healthStatus: 'healthy',
          healthMessage: '',
          productVersion: '',
          lastCheckedAt: null,
          config: {},
          secrets: {},
          createdAt: '',
          updatedAt: '',
        },
        datasets: [],
      },
    ]

    function SelectorHarness() {
      const [tab, setTab] = useState(() =>
        createTab({
          kind: 'asset',
          dataTypes: [],
          selector: {
            deviceIds: [10],
            excludeLabels: { 'sf.role': 'xdr-internal' },
          },
        }),
      )
      return (
        <div>
          <QuerySelectors
            tab={tab}
            kinds={kinds}
            sources={sources}
            limited={false}
            matchedDevices={1}
            onChange={setTab}
          />
          <div data-testid="sel-json">{JSON.stringify(tab.spec.selector)}</div>
        </div>
      )
    }

    const user = userEvent.setup()
    wrap(<SelectorHarness />)
    expect(screen.getByText('1 devices matched')).toBeVisible()

    await user.selectOptions(screen.getByLabelText('Category'), 'pkg')
    expect(screen.getByRole('option', { name: 'RPM' })).toBeInTheDocument()
    expect(screen.queryByRole('option', { name: 'TCP Port' })).not.toBeInTheDocument()

    await user.selectOptions(screen.getByLabelText('Kind'), 'manage_object')
    expect(JSON.parse(screen.getByTestId('sel-json').textContent!)).toEqual({
      deviceIds: [10],
      excludeLabels: { 'sf.role': 'xdr-internal' },
    })

    const added: string[] = []
    wrap(
      <SourceBar
        sources={[
          {
            deviceId: 10,
            deviceName: 'Doris-DW',
            dataset: 'doris-alerts',
            status: 'filter_required',
            errorCode: 'SF_FILTER_REQUIRED',
            requiredFilters: { anyOf: ['agent_ip', 'agent_id'] },
            pushed: [],
            local: {},
            timePushed: true,
            fetched: 0,
            matched: 0,
            truncated: false,
            latencyMs: 3,
            mappingErrors: 2,
            errors: ['mapping failed'],
          } as Source,
        ]}
        onDetail={() => {}}
        onAddFilter={(f) => added.push(f)}
      />,
    )
    expect(screen.getByText('2 mapping errors')).toBeVisible()
    await user.click(screen.getByRole('button', { name: '+ Add agent_ip' }))
    expect(added).toEqual(['agent_ip'])

    const fields: DataField[] = [
      { key: 'host_name', title: { en: 'Host name' }, type: 'STRING', tier: 'core', facet: true, default_column: true, operators: ['eq'] },
      { key: 'empty_col', title: { en: 'Empty field' }, type: 'STRING', tier: 'core', facet: true, default_column: false, operators: ['eq'] },
    ]
    wrap(
      <ResultsTable
        rows={[{ host_name: 'SRV-01', empty_col: '' }]}
        fields={fields}
        columns={['host_name']}
        sort={[]}
        onSort={() => {}}
        capabilities={[]}
        permissions={[]}
        reason=""
        onInvestigate={() => {}}
      />,
    )
    await user.click(screen.getByRole('button', { name: 'Expand row 1' }))
    expect(screen.queryByText('Empty field')).not.toBeInTheDocument()
    await user.click(screen.getByLabelText('Non-empty fields only'))
    expect(screen.getByText('Empty field')).toBeVisible()
  })

  it('polishes SecretField Clear visibility, DeviceSupport search links, and Tokens /profile CTA', async () => {
    await i18n.changeLanguage('en')
    const secretSchema = {
      type: 'object',
      properties: { password: { type: 'string', title: 'Password', 'x-sf-secret': true } },
    }
    const { unmount } = wrap(
      <SchemaFields
        schema={secretSchema}
        value={{}}
        onChange={() => {}}
        errors={{}}
      />,
    )
    expect(screen.queryByRole('button', { name: /Clear/i })).not.toBeInTheDocument()
    unmount()

    wrap(
      <SchemaFields
        schema={secretSchema}
        value={{}}
        onChange={() => {}}
        storedSecrets={{ password: 'set' }}
        errors={{}}
      />,
    )
    expect(screen.getByRole('button', { name: /Clear/i })).toBeVisible()

    wrap(
      <DeviceSupport
        deviceId={42}
        support={{
          capabilities: [],
          datasets: [{ id: 'doris-events', kind: 'event' }],
          unboundOperations: [],
          verification: 'vendor-docs',
          deviceStatus: true,
        }}
      />,
    )
    const searchLink = screen.getByRole('link', { name: 'Search' })
    expect(searchLink).toHaveAttribute(
      'href',
      '/data-search?kind=event&deviceIds=42&autorun=1',
    )

    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json({ items: [] })),
    )
    wrap(<TokensPage />)
    expect(screen.getByRole('link', { name: 'My tokens & personal API keys' })).toHaveAttribute(
      'href',
      '/profile',
    )
  })

  it('renders result.items and metadata summary in OperationConsole when result.data is null', async () => {
    await i18n.changeLanguage('en')
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/auth/me')) {
          return Response.json({
            user: { id: 1, username: 'admin', mustChangePassword: false },
            permissions: ['device:read', 'package:read', 'query:execute'],
          })
        }
        if (url.endsWith('/devices/42')) {
          return Response.json({
            id: 42,
            name: 'Doris-DW',
            packageName: 'apache-doris',
            packageVersion: '1.1.0',
            labels: {},
            enabled: true,
            healthStatus: 'healthy',
            healthMessage: '',
            productVersion: '2.1.7',
            config: { host: '127.0.0.1' },
            secrets: { password: 'set' },
            createdAt: '2026-10-08T00:00:00Z',
            updatedAt: '2026-10-08T00:00:00Z',
            support: {
              capabilities: [],
              datasets: [],
              unboundOperations: [],
              verification: 'vendor-docs',
              deviceStatus: true,
            },
          })
        }
        if (/\/packages(\?|$)/.test(url)) {
          return Response.json({
            items: [
              { id: 9, name: 'apache-doris', version: '1.1.0', status: 'active' },
            ],
            total: 1,
          })
        }
        if (url.endsWith('/packages/9')) {
          return Response.json({
            id: 9,
            name: 'apache-doris',
            version: '1.1.0',
            operations: [
              {
                id: 'event.logs.query',
                title: { en: 'Query Events' },
                kind: 'readonly',
                input: { type: 'object', properties: {} },
              },
            ],
          })
        }
        if (url.includes('/operations/event.logs.query/invoke') && init?.method === 'POST') {
          return Response.json({
            data: null,
            items: [{ uuid: 'evt-9001', pname: 'bash' }],
            total: 1,
            status: 200,
            latencyMs: 12,
            truncated: false,
            redacted: false,
          })
        }
        return Response.json({ items: [] })
      }),
    )

    const user = userEvent.setup()
    wrap(<App />, ['/devices/42'])
    await user.click(await screen.findByRole('tab', { name: 'Operation console' }, { timeout: 5000 }))
    await user.click(await screen.findByRole('button', { name: 'Run operation' }, { timeout: 5000 }))
    expect(await screen.findByText('Status 200 · 1 items · 12ms')).toBeVisible()
    await user.click(screen.getByRole('button', { name: /0:\s*\{2\}/ }))
    expect(screen.getByText(/evt-9001/)).toBeVisible()
  })
})
