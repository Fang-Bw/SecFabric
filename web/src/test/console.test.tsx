import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import App from '../App'
import i18n from '../lib/i18n'
import type { User, Role, Binding, Token, Session, AuditEvent } from '../lib/types'
const stamp = '2026-10-01T00:00:00Z'
const admin: User = {
  id: 1,
  username: 'admin',
  displayName: 'Administrator',
  email: 'admin@example.test',
  status: 'active',
  mustChangePassword: false,
  createdAt: stamp,
  updatedAt: stamp,
  lastLoginAt: stamp,
}
const alice: User = {
  ...admin,
  id: 2,
  username: 'alice',
  displayName: 'Alice',
  email: 'alice@example.test',
}
const role: Role = {
  id: 3,
  name: 'auditor',
  displayName: 'Audit team',
  description: 'Read logs',
  builtin: false,
  permissions: ['audit:read'],
  createdAt: stamp,
  updatedAt: stamp,
}
const token: Token = {
  id: 9,
  userId: 1,
  name: 'Automation',
  prefix: 'sfp_fake',
  scopes: ['audit:read'],
  selector: null,
  expiresAt: null,
  lastUsedAt: null,
  revokedAt: null,
  createdAt: stamp,
}
const session: Session = {
  id: 8,
  ip: '127.0.0.1',
  userAgent: 'Test browser',
  createdAt: stamp,
  lastSeenAt: stamp,
  expiresAt: '2099-01-01T00:00:00Z',
  revokedAt: null,
  current: false,
}
const audit: AuditEvent = {
  id: 1,
  ts: stamp,
  actorKind: 'user',
  actorId: 1,
  actorName: 'admin',
  action: 'user.create',
  resourceKind: 'user',
  resourceId: '2',
  result: 'success',
  detail: { username: 'alice' },
  ip: '127.0.0.1',
  requestId: 'trace-audit',
  prevHash: '',
  hash: 'fake-hash',
}
let currentUser: User
let permissions: string[],
  users: User[],
  bindings: Binding[],
  tokens: Token[],
  requests: { path: string; method: string; body: Record<string, unknown> }[],
  failDeleteBinding: boolean
beforeEach(async () => {
  await i18n.changeLanguage('en')
  localStorage.setItem('secfabric-language', 'en')
  currentUser = { ...admin }
  permissions = ['user:manage', 'role:manage', 'token:manage', 'audit:read']
  users = [admin, alice]
  bindings = []
  tokens = []
  requests = []
  failDeleteBinding = false
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(String(input), 'http://localhost')
      const path = url.pathname.replace('/api/v1', '')
      const method = init?.method ?? 'GET'
      const body = init?.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : {}
      requests.push({ path: url.pathname + url.search, method, body })
      if (path === '/auth/me')
        return Response.json({
          user: currentUser,
          permissions,
          scope: { all: true, selectors: [] },
        })
      if (path === '/auth/password-policy') return Response.json({minLength:12,maxLength:1024,commonPasswords:['password123456']})
      if (path === '/role-binding-user') return Response.json({id:2,username:'alice',displayName:'Alice'})
      if (path === '/users/2/overview') return Response.json({sessions:2,tokens:1})
      if (path === '/auth/login')
        return Response.json({ user: currentUser, sessionId: 8, expiresAt: '2099-01-01T00:00:00Z' })
      if (path === '/auth/change-password') {
        currentUser = { ...currentUser, mustChangePassword: false }
        return Response.json({ ok: true })
      }
      if (path === '/permissions')
        return Response.json({
          items: ['user:manage', 'role:manage', 'token:manage', 'audit:read'],
        })
      if (path === '/users' && method === 'POST') {
        users.push({ ...alice, id: 4, username: String(body.username) })
        return Response.json({ user: users[2], temporaryPassword: 'fake-one-time-user-password' })
      }
      if (path === '/users')
        return Response.json({ items: users, total: users.length, page: 1, pageSize: 20 })
      if (path === '/users/2' && method === 'GET') return Response.json(alice)
      if (path === '/users/2' && method === 'PATCH') {
        users[1] = { ...alice, ...body }
        return Response.json(users[1])
      }
      if (path === '/users/2/reset-password')
        return Response.json({ user: alice, temporaryPassword: 'fake-reset-password' })
      if (path === '/roles' && method === 'POST') return Response.json({ ...role, id: 5, ...body })
      if (path === '/roles')
        return Response.json({
          items: [
            role,
            { ...role, id: 1, name: 'admin', displayName: 'Administrator', builtin: true },
          ],
        })
      if (path === '/users/2/bindings' && method === 'POST') {
        const binding = {
          id: bindings.length + 10,
          userId: 2,
          roleId: Number(body.roleId),
          scope: body.scope as Binding['scope'],
          createdAt: stamp,
        }
        bindings.push(binding)
        return Response.json(binding)
      }
      if (path === '/users/2/bindings') return Response.json({ items: bindings })
      if (path.startsWith('/bindings/') && method === 'DELETE') {
        if (failDeleteBinding)
          return Response.json(
            { code: 'SF_CONFLICT', message: 'Delete blocked', requestId: 'partial-id' },
            { status: 409 },
          )
        bindings = bindings.filter((b) => b.id !== Number(path.split('/').pop()))
        return Response.json({ ok: true })
      }
      if (path === '/auth/tokens' && method === 'POST') {
        tokens = [token]
        return Response.json({ token, secret: 'sfp_fake-once-only-secret' })
      }
      if (path === '/auth/tokens' || path === '/tokens') return Response.json({ items: tokens })
      if (path === '/auth/sessions') return Response.json({ items: [session] })
      if (path === '/audit/verify') return Response.json({ ok: true, checked: 17, brokenAt: 0 })
      if (path === '/audit')
        return Response.json({ items: [audit], total: 1, page: 1, pageSize: 20 })
      return Response.json({ ok: true })
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())
function mount(path: string) {
  const query = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={query}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return userEvent.setup()
}

it('restores theme and document language on a fresh login page', async () => {
  localStorage.setItem('secfabric-theme', 'dark')
  document.documentElement.classList.remove('dark')
  document.documentElement.lang = ''
  mount('/login')
  expect(await screen.findByRole('heading', { name: 'Sign in to SecFabric' })).toBeVisible()
  expect(document.documentElement).toHaveClass('dark')
  expect(document.documentElement.lang).toBe('en')
  localStorage.removeItem('secfabric-theme')
})

it('translates audit results in the Chinese interface', async () => {
  await i18n.changeLanguage('zh-CN')
  mount('/audit')
  expect(await screen.findByRole('cell', { name: '成功' })).toBeVisible()
})

it('labels builtin role inspection as read-only viewing', async () => {
  const user = mount('/roles')
  const row = await screen.findByRole('row', { name: /Administrator/ })
  await user.click(within(row).getByRole('button', { name: 'View' }))
  expect(await screen.findByRole('dialog', { name: 'View role' })).toBeVisible()
})
it('renders only permitted navigation and guards direct forbidden routes', async () => {
  permissions = ['audit:read']
  mount('/users')
  expect(await screen.findByRole('heading', { name: 'Access denied', level: 1 })).toBeVisible()
  expect(screen.queryByRole('link', { name: 'Users' })).not.toBeInTheDocument()
  expect(screen.getByRole('link', { name: 'Audit' })).toBeVisible()
  expect(requests.some((r) => r.path === '/api/v1/users')).toBe(false)
})
it('creates a user and clears the one-time password when the dialog closes', async () => {
  const user = mount('/users')
  await user.click(await screen.findByRole('button', { name: 'Create user' }))
  await user.type(screen.getByLabelText('Username'), 'new.user')
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(await screen.findByText('fake-one-time-user-password')).toBeVisible()
  expect(requests.find((r) => r.method === 'POST' && r.path === '/api/v1/users')?.body).toEqual({
    username: 'new.user',
    displayName: '',
    email: '',
    password: '',
  })
  await user.click(screen.getByRole('button', { name: 'I saved it' }))
  expect(screen.queryByText('fake-one-time-user-password')).not.toBeInTheDocument()
  expect(JSON.stringify(localStorage)).not.toContain('fake-one-time-user-password')
})
it('edits user status and requires confirmation before deleting', async () => {
  const user = mount('/users')
  const row = await screen.findByRole('row', { name: /alice/ })
  await user.click(within(row).getByRole('button', { name: 'Edit' }))
  await user.selectOptions(screen.getByLabelText('Status'), 'disabled')
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(requests.some((r) => r.method === 'PATCH')).toBe(false)
  await user.click(await screen.findByRole('button', { name: 'Confirm' }))
  await waitFor(() =>
    expect(requests.some((r) => r.method === 'PATCH' && r.body.status === 'disabled')).toBe(true),
  )
  await user.click(
    within(screen.getByRole('row', { name: /alice/ })).getByRole('button', { name: 'Delete' }),
  )
  expect(requests.some((r) => r.method === 'DELETE')).toBe(false)
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Confirm' }))
  await waitFor(() =>
    expect(requests.some((r) => r.path === '/api/v1/users/2' && r.method === 'DELETE')).toBe(true),
  )
})
it('lets role-only managers bind by exact username and edits scopes replacement-first', async () => {
  permissions = ['role:manage']
  bindings = [{ id: 7, userId: 2, roleId: 3, scope: null, createdAt: stamp }]
  const user = mount('/roles')
  await user.click(await screen.findByRole('button', { name: 'Manage bindings' }))
  await user.type(screen.getByLabelText('Enter exact username'), 'alice')
  await user.click(screen.getByRole('button', { name: 'Load bindings' }))
  await user.click(await screen.findByRole('button', { name: 'Edit scope' }))
  await user.click(screen.getByText('Advanced JSON'))
  await user.click(screen.getByLabelText('Scope JSON'))
  await user.paste('{"labels":{"zone":["boundary"]}}')
  await user.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() =>
    expect(requests.some((r) => r.path === '/api/v1/bindings/7' && r.method === 'DELETE')).toBe(
      true,
    ),
  )
  const writes = requests.filter((r) => ['POST', 'DELETE'].includes(r.method))
  expect(writes.map((r) => r.method)).toEqual(['POST', 'DELETE'])
  expect(writes[0].body).toEqual({ roleId: 3, scope: { labels: { zone: ['boundary'] } } })
  expect(requests.some((r) => r.path === '/api/v1/users')).toBe(false)
})
it('reports partial binding replacement without hiding the surviving bindings', async () => {
  permissions = ['role:manage']
  bindings = [{ id: 7, userId: 2, roleId: 3, scope: null, createdAt: stamp }]
  failDeleteBinding = true
  const user = mount('/roles')
  await user.click(await screen.findByRole('button', { name: 'Manage bindings' }))
  await user.type(screen.getByLabelText('Enter exact username'), 'alice')
  await user.click(screen.getByRole('button', { name: 'Load bindings' }))
  await user.click(await screen.findByRole('button', { name: 'Edit scope' }))
  await user.click(screen.getByText('Advanced JSON'))
  await user.click(screen.getByLabelText('Scope JSON'))
  await user.paste('{"labels":{"zone":["edge"]}}')
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(
    await screen.findByText(/Replacement created, but the old binding could not be removed/),
  ).toBeVisible()
  expect(screen.getByText(/partial-id/)).toBeVisible()
  expect(screen.getAllByRole('button', { name: 'Edit scope' })).toHaveLength(2)
  failDeleteBinding = false
  await user.click(
    within(screen.getByRole('row', { name: /^7 / })).getByRole('button', {
      name: 'Remove binding',
    }),
  )
  await user.click(screen.getByRole('button', { name: 'Confirm' }))
  await waitFor(() =>
    expect(
      screen.queryByText(/Replacement created, but the old binding could not be removed/),
    ).not.toBeInTheDocument(),
  )
  expect(screen.getAllByRole('button', { name: 'Edit scope' })).toHaveLength(1)
})
it('creates personal tokens with selected scopes and clears the displayed secret', async () => {
  permissions = ['audit:read']
  const user = mount('/profile')
  await user.click(await screen.findByRole('button', { name: 'Create token' }))
  await user.type(screen.getByLabelText('Token name'), 'Automation')
  await user.click(screen.getByRole('checkbox', { name: /audit:read/ }))
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(await screen.findByText('sfp_fake-once-only-secret')).toBeVisible()
  expect(
    requests.find((r) => r.path === '/api/v1/auth/tokens' && r.method === 'POST')?.body,
  ).toEqual({ name: 'Automation', scopes: ['audit:read'], selector: null })
  await user.click(screen.getByRole('button', { name: 'I saved it' }))
  expect(screen.queryByText('sfp_fake-once-only-secret')).not.toBeInTheDocument()
  await user.click(
    within(screen.getByRole('row', { name: /Test browser/ })).getByRole('button', {
      name: 'Revoke',
    }),
  )
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Confirm' }))
  await waitFor(() =>
    expect(
      requests.some((r) => r.path === '/api/v1/auth/sessions/8' && r.method === 'DELETE'),
    ).toBe(true),
  )
})
it('filters audit records, opens details and presents hash verification', async () => {
  const user = mount('/audit')
  await screen.findByTitle('user.create')
  await user.type(screen.getByLabelText('Username'), 'admin')
  await user.click(screen.getByRole('button', { name: 'Apply filters' }))
  await waitFor(() => expect(requests.some((r) => r.path.includes('actorName=admin'))).toBe(true))
  await user.click(screen.getByRole('button', { name: 'Details' }))
  expect(await screen.findByText(/trace-audit/)).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Close' }))
  await user.click(screen.getByRole('button', { name: 'Verify chain' }))
  expect(await screen.findByText(/17 records checked/)).toBeVisible()
})
it('creates a custom role with grouped selected permissions and protects builtins', async () => {
  const user = mount('/roles')
  await user.click(await screen.findByRole('button', { name: 'Create role' }))
  await user.type(screen.getByLabelText('Role name'), 'new-role')
  await user.click(screen.getByRole('checkbox', { name: /audit:read/ }))
  await user.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() =>
    expect(requests.find((r) => r.path === '/api/v1/roles' && r.method === 'POST')?.body).toEqual({
      name: 'new-role',
      displayName: '',
      description: '',
      permissions: ['audit:read'],
    }),
  )
  const builtin = screen.getByRole('row', { name: /admin.*Built-in/ })
  expect(within(builtin).queryByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
})
it('keeps self password recovery on the change-password flow', async () => {
  mount('/users')
  const row = await screen.findByRole('row', { name: /admin.*Administrator/ })
  expect(within(row).queryByRole('button', { name: 'Reset password' })).not.toBeInTheDocument()
})
it('searches the command palette and explains no matching destinations', async () => {
  const user = mount('/')
  await screen.findByRole('heading', { name: 'Overview', level: 1 })
  await user.click(screen.getByRole('button', { name: /Search pages/ }))
  await user.type(screen.getByRole('combobox', { name: 'Search pages and actions…' }), 'not-a-page')
  expect(await screen.findByText('No matching pages')).toBeVisible()
})
it('validates a user form before sending credentials', async () => {
  const user = mount('/users')
  await user.click(await screen.findByRole('button', { name: 'Create user' }))
  await user.type(screen.getByLabelText('Username'), 'invalid name')
  await user.click(screen.getByRole('button', { name: 'Save' }))
  expect(await screen.findByText(/Use 1–64 letters/)).toBeVisible()
  expect(requests.some((r) => r.method === 'POST')).toBe(false)
})
it('resets another user only after confirmation and displays the temporary password once', async () => {
  const user = mount('/users')
  await user.click(
    within(await screen.findByRole('row', { name: /alice/ })).getByRole('button', {
      name: 'Reset password',
    }),
  )
  expect(requests.some((r) => r.path.endsWith('/reset-password'))).toBe(false)
  await user.click(screen.getByRole('button', { name: 'Confirm' }))
  expect(await screen.findByText('fake-reset-password')).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'I saved it' }))
  expect(screen.queryByText('fake-reset-password')).not.toBeInTheDocument()
})
it('lets token-only managers inspect and revoke by stable owner ID', async () => {
  permissions = ['token:manage']
  tokens = [{ ...token, userId: 472 }]
  const user = mount('/tokens')
  expect(await screen.findByRole('cell', { name: '472' })).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Revoke' }))
  await user.click(screen.getByRole('button', { name: 'Confirm' }))
  await waitFor(() =>
    expect(requests.some((r) => r.path === '/api/v1/tokens/9' && r.method === 'DELETE')).toBe(true),
  )
  expect(requests.some((r) => r.path.includes('/users'))).toBe(false)
})
it('signs in, enforces the initial password change, then shows the overview and signs out', async () => {
  currentUser.mustChangePassword = true
  const user = mount('/login')
  await user.type(screen.getByLabelText('Username'), 'admin')
  await user.type(screen.getByLabelText('Password'), 'fake-initial-password')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))
  await screen.findByRole('heading', { name: 'Change your password' })
  await user.type(screen.getByLabelText('Current password'), 'fake-initial-password')
  await user.type(screen.getByLabelText('New password'), 'fake-changed-password')
  await user.type(screen.getByLabelText('Confirm password'), 'fake-changed-password')
  await user.click(screen.getByRole('button', { name: 'Change password' }))
  expect(await screen.findByRole('heading', { name: 'Overview', level: 1 })).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Account menu' }))
  await user.click(await screen.findByRole('menuitem', { name: 'Sign out' }))
  expect(await screen.findByRole('heading', { name: 'Sign in to SecFabric' })).toBeVisible()
  expect(requests.find((r) => r.path === '/api/v1/auth/change-password')?.body).toEqual({
    currentPassword: 'fake-initial-password',
    newPassword: 'fake-changed-password',
  })
})

it.each([
  ['en', 'Read audit log', 'Create role'],
  ['zh-CN', '查看审计日志', '创建角色'],
])('localizes role permission names in %s and retains secondary codes', async (language, label, create) => {
  await i18n.changeLanguage(language)
  const user = mount('/roles')
  await user.click(await screen.findByRole('button', { name: create }))
  const checkbox = await screen.findByRole('checkbox', { name: `${label} audit:read` })
  expect(checkbox).toBeVisible()
  expect(within(checkbox.closest('label')!).getByText('audit:read').tagName).toBe('CODE')
})

it.each([
  ['en', 'Read audit log', 'Create token'],
  ['zh-CN', '查看审计日志', '创建 Token'],
])('localizes token scope selection in %s', async (language, label, create) => {
  await i18n.changeLanguage(language)
  const user = mount('/profile')
  await user.click(await screen.findByRole('button', { name: create }))
  expect(await screen.findByRole('checkbox', { name: `${label} audit:read` })).toBeVisible()
})

it.each([
  ['en', 'Read audit log', 'My permissions'],
  ['zh-CN', '查看审计日志', '我的权限'],
])('shows readable current-user permissions in %s', async (language, label, title) => {
  await i18n.changeLanguage(language)
  mount('/profile')
  const section = (await screen.findByRole('heading', { name: title })).closest('section')!
  expect(within(section).getByText(label)).toBeVisible()
  expect(within(section).getByText('audit:read').tagName).toBe('CODE')
})

it.each([
  ['en', 'Read audit log'],
  ['zh-CN', '查看审计日志'],
])('localizes stored token permissions in %s', async (language, label) => {
  await i18n.changeLanguage(language)
  tokens = [token]
  const user = mount('/tokens')
  await user.click(await screen.findByRole('button', { name: 'Automation' }))
  expect(within(await screen.findByRole('dialog')).getByText(label)).toBeVisible()
})

it.each([
  ['en', 'Combined from your assigned roles'],
  ['zh-CN', '由已分配角色的权限合并而成'],
])('explains the effective permission count in %s', async (language, explanation) => {
  await i18n.changeLanguage(language)
  mount('/')
  expect(await screen.findByText(explanation)).toBeVisible()
})

it('links usernames to a detail page with bindings and credential overview', async()=>{
 const user=mount('/users')
 const link=await screen.findByRole('link',{name:'alice'})
 expect(link).toHaveAttribute('href','/iam/users/2')
 await user.click(link)
 expect(await screen.findByRole('heading',{name:'alice',level:1})).toBeVisible()
 expect(await screen.findByText('Active sessions')).toBeVisible()
 expect(await screen.findByText('Active API tokens')).toBeVisible()
 expect(await screen.findByRole('button',{name:'Add binding'})).toBeVisible()
 expect(screen.getByRole('button',{name:'Reset password'})).toBeVisible()
})
it('shows password rules before typing and sends initial roles atomically',async()=>{
 const user=mount('/users')
 await user.click(await screen.findByRole('button',{name:'Create user'}))
 expect(screen.getByText('At least 12 characters')).toBeVisible()
 await user.type(screen.getByLabelText('Username'),'new.person')
 await user.type(screen.getByLabelText('Password'),'x')
 expect(screen.getByRole('button',{name:'Save'})).toBeDisabled()
 await user.clear(screen.getByLabelText('Password'))
 await user.type(screen.getByLabelText('Password'),'fake-correct-passphrase')
 await user.click(screen.getByRole('checkbox',{name:'Administrator'}))
 await user.click(screen.getByRole('checkbox',{name:'Audit team'}))
 await user.click(screen.getByRole('button',{name:'Save'}))
 await screen.findByText('fake-one-time-user-password')
 expect(requests.find(r=>r.method==='POST'&&r.path==='/api/v1/users')?.body.roleIds).toEqual([1,3])
})
it('searches users for managers who also have user management and confirms identity',async()=>{
 const user=mount('/roles')
 await user.click(await screen.findByRole('button',{name:'Manage bindings'}))
 await user.type(screen.getByLabelText('Search username'),'ali')
 await user.click(await screen.findByRole('button',{name:'alice · Alice'}))
 expect(await screen.findByRole('button',{name:'Add binding'})).toBeVisible()
 expect(requests.some(r=>r.path==='/api/v1/role-binding-user?username=alice')).toBe(true)
})
