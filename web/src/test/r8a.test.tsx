import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { Layout } from '../components/layout'
import { ChangePage } from '../pages/changes'
import i18n from '../lib/i18n'

const identity = vi.hoisted(() => ({ permissions: [] as string[] }))
vi.mock('../lib/auth', () => ({
  useMe: () => ({
    user: { id: 2, username: 'reviewer' },
    permissions: identity.permissions,
    scope: { all: true, selectors: [] },
  }),
}))

beforeEach(async () => {
  await i18n.changeLanguage('en')
  identity.permissions = ['device:read', 'change:read', 'change:approve']
})
afterEach(() => vi.unstubAllGlobals())

function mount() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/changes/7']}>
        <Routes>
          <Route element={<Layout />}>
            <Route path="/changes/:id" element={<ChangePage />} />
            <Route path="/query" element={<h1>Query destination</h1>} />
            <Route path="/profile" element={<h1>Profile destination</h1>} />
          </Route>
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

const change = {
  id: 7,
  capability: 'network.block_ip',
  capabilityTitle: { en: 'Block IP', zh: '封禁 IP' },
  status: 'pending_approval',
  risk: 'L2',
  canApprove: true,
  input: { ip: '192.0.0.0/20' },
  reason: 'Review test incident',
  requesterName: 'operator',
  requesterUserId: 1,
  approvalsRequired: 1,
  createdAt: '2026-10-06T08:00:00Z',
  updatedAt: '2026-10-06T08:00:00Z',
  targetValues: [{ kind: 'ip-or-cidr', value: '192.0.0.0/20' }],
  plan: [],
  targets: [],
  timeline: [],
  approvals: [],
  guards: [],
}

function mockChange(data = change) {
  const fetch = vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/v1/approvals?status=pending') return Response.json({ items: [] })
    if (String(input) === '/api/v1/changes/7') return Response.json(data)
    return Response.json(
      { code: 'SF_FORBIDDEN', message: 'Forbidden', details: {} },
      { status: 403 },
    )
  })
  vi.stubGlobal('fetch', fetch)
  return fetch
}

it.each([
  ['network.block_ip', 'Block IP', '封禁 IP'],
  ['x-secfabric.response', 'Custom response', '自定义响应'],
])(
  'R8a approver reads and switches both title languages for %s without a catalog request',
  async (capability, en, zh) => {
    const fetch = mockChange({
      ...change,
      capability,
      capabilityTitle: { en, zh },
    })
    mount()
    const heading = await screen.findByRole('heading', {
      name: 'Response intent',
    })
    expect(heading.parentElement).toHaveTextContent(en)
    expect(heading.parentElement).not.toHaveTextContent(capability)
    await act(() => i18n.changeLanguage('zh-CN'))
    const chinese = screen.getByRole('heading', { name: '响应意图' })
    expect(chinese.parentElement).toHaveTextContent(zh)
    expect(chinese.parentElement).not.toHaveTextContent(capability)
    expect(
      fetch.mock.calls.every(([url]) => ['/api/v1/changes/7', '/api/v1/approvals?status=pending'].includes(String(url))),
    ).toBe(true)
  },
)

it('R8a command combobox exposes grouped options and executes the keyboard selection', async () => {
  identity.permissions.push('change:create', 'query:execute', 'package:import')
  mockChange()
  mount()
  const user = userEvent.setup()
  await user.keyboard('{Control>}k{/Control}')
  const input = screen.getByRole('combobox', {
    name: 'Search pages and actions…',
  })
  const list = screen.getByRole('listbox')
  expect(input).toHaveFocus()
  expect(input).toHaveAttribute('aria-expanded', 'true')
  expect(input).toHaveAttribute('aria-controls', list.id)
  const actions = within(list).getByRole('group', { name: 'Common actions' })
  expect(within(list).getByRole('group', { name: 'Pages' })).toBeVisible()
  const block = within(actions).getByRole('option', { name: 'Block an IP' })
  const query = within(actions).getByRole('option', { name: 'Run a query' })
  expect(block).toHaveAttribute('aria-selected', 'true')
  expect(input).toHaveAttribute('aria-activedescendant', block.id)
  await user.keyboard('{ArrowDown}')
  expect(query).toHaveAttribute('aria-selected', 'true')
  expect(block).toHaveAttribute('aria-selected', 'false')
  expect(input).toHaveAttribute('aria-activedescendant', query.id)
  expect(input).toHaveFocus()
  await user.keyboard('{ArrowUp}')
  expect(block).toHaveAttribute('aria-selected', 'true')
  await user.keyboard('{ArrowDown}{Enter}')
  expect(
    await screen.findByRole('heading', { name: 'Query destination' }),
  ).toBeVisible()
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})

it('R8a command filtering clears missing active options and retains permission scoped mouse navigation', async () => {
  mockChange()
  mount()
  const user = userEvent.setup()
  await user.keyboard('{Meta>}k{/Meta}')
  const input = screen.getByRole('combobox')
  expect(
    screen.queryByRole('group', { name: 'Common actions' }),
  ).not.toBeInTheDocument()
  expect(
    screen.queryByRole('option', { name: 'Block an IP' }),
  ).not.toBeInTheDocument()
  await user.type(input, 'no-such-page')
  expect(screen.queryByRole('option')).not.toBeInTheDocument()
  expect(input).not.toHaveAttribute('aria-activedescendant')
  await user.keyboard('{ArrowDown}{ArrowUp}{Enter}')
  expect(screen.getByRole('dialog')).toBeVisible()
  await user.clear(input)
  await user.type(input, 'profile')
  const option = screen.getByRole('option', { name: 'Profile' })
  expect(option).toHaveAttribute('aria-selected', 'true')
  expect(input).toHaveAttribute('aria-activedescendant', option.id)
  await user.click(option)
  expect(
    await screen.findByRole('heading', { name: 'Profile destination' }),
  ).toBeVisible()
})
