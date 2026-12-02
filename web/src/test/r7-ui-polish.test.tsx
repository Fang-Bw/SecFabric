import type { ReactNode } from 'react'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import i18n from '../lib/i18n'
import { ErrorNotice } from '../components/shared'
import { ApiError } from '../lib/api'
import { QueryResults } from '../components/query-results'
import { ProbeNotice, DeviceWizardPage } from '../pages/devices'
import { PackagesPage, PackageImportPage } from '../pages/packages'
import { HomePage } from '../pages/home'
import { AuditPage } from '../pages/audit'
import { Layout } from '../components/layout'
import type { QueryResponse } from '../lib/resources'
const identity = vi.hoisted(() => ({ permissions: [] as string[] }))
vi.mock('../lib/auth', () => ({
  useMe: () => ({
    user: { username: 'admin', displayName: 'Admin' },
    permissions: identity.permissions,
    scope: { all: true, selectors: [] },
  }),
}))
const stamp = '2026-10-01T00:00:00Z'
const pkg = {
  id: 1,
  name: 'demo',
  version: '1.0.0',
  status: 'active',
  displayName: {},
  deviceTypes: [],
  license: 'MIT',
  redistributable: true,
  credentials: { type: 'object', properties: {} },
}
let calls: { url: string; method: string }[]
const failedProbe = {
  success: false,
  latencyMs: 37,
  productVersion: '',
  redacted: false,
  insecureTLS: false,
  error: { code: 'SF_UPSTREAM_AUTH', message: 'raw diagnostic', details: {} },
}
const response: QueryResponse = {
  capability: 'blocklist.read',
  partial: false,
  truncated: false,
  latencyMs: 2,
  summary: { matched: 1, ok: 1, failed: 0, timeout: 0, unsupported: 0 },
  results: [
    {
      deviceId: 1,
      deviceName: 'fw-1',
      status: 'ok',
      latencyMs: 2,
      redacted: false,
      insecureTLS: false,
      truncated: false,
      data: {
        items: [
          {
            target: '192.0.2.1',
            created_at: stamp,
            source: 'manual',
            raw: { secret: 'fake' },
          },
        ],
      },
    },
  ],
}
const outputSchema = {
  type: 'object',
  properties: {
    items: {
      type: 'array',
      items: {
        type: 'object',
        'x-sf-order': ['target', 'source', 'created_at', 'raw'],
        properties: {
          target: { type: 'string', title: 'Target' },
          source: { type: 'string', title: 'Source' },
          created_at: { type: 'string', format: 'date-time', title: 'Created' },
          raw: { type: 'object' },
        },
      },
    },
  },
}
function show(node: ReactNode, path = '/') {
  return render(
    <QueryClientProvider
      client={
        new QueryClient({
          defaultOptions: {
            queries: { retry: false },
            mutations: { retry: false },
          },
        })
      }
    >
      <MemoryRouter initialEntries={[path]}>{node}</MemoryRouter>
    </QueryClientProvider>,
  )
}
beforeEach(async () => {
  await i18n.changeLanguage('en')
  identity.permissions = [
    'device:read',
    'device:write',
    'package:read',
    'package:import',
    'query:execute',
    'change:create',
    'change:read',
    'audit:read',
  ]
  calls = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input),
        path = new URL(url, 'http://localhost').pathname.replace('/api/v1', ''),
        method = init?.method ?? 'GET'
      calls.push({ url, method })
      if (path === '/packages/import')
        return Response.json({
          validation: { errors: [], warnings: [{ message: 'warning' }] },
          tests: {
            generated: 1,
            cases: [
              { name: 'one', status: 'PASS', tags: ['generated'] },
              { name: 'two', status: 'SKIP' },
            ],
          },
        })
      if (path === '/packages/1') return Response.json(pkg)
      if (path === '/packages') return Response.json({ items: [pkg], total: 1 })
      if (path === '/devices/probe') return Response.json(failedProbe)
      if (path === '/devices' && method === 'POST')
        return Response.json({ id: 2 })
      if (path === '/audit')
        return Response.json({
          items: [
            {
              id: 1,
              ts: stamp,
              actorId: 1,
              actorName: 'admin',
              action: 'auth.login',
              result: 'success',
              resourceKind: 'user',
              resourceId: '1',
            },
          ],
          total: 1,
        })
      return Response.json({ items: [], total: 0 })
    }),
  )
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})
it('R7 #9 shares localized errors and collapses raw diagnostics for probes and global notices', async () => {
  render(
    <>
      <ProbeNotice result={failedProbe} />
      <ErrorNotice
        error={
          new ApiError('SF_INPUT_INVALID', 'Invalid IP address', 'request-fake')
        }
      />
    </>,
  )
  expect(
    screen.getByText(
      'Device authentication failed. Check the device credentials.',
    ),
  ).toBeVisible()
  expect(screen.getByText('raw diagnostic')).not.toBeVisible()
  expect(
    screen.getByText('The request parameters do not match the input schema.'),
  ).toBeVisible()
  expect(screen.getByText('Invalid IP address')).not.toBeVisible()
})
it('R7 #10 overview describes governed responses and separates recent changes from statistics', async () => {
  show(<HomePage />)
  expect(
    screen.getByText('Unified queries and governed responses'),
  ).toBeVisible()
  const heading = await screen.findByRole('heading', {
    name: 'Recent changes',
  })
  expect(heading.parentElement).toHaveClass('section')
  expect(
    await screen.findByRole('columnheader', { name: 'Capability' }),
  ).toBeVisible()
})
it('R7 #11 CSV exports the visible localized column order and capability timestamp filename', async () => {
  const user = userEvent.setup()
  let blob: Blob | undefined
  vi.stubGlobal(
    'URL',
    Object.assign(URL, {
      createObjectURL: vi.fn((value: Blob) => {
        blob = value
        return 'blob:fake'
      }),
      revokeObjectURL: vi.fn(),
    }),
  )
  let filename = ''
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    filename = this.download
  })
  render(<QueryResults response={response} outputSchema={outputSchema} />)
  await user.click(screen.getByRole('button', { name: 'Columns' }))
  await user.click(screen.getByRole('menuitemcheckbox', { name: 'Created' }))
  await user.keyboard('{Escape}')
  await user.click(screen.getByRole('button', { name: 'Export CSV' }))
  const text = await new Promise<string>((resolve) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.readAsText(blob!)
  })
  expect(text.split('\r\n')[0]).toBe('"Device","Target","Source"')
  expect(text).toContain('"fw-1","192.0.2.1","manual"')
  expect(filename).toMatch(/^secfabric-blocklist\.read-\d{8}T\d{6}Z\.csv$/)
})
it('R7 #12 formats schema date-time cells in local time with the original on hover', () => {
  render(<QueryResults response={response} outputSchema={outputSchema} />)
  const cell = screen.getByTitle(stamp)
  expect(cell).toHaveTextContent(
    new Intl.DateTimeFormat('en', {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(stamp)),
  )
})
it('R7 #15 summarizes imports hides native file input and offers Done on success', async () => {
  const user = userEvent.setup()
  show(<PackagesPage />)
  await user.click(screen.getByRole('button', { name: 'Import package' }))
  const dialog = screen.getByRole('dialog'),
    file = within(dialog).getByLabelText('Select package file')
  expect(file).toHaveAttribute('hidden')
  await user.upload(file, new File(['fake-package'], 'demo.sfpkg'))
  await user.click(
    within(dialog).getByRole('button', { name: 'Import package' }),
  )
  expect(
    await within(dialog).findByText('Validation: 0 errors · 1 warnings'),
  ).toBeVisible()
  expect(
    within(dialog).getByText(
      'Tests: 1 passed · 0 failed · 1 skipped · 1 generated',
    ),
  ).toBeVisible()
  expect(
    within(dialog).getByText('Original JSON').closest('details'),
  ).not.toHaveAttribute('open')
  await user.click(within(dialog).getByRole('button', { name: 'Done' }))
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})
it('R7 #17 searches by username without user management and localizes action codes', async () => {
  const user = userEvent.setup()
  show(<AuditPage />)
  expect(await screen.findByText('Sign in')).toHaveAttribute(
    'title',
    'auth.login',
  )
  expect(screen.queryByLabelText('Actor ID')).not.toBeInTheDocument()
  await user.type(screen.getByRole('combobox', { name: 'Username' }), 'admin')
  await user.click(screen.getByRole('button', { name: 'Apply filters' }))
  await waitFor(() =>
    expect(calls.some((c) => c.url.includes('actorName=admin'))).toBe(true),
  )
  expect(calls.some((c) => c.url.includes('/users'))).toBe(false)
})
it('R7 #21 asks before saving a failed connection test and displays measured failure duration', async () => {
  const user = userEvent.setup()
  show(<DeviceWizardPage />)
  await user.type(await screen.findByLabelText('Name'), 'failed-fw')
  await user.selectOptions(screen.getByLabelText('Choose a package'), '1')
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Next' })).toBeEnabled(),
  )
  for (let step = 0; step < 3; step++)
    await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.click(screen.getByRole('button', { name: 'Test connection' }))
  expect(await screen.findByText(/37 ms/)).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(
    await screen.findByRole('dialog', {
      name: 'The connection test failed. Save anyway?',
    }),
  ).toBeVisible()
  expect(
    calls.some((c) => c.url.endsWith('/devices') && c.method === 'POST'),
  ).toBe(false)
  await user.click(
    within(screen.getByRole('dialog')).getByRole('button', {
      name: 'Save anyway',
    }),
  )
  await waitFor(() =>
    expect(
      calls.some((c) => c.url.endsWith('/devices') && c.method === 'POST'),
    ).toBe(true),
  )
})
it('R7 #22 command palette offers permission-scoped actions with a direct import entry', async () => {
  const user = userEvent.setup()
  identity.permissions = ['package:read', 'package:import']
  show(<Layout />)
  await user.keyboard('{Meta>}k{/Meta}')
  const dialog = screen.getByRole('dialog')
  expect(
    within(dialog).queryByRole('option', { name: 'Block an IP' }),
  ).not.toBeInTheDocument()
  expect(
    within(dialog).queryByRole('option', { name: 'Run a query' }),
  ).not.toBeInTheDocument()
  expect(
    within(dialog).getByRole('option', { name: 'Import a package' }),
  ).toBeVisible()
})
it('R7 #16 shows protected entry context and current prefix policy with administrator guidance', () => {
  render(
    <>
      <ErrorNotice
        error={
          new ApiError('SF_GUARD_PROTECTED', 'protected target', '', {
            value: '192.0.2.1',
            reason: 'DNS server',
            kind: 'ip',
          })
        }
      />
      <ErrorNotice
        error={
          new ApiError('SF_GUARD_TARGET_BROAD', 'broad target', '', {
            prefix: 8,
            rejectPrefix: 16,
            escalatePrefix: 24,
            family: 'IPv4',
            target: '10.0.0.0/8',
          })
        }
      />
    </>,
  )
  expect(
    screen.getByText('Protected entry: 192.0.2.1 · DNS server'),
  ).toBeVisible()
  expect(
    screen.getByText('IPv4 /8: reject below /16; require approval below /24.'),
  ).toBeVisible()
  expect(
    screen.getByText('An administrator can adjust these limits in Guardrails.'),
  ).toBeVisible()
})
it('R7 #9 uses specific login errors and translates IP validation while retaining original details', async () => {
  await i18n.changeLanguage('zh-CN')
  render(
    <>
      <ErrorNotice
        context="login"
        error={new ApiError('SF_UNAUTHENTICATED', 'Invalid credentials', '')}
      />
      <ErrorNotice
        error={new ApiError('SF_INVALID_ARGUMENT', 'Invalid IP address', '')}
      />
    </>,
  )
  expect(screen.getByText('用户名或密码不正确。')).toBeVisible()
  expect(screen.getByText('请输入有效的 IP 地址。')).toBeVisible()
  expect(screen.getByText('Invalid IP address')).not.toBeVisible()
  expect(screen.queryByText('会话已过期，请重新登录。')).not.toBeInTheDocument()
})
it('R7 #22 exposes all authorized actions and opens import directly from its URL', async () => {
  const user = userEvent.setup()
  const layout = show(<Layout />)
  await user.keyboard('{Meta>}k{/Meta}')
  expect(screen.getByRole('option', { name: 'Block an IP' })).toBeVisible()
  expect(screen.getByRole('option', { name: 'Run a query' })).toBeVisible()
  layout.unmount()
  show(<PackagesPage />, '/packages?action=import')
  expect(screen.getByRole('dialog', { name: 'Import package' })).toBeVisible()
})
it('R7 #12 preserves invalid dates and non-date schema values without crashing', () => {
  const next = structuredClone(response)
  next.results[0].data = {
    items: [{ target: stamp, created_at: 'not-a-date', source: 'manual' }],
  }
  render(<QueryResults response={next} outputSchema={outputSchema} />)
  expect(screen.getByText('not-a-date')).toBeVisible()
  expect(screen.getByText(stamp)).toBeVisible()
  expect(screen.queryByTitle(stamp)).not.toBeInTheDocument()
})
it('R7 #9 localizes password-policy errors instead of showing raw server messages', () => {
  render(
    <ErrorNotice
      error={
        new ApiError('SF_PASSWORD_POLICY', 'Password policy violation', '', {
          rules: ['min_length'],
        })
      }
    />,
  )
  expect(
    screen.getByText(
      'The password does not meet the policy. Check the displayed requirements.',
    ),
  ).toBeVisible()
  expect(screen.getByText('Password policy violation')).not.toBeVisible()
})
it.each(['change.prechecked', 'change.planned', 'change.canceled'])(
  'R7 #17 localizes lifecycle action %s in both languages',
  async (action) => {
    expect(i18n.exists('audit.action.' + action)).toBe(true)
    await i18n.changeLanguage('zh-CN')
    expect(i18n.t('audit.action.' + action)).not.toContain('change.')
  },
)

it('R7 #22 lets an import-only user open the import action without requesting the package list', async () => {
  const user = userEvent.setup()
  identity.permissions = ['package:import']
  show(
    <Routes>
      <Route element={<Layout />}>
        <Route path="/" element={<p>Home fixture</p>} />
        <Route path="/packages" element={<PackageImportPage />} />
      </Route>
    </Routes>,
  )
  await user.keyboard('{Meta>}k{/Meta}')
  await user.click(screen.getByRole('option', { name: 'Import a package' }))
  expect(
    await screen.findByRole('dialog', { name: 'Import package' }),
  ).toBeVisible()
  expect(calls.some((call) => /\/packages(?:\?|$)/.test(call.url))).toBe(false)
  await user.click(
    within(screen.getByRole('dialog')).getAllByRole('button', {
      name: 'Close',
    })[0],
  )
  expect(screen.getByText('Home fixture')).toBeVisible()
})
it('R7 #12 formats legacy blocklist expiry without tightening its nullable string schema', () => {
  const next = structuredClone(response)
  next.results[0].data = {
    items: [
      { target: 'valid-expiry', expiresAt: stamp },
      { target: 'empty-expiry', expiresAt: '' },
      { target: 'null-expiry', expiresAt: null },
      { target: 'invalid-expiry', expiresAt: 'not-a-date' },
    ],
  }
  const legacySchema = {
    type: 'object',
    properties: {
      items: {
        type: 'array',
        items: {
          type: 'object',
          properties: {
            target: { type: 'string' },
            expiresAt: { type: ['string', 'null'] },
          },
        },
      },
    },
  }
  render(<QueryResults response={next} outputSchema={legacySchema} />)
  expect(screen.getByTitle(stamp)).toHaveTextContent(
    new Intl.DateTimeFormat('en', {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(stamp)),
  )
  expect(
    within(screen.getByRole('row', { name: /empty-expiry/ })).getAllByRole(
      'cell',
    )[2].textContent,
  ).toBe('')
  expect(
    within(screen.getByRole('row', { name: /null-expiry/ })).getAllByRole(
      'cell',
    )[2],
  ).toHaveTextContent('null')
  expect(
    within(screen.getByRole('row', { name: /invalid-expiry/ })).getAllByRole(
      'cell',
    )[2],
  ).toHaveTextContent('not-a-date')
})
it('R7 #12 leaves unannotated expiry strings from other capabilities unchanged', () => {
  const next = structuredClone(response)
  next.capability = 'x-vendor.events.read'
  next.results[0].data = { items: [{ expiresAt: stamp }] }
  render(
    <QueryResults
      response={next}
      outputSchema={{
        type: 'object',
        properties: {
          items: {
            type: 'array',
            items: {
              type: 'object',
              properties: { expiresAt: { type: ['string', 'null'] } },
            },
          },
        },
      }}
    />,
  )
  expect(screen.getByText(stamp)).toBeVisible()
  expect(screen.queryByTitle(stamp)).not.toBeInTheDocument()
})
