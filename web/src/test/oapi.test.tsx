import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import App from '../App'
import i18n from '../lib/i18n'

function capabilityEnvelope(capability: string, schemaName: string) {
  return {
    type: 'object',
    required: ['capability'],
    properties: { capability: { type: 'string' }, input: { type: 'object' } },
    oneOf: [
      {
        properties: {
          capability: { const: capability },
          input: { type: 'object' },
        },
        'x-sf-input-normalization': {
          version: 1,
          schema: { $ref: '#/components/schemas/' + schemaName },
        },
      },
    ],
  }
}
const schema = capabilityEnvelope('blocklist.read', 'ReadInput')
const changeSchema = capabilityEnvelope('network.block_ip', 'WriteInput')

const document = {
  openapi: '3.1.0',
  info: { title: 'SecFabric OAPI', version: 'v1' },
  security: [{ bearerAuth: [] }],
  paths: {
    '/oapi/v1/query/capability': {
      post: {
        operationId: 'oAPIQueryCapability',
        requestBody: {
          content: {
            'application/json': {
              schema,
              example: { capability: 'blocklist.read', input: {} },
            },
          },
        },
        responses: {
          '200': {
            description: 'OK',
            content: {
              'application/json': {
                schema: {
                  type: 'object',
                  properties: { summary: { type: 'object' } },
                },
              },
            },
          },
          '403': {
            description: 'Forbidden',
            content: {
              'application/json': {
                schema: { $ref: '#/components/schemas/Error' },
              },
            },
          },
        },
      },
    },
    '/oapi/v1/changes': {
      post: {
        operationId: 'oAPICreateChange',
        requestBody: {
          content: {
            'application/json': {
              schema: changeSchema,
              example: {
                capability: 'network.block_ip',
                input: { ip: '192.0.2.10' },
                reason: 'Example incident',
                ttl: '1h',
              },
            },
          },
        },
        responses: { '200': { description: 'OK' } },
      },
    },
    '/oapi/v1/devices': {
      get: {
        operationId: 'oAPIDevices',
        parameters: [
          {
            name: 'page',
            in: 'query',
            schema: { type: 'integer', default: 1 },
          },
          {
            name: 'pageSize',
            in: 'query',
            schema: { type: 'integer', default: 20 },
          },
        ],
        responses: {
          '200': {
            description: 'OK',
            content: { 'application/json': { schema: { type: 'object' } } },
          },
        },
      },
    },
    '/oapi/v1/openapi.json': {
      get: {
        operationId: 'oAPIOpenAPI',
        security: [],
        responses: { '200': { description: 'OK' } },
      },
    },
  },
  components: {
    schemas: {
      Error: { type: 'object', properties: { requestId: { type: 'string' } } },
      ReadInput: {
        type: 'object',
        required: ['limit'],
        properties: {
          limit: { type: 'integer', minimum: 1, maximum: 100, default: 20 },
        },
        additionalProperties: false,
      },
      WriteInput: {
        type: 'object',
        required: ['ip', 'reason', 'ttl'],
        properties: {
          ip: { type: 'string', format: 'ipv4' },
          reason: { type: 'string', minLength: 1 },
          ttl: { type: 'string', enum: ['1h', '24h'], default: '1h' },
        },
        additionalProperties: false,
      },
    },
  },
}
let response: () => Promise<Response>
let requests: { path: string; init?: RequestInit }[]
beforeEach(async () => {
  await i18n.changeLanguage('en')
  requests = []
  response = async () => Response.json(document)
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input)
      requests.push({ path, init })
      if (path === '/api/v1/auth/me')
        return Response.json({
          user: {
            id: 1,
            username: 'reader',
            displayName: 'Reader',
            mustChangePassword: false,
          },
          permissions: [],
        })
      if (path === '/oapi/v1/openapi.json') return response()
      throw new Error('Unexpected path: ' + path)
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())
function show() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/api-docs']}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

it('loads public OpenAPI without sending credentials and opens request and response schemas', async () => {
  show()
  await userEvent.click(
    await screen.findByRole('button', {
      name: 'POST /oapi/v1/query/capability',
    }),
  )
  const detail = screen.getByRole('region', {
    name: 'POST /oapi/v1/query/capability',
  })
  expect(within(detail).getByText('Request body')).toBeVisible()
  await userEvent.click(
    within(detail).getByRole('button', { name: 'Request schema' }),
  )
  expect(
    within(detail).getByRole('region', { name: 'Request schema' }),
  ).toHaveTextContent('oneOf')
  await userEvent.click(
    within(detail).getByRole('button', { name: '403 response schema' }),
  )
  expect(
    within(detail).getByRole('region', { name: '403 response schema' }),
  ).toHaveTextContent('requestId')
  const request = requests.find((r) => r.path === '/oapi/v1/openapi.json')
  expect(request?.init?.credentials).toBe('omit')
  expect(request?.init?.headers).toBeUndefined()
})

it('copies a runnable curl using the current origin, token placeholder and JSON body', async () => {
  const user = userEvent.setup()
  show()
  await user.click(
    await screen.findByRole('button', {
      name: 'POST /oapi/v1/query/capability',
    }),
  )
  const detail = screen.getByRole('region', {
    name: 'POST /oapi/v1/query/capability',
  })
  await user.click(within(detail).getByRole('button', { name: 'Copy curl' }))
  expect(await navigator.clipboard.readText()).toContain(
    window.location.origin + '/oapi/v1/query/capability',
  )
  expect(await navigator.clipboard.readText()).toContain(
    'Authorization: Bearer ${SF_API_TOKEN}',
  )
  expect(await navigator.clipboard.readText()).toContain(
    '"capability": "blocklist.read"',
  )
  expect(within(detail).getByRole('button', { name: 'Copied' })).toBeVisible()
})

it('includes GET defaults in curl and omits Authorization for the public document', async () => {
  const user = userEvent.setup()
  show()
  await user.click(
    await screen.findByRole('button', { name: 'GET /oapi/v1/devices' }),
  )
  let detail = screen.getByRole('region', { name: 'GET /oapi/v1/devices' })
  expect(detail).not.toHaveTextContent('x-sf-input-normalization.schema')
  await user.click(within(detail).getByRole('button', { name: 'Copy curl' }))
  expect(await navigator.clipboard.readText()).toContain(
    '/oapi/v1/devices?page=1&pageSize=20',
  )
  await user.click(
    screen.getByRole('button', { name: 'GET /oapi/v1/openapi.json' }),
  )
  detail = screen.getByRole('region', { name: 'GET /oapi/v1/openapi.json' })
  await user.click(within(detail).getByRole('button', { name: 'Copy curl' }))
  expect(await navigator.clipboard.readText()).not.toContain('Authorization')
})

it('keeps the title visible during loading and recovers from a document failure', async () => {
  let reject!: (error: Error) => void
  response = () =>
    new Promise((_resolve, failure) => {
      reject = failure
    })
  show()
  expect(
    await screen.findByRole('heading', { name: 'Open API', level: 1 }),
  ).toBeVisible()
  expect(screen.getByRole('status')).toBeVisible()
  reject(new Error('fake-server-secret-do-not-show'))
  expect(await screen.findByRole('alert')).toBeVisible()
  expect(
    screen.queryByText('fake-server-secret-do-not-show'),
  ).not.toBeInTheDocument()
  response = async () => Response.json(document)
  await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
  expect(
    await screen.findByRole('button', { name: 'GET /oapi/v1/devices' }),
  ).toBeVisible()
})

it('provides translated empty search guidance and clipboard failure feedback', async () => {
  const user = userEvent.setup()
  await i18n.changeLanguage('zh-CN')
  show()
  await user.click(
    await screen.findByRole('button', { name: 'GET /oapi/v1/devices' }),
  )
  vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(
    new Error('denied'),
  )
  await user.click(screen.getByRole('button', { name: '复制 curl' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('无法复制')
  await user.type(
    screen.getByRole('textbox', { name: '搜索接口' }),
    'missing-endpoint',
  )
  expect(await screen.findByText('未找到匹配接口')).toBeVisible()
  await user.click(screen.getByRole('button', { name: '清除搜索' }))
  await waitFor(() =>
    expect(
      screen.getByRole('button', { name: 'GET /oapi/v1/devices' }),
    ).toBeVisible(),
  )
})

it.each([
  ['en', '/oapi/v1/query/capability', 'ReadInput'],
  ['en', '/oapi/v1/changes', 'WriteInput'],
  ['zh-CN', '/oapi/v1/query/capability', 'ReadInput'],
  ['zh-CN', '/oapi/v1/changes', 'WriteInput'],
])(
  'explains input normalization and resolves the full capability schema for %s %s',
  async (language, path, schemaName) => {
    await i18n.changeLanguage(language)
    show()
    await userEvent.click(
      await screen.findByRole('button', { name: 'POST ' + path }),
    )
    const detail = screen.getByRole('region', { name: 'POST ' + path })
    const hint = within(detail).getByText(
      language === 'en'
        ? /For input, the standard request schema checks only that it is an object/
        : /标准请求结构仅检查 input 是否为对象/,
    )
    expect(hint).toBeVisible()
    expect(hint).toHaveTextContent('x-sf-input-normalization.schema')
    expect(hint).toHaveTextContent(
      language === 'en' ? 'after server-side defaults' : '服务端补默认值后验证',
    )
    expect(hint).toHaveTextContent(
      language === 'en'
        ? 'top-level reason and ttl are merged before defaults and validation'
        : '写操作先合并顶层 reason／ttl，再补默认值并验证',
    )
    const title = language === 'en' ? 'Request schema' : '请求结构'
    await userEvent.click(within(detail).getByRole('button', { name: title }))
    const expanded = within(detail).getByRole('region', { name: title })
    const displayed = JSON.parse(expanded.textContent ?? '{}')
    const normalization = displayed.oneOf[0]['x-sf-input-normalization']
    expect(displayed.oneOf[0].properties.input).toEqual({ type: 'object' })
    expect(normalization.version).toBe(1)
    expect(normalization.schema).toEqual(
      document.components.schemas[schemaName as 'ReadInput' | 'WriteInput'],
    )
    expect(normalization.schema).not.toHaveProperty('$ref')
  },
)
