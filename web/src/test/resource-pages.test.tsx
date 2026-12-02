import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import App from '../App'
import i18n from '../lib/i18n'
const stamp = '2026-10-01T00:00:00Z'
const pkg = {
  id: 1,
  name: 'demo-firewall',
  version: '1.0.0',
  displayName: { en: 'Demo firewall', zh: '演示防火墙' },
  vendor: 'secfabric',
  product: 'demo',
  deviceTypes: ['firewall'],
  license: 'Apache-2.0',
  redistributable: false,
  source: { kind: 'native' },
  digest: 'fake-digest',
  status: 'active',
  importedAt: stamp,
}
const schema = {
  type: 'object',
  required: ['base_url', 'username', 'password'],
  properties: {
    base_url: { type: 'string', format: 'uri', title: 'Device URL' },
    username: { type: 'string', title: 'Username' },
    password: { type: 'string', title: 'Password', 'x-sf-secret': true },
  },
}
const operation = {
  id: 'system.info',
  title: { en: 'System information' },
  kind: 'readonly',
  risk: 'L0',
  input: { type: 'object', properties: {} },
  output: { type: 'object' },
  sourceRef: '',
}
const detail = {
  ...pkg,
  manifest: { metadata: { name: pkg.name } },
  operations: [operation],
  bindings: [
    {
      capability: 'device.health',
      steps: [{ id: 'info', operation: 'system.info' }],
      output: {},
    },
  ],
  credentials: schema,
  authType: 'session',
  tests: { success: true, cases: [{ name: 'system info', status: 'PASS' }] },
  readme: '# Demo documentation',
  conversionReport: '',
}
const device = {
  id: 1,
  name: 'demo-fw-1',
  packageName: 'demo-firewall',
  packageVersion: '1.0.0',
  labels: { zone: 'boundary' },
  config: { base_url: 'http://127.0.0.1:9999', username: 'demo' },
  secrets: { password: 'set' },
  enabled: true,
  healthStatus: 'healthy',
  healthMessage: '',
  productVersion: '1.0.0-demo',
  lastCheckedAt: stamp,
  createdAt: stamp,
  updatedAt: stamp,
}
let requests: { path: string; method: string; body: Record<string, unknown> }[]
beforeEach(async () => {
  await i18n.changeLanguage('en')
  requests = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = new URL(String(input), 'http://localhost').pathname.replace(
          '/api/v1',
          '',
        ),
        method = init?.method ?? 'GET',
        body = typeof init?.body === 'string' ? JSON.parse(init.body) : {}
      requests.push({ path, method, body })
      if (path === '/auth/me')
        return Response.json({
          user: {
            id: 1,
            username: 'admin',
            displayName: 'Admin',
            email: '',
            status: 'active',
            mustChangePassword: false,
            createdAt: stamp,
            updatedAt: stamp,
            lastLoginAt: stamp,
          },
          permissions: [
            'device:read',
            'device:write',
            'package:read',
            'package:import',
            'package:manage',
            'query:execute',
            'audit:read',
          ],
          scope: { all: true, selectors: [] },
        })
      if (path === '/packages')
        return Response.json({ items: [pkg], total: 1, page: 1, pageSize: 20 })
      if (path === '/packages/1') return Response.json(detail)
      if (path === '/devices/probe' || path === '/devices/1/probe')
        return Response.json({
          success: true,
          latencyMs: 10,
          productVersion: '1.0.0-demo',
          redacted: false,
          insecureTLS: false,
        })
      if (path === '/devices' && method === 'POST')
        return Response.json({ ...device, id: 2, name: body.name })
      if (path === '/devices')
        return Response.json({
          items: [device],
          total: 1,
          page: 1,
          pageSize: 20,
        })
      if (path === '/devices/1' || path === '/devices/2')
        return Response.json(device)
      if (path.endsWith('/invoke'))
        return Response.json({
          data: { version: '1.0.0-demo' },
          items: null,
          total: 0,
          status: 200,
          latencyMs: 10,
          pages: 1,
          truncated: false,
          insecureTLS: false,
          redacted: false,
        })
      if (path === '/capabilities')
        return Response.json({
          items: [
            {
              id: 'blocklist.read',
              title: { en: 'Read blocklist', zh: '读取黑名单' },
              kind: 'readonly',
              risk: 'L0',
              input: {
                type: 'object',
                properties: { target: { type: 'string', title: 'Target' } },
              },
              output: { type: 'object' },
              packageCount: 1,
              deviceCount: 1,
              packages: ['demo-firewall@1.0.0'],
              devices: ['demo-fw-1'],
            },
          ],
        })
      if (path === '/query/capability')
        return Response.json({
          capability: 'blocklist.read',
          summary: { matched: 1, ok: 1, failed: 0, timeout: 0, unsupported: 0 },
          partial: false,
          truncated: false,
          latencyMs: 10,
          results: [
            {
              deviceId: 1,
              deviceName: 'demo-fw-1',
              status: 'ok',
              latencyMs: 10,
              data: { items: [{ target: '192.0.2.99', kind: 'ip', raw: {} }] },
              truncated: false,
              redacted: false,
              insecureTLS: false,
            },
          ],
        })
      return Response.json({ ok: true })
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())
function mount(path: string) {
  render(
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
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}
it('shows package source restriction and all detail tabs', async () => {
  const user = userEvent.setup()
  mount('/packages/1')
  expect(
    await screen.findByRole('heading', { name: 'Demo firewall' }),
  ).toBeInTheDocument()
  expect(screen.getByText('Redistribution prohibited')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: 'Credential fields' }))
  expect(screen.getByText('Password')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: 'README' }))
  expect(screen.getByText('# Demo documentation')).toBeInTheDocument()
})
it('creates a device through schema settings, labels and a successful connection test', async () => {
  const user = userEvent.setup()
  mount('/devices/new')
  await user.selectOptions(
    await screen.findByLabelText('Choose a package'),
    '1',
  )
  await user.type(screen.getByLabelText('Name'), 'new-firewall')
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.type(
    await screen.findByLabelText('Device URL'),
    'http://127.0.0.1:9999',
  )
  await user.type(screen.getByLabelText('Username'), 'demo')
  await user.type(screen.getByLabelText('Password'), 'fake-form-password')
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.click(screen.getByRole('button', { name: 'Test connection' }))
  expect(await screen.findByText('Connection successful')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() =>
    expect(
      requests.find((r) => r.path === '/devices' && r.method === 'POST')?.body,
    ).toMatchObject({
      name: 'new-firewall',
      config: { base_url: 'http://127.0.0.1:9999' },
      secrets: { password: 'fake-form-password' },
    }),
  )
})
it('runs a query from the workbench and renders merged records', async () => {
  const user = userEvent.setup()
  mount('/query')
  await user.click(await screen.findByRole('button', { name: 'Run query' }))
  expect(await screen.findByText('192.0.2.99')).toBeInTheDocument()
  expect(
    requests.find((r) => r.path === '/query/capability')?.body,
  ).toMatchObject({
    capability: 'blocklist.read',
    selector: { labels: {}, deviceIds: [] },
  })
})
it('invokes a readonly operation from the saved device console', async () => {
  const user = userEvent.setup()
  mount('/devices/1')
  await user.click(
    await screen.findByRole('tab', { name: 'Operation console' }),
  )
  await user.click(screen.getByRole('button', { name: 'Run operation' }))
  await waitFor(() =>
    expect(requests.some((r) => r.path.endsWith('/system.info/invoke'))).toBe(
      true,
    ),
  )
  expect(
    within(screen.getByRole('tabpanel')).getByText('"1.0.0-demo"'),
  ).toBeInTheDocument()
})
it('browses capability support and schemas', async () => {
  mount('/capabilities')
  expect(
    await screen.findByRole('heading', { name: 'Read blocklist' }),
  ).toBeInTheDocument()
  expect(screen.getByText('demo-firewall@1.0.0')).toBeInTheDocument()
  expect(screen.getByText('Input schema')).toBeInTheDocument()
})

it('maps server credential validation back to the configuration step', async () => {
  const originalFetch = globalThis.fetch
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input).endsWith('/devices') && init?.method === 'POST') {
        return Response.json(
          {
            code: 'SF_CREDENTIAL_SCHEMA',
            message: 'Invalid credentials',
            details: { fields: { password: 'schema.invalid' } },
            requestId: 'fake-request',
          },
          { status: 400 },
        )
      }
      return originalFetch(input, init)
    }),
  )
  const user = userEvent.setup()
  mount('/devices/new')
  await user.selectOptions(
    await screen.findByLabelText('Choose a package'),
    '1',
  )
  await user.type(screen.getByLabelText('Name'), 'bad-schema')
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.type(
    await screen.findByLabelText('Device URL'),
    'http://127.0.0.1:9999',
  )
  await user.type(screen.getByLabelText('Username'), 'demo')
  await user.type(screen.getByLabelText('Password'), 'fake-password')
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.click(screen.getByRole('button', { name: 'Next' }))
  await user.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() =>
    expect(screen.getByLabelText('Password')).toHaveAttribute(
      'aria-invalid',
      'true',
    ),
  )
  expect(screen.getByText('Invalid value')).toBeInTheDocument()
})

it('previews device type and package state filters before running a query', async () => {
  const user = userEvent.setup()
  mount('/query')
  expect(await screen.findByText('1 matching devices')).toBeInTheDocument()
  await user.selectOptions(screen.getByLabelText('Device types'), 'waf')
  expect(screen.getByText('0 matching devices')).toBeInTheDocument()
  await user.selectOptions(screen.getByLabelText('Device types'), 'firewall')
  expect(screen.getByText('1 matching devices')).toBeInTheDocument()
})

it('shows the defining package for a custom capability without devices', async () => {
  const originalFetch = globalThis.fetch
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).endsWith('/capabilities')) return Response.json({ items: [{
      id: 'x-chaitin.waf.attack_log.read', kind: 'readonly', risk: 'L0',
      title: { en: 'Read attack logs', zh: '查询攻击日志' }, input: {}, output: {},
      sourcePackages: [{ id: 42, name: 'chaitin-safeline-v1-0-0', version: '1.0.0' }], packages: [], devices: [], packageCount: 0, deviceCount: 0,
    }] })
    return originalFetch(input, init)
  }))
  mount('/capabilities')
  expect(await screen.findByRole('heading', { name: 'Read attack logs' })).toBeInTheDocument()
  expect(screen.getByText('Source packages')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'chaitin-safeline-v1-0-0@1.0.0' })).toHaveAttribute('href', '/packages/42')
})

it('separates generated request checks from manual package tests', async () => {
  const originalFetch = globalThis.fetch
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).endsWith('/packages/1')) return Response.json({ ...detail, tests: {
      success: true, generated: 1, manual: 1, cases: [
        { name: 'Generated request', tags: ['generated'], status: 'PASS' },
        { name: 'Manual behavior', tags: [], status: 'PASS' },
      ],
    } })
    return originalFetch(input, init)
  }))
  mount('/packages/1')
  await userEvent.setup().click(await screen.findByRole('tab', { name: 'Test report' }))
  expect(screen.getByText('Generated checks: 1')).toBeInTheDocument()
  expect(screen.getByText('Manual cases: 1')).toBeInTheDocument()
  expect(screen.getByText('Generated checks validate request construction only; business semantics remain unverified.')).toBeInTheDocument()
})

it('distinguishes operational status from connectivity and explains an unsupported package', async () => {
  mount('/devices/1')
  await userEvent.click(await screen.findByRole('tab', { name: 'Operational status' }))
  expect(await screen.findByText('This package does not provide device.status.read.')).toBeVisible()
  expect(requests.some((r) => r.path === '/query/capability')).toBe(false)
})
it('fetches operational status only for this device and refreshes real values', async () => {
  const original = fetch
  let cpu = 25
  vi.stubGlobal('fetch', vi.fn(async (url, init) => {
    if (String(url).endsWith('/packages/1')) return Response.json({ ...detail, bindings: [...detail.bindings, { capability: 'device.status.read', steps: [], output: {} }] })
    if (String(url).endsWith('/query/capability')) {
      const body = JSON.parse(String(init?.body))
      expect(body).toMatchObject({ capability: 'device.status.read', selector: { deviceIds: [1] }, input: {} })
      return Response.json({ capability: body.capability, results: [{ deviceId: 1, status: 'ok', data: { cpu, memory: 45, disk: 10, sessions: 321, uptime: 3600, version: 'demo-v2', ha: { mode: 'active-passive', status: 'active' }, license: { status: 'valid' }, interfaces: [] } }], summary: { ok: 1 } })
    }
    return original(url, init)
  }))
  mount('/devices/1')
  await userEvent.click(await screen.findByRole('tab', { name: 'Operational status' }))
  expect(await screen.findByText('25%')).toBeVisible()
  expect(screen.getByText('321')).toBeVisible()
  expect(screen.getByText('demo-v2')).toBeVisible()
  expect(screen.getByText('active-passive')).toBeVisible()
  cpu = 30
  await userEvent.click(screen.getByRole('button', { name: 'Refresh status' }))
  expect(await screen.findByText('30%')).toBeVisible()
})
it('localizes device-status failures and permits retry', async () => {
  await i18n.changeLanguage('zh-CN')
  const original = fetch
  vi.stubGlobal('fetch', vi.fn(async (url, init) => {
    if (String(url).endsWith('/packages/1')) return Response.json({ ...detail, bindings: [{ capability: 'device.status.read' }] })
    if (String(url).endsWith('/query/capability')) return Response.json({ results: [{ deviceId: 1, status: 'error', error: { code: 'SF_DEVICE_UNREACHABLE', message: 'raw upstream failure' } }] })
    return original(url, init)
  }))
  mount('/devices/1')
  await userEvent.click(await screen.findByRole('tab', { name: '运行状态' }))
  expect(await screen.findByRole('alert')).toBeVisible()
  expect(screen.queryByText('raw upstream failure')).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: '刷新状态' })).toBeEnabled()
})
