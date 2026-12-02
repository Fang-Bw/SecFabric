import '../components/identity.css'
import { Link, useParams } from 'react-router-dom'
import { PasswordRules, usePasswordPolicy, passwordRules } from '../components/password-rules'
import { roleText } from '../lib/identity-i18n'
import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { z } from 'zod'
import { useTranslation } from 'react-i18next'
import type { ColumnDef } from '@tanstack/react-table'
import { Plus, Search } from 'lucide-react'
import { api, queryString } from '../lib/api'
import { useMe } from '../lib/auth'
import type { Page, User, UserCredential, Role, Items } from '../lib/types'
import { userSchema, profileSchema } from '../lib/schemas'
import { formatDate } from '../lib/utils'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import {
  Badge,
  ConfirmDialog,
  ErrorNotice,
  Field,
  FormActions,
  Input,
  Loading,
  PageHeader,
  SecretDialog,
  Status,
  useAction,
} from '../components/shared'
import { DataTable, Pagination } from '../components/data-table'
import { Permission } from '../components/permission'
import { BindingPanel } from './bindings'
export function UsersPage() {
  const { t, i18n } = useTranslation(),
    cache = useQueryClient(),
    me = useMe()
  const [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20),
    [search, setSearch] = useState(''),
    [keyword, setKeyword] = useState('')
  const [editor, setEditor] = useState<User | 'new' | null>(null),
    [secret, setSecret] = useState(''),
    [confirm, setConfirm] = useState<{
      user: User
      kind: 'delete' | 'reset'
    } | null>(null)
  const query = useQuery({
    queryKey: ['users', page, pageSize, keyword],
    queryFn: () => api<Page<User>>('/users' + queryString({ page, pageSize, keyword })),
  })
  const refresh = () => cache.invalidateQueries({ queryKey: ['users'] })
  const columns: ColumnDef<User>[] = [
    {
      accessorKey: 'username',
      header: t('auth.username'),
      enableHiding: false,
      cell: ({ row }) => (
        <Link className="name-link" to={`/iam/users/${row.original.id}`}>
          {row.original.username}
        </Link>
      ),
    },
    {
      accessorKey: 'displayName',
      header: t('users.displayName'),
      cell: ({ row }) => row.original.displayName || '—',
    },
    {
      accessorKey: 'email',
      header: t('users.email'),
      cell: ({ row }) => row.original.email || '—',
    },
    {
      accessorKey: 'status',
      header: t('common.status'),
      cell: ({ row }) => <Status value={row.original.status} />,
    },
    {
      accessorKey: 'lastLoginAt',
      header: t('users.lastLogin'),
      cell: ({ row }) => formatDate(row.original.lastLoginAt, i18n.language),
    },
    {
      id: 'actions',
      header: t('common.actions'),
      enableHiding: false,
      cell: ({ row }) => (
        <div className="row-actions">
          <Button variant="outline" size="sm" onClick={() => setEditor(row.original)}>
            {t('common.edit')}
          </Button>
          {row.original.id !== me.user.id && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setConfirm({ user: row.original, kind: 'reset' })}
            >
              {t('users.reset')}
            </Button>
          )}
          {row.original.id !== me.user.id && (
            <Button
              variant="ghost"
              size="sm"
              className="danger-text"
              onClick={() => setConfirm({ user: row.original, kind: 'delete' })}
            >
              {t('common.delete')}
            </Button>
          )}
        </div>
      ),
    },
  ]
  return (
    <>
      <PageHeader
        title={t('users.title')}
        description={t('users.subtitle')}
        actions={
          <Button onClick={() => setEditor('new')}>
            <Plus size={17} />
            {t('users.create')}
          </Button>
        }
      />
      <form
        className="search-form"
        onSubmit={(event) => {
          event.preventDefault()
          setKeyword(search)
          setPage(1)
        }}
      >
        <div className="search-input">
          <Search size={17} />
          <Input
            aria-label={t('users.search')}
            placeholder={t('users.search')}
            value={search}
            maxLength={256}
            onChange={(event) => setSearch(event.target.value)}
          />
        </div>
        <Button variant="outline" type="submit">
          {t('common.search')}
        </Button>
      </form>
      <DataTable
        data={query.data?.items ?? []}
        columns={columns}
        loading={query.isPending}
        error={query.error}
        retry={() => void query.refetch()}
      />
      <Pagination
        page={page}
        pageSize={pageSize}
        total={query.data?.total ?? 0}
        setPage={setPage}
        setPageSize={setPageSize}
      />
      {editor === 'new' && (
        <CreateUserDialog
          onClose={() => setEditor(null)}
          onSaved={async (result) => {
            setEditor(null)
            setSecret(result.temporaryPassword ?? '')
            await refresh()
          }}
        />
      )}
      {editor && editor !== 'new' && (
        <EditUserDialog
          user={editor}
          onClose={() => setEditor(null)}
          onSaved={async () => {
            setEditor(null)
            await refresh()
          }}
        />
      )}
      {confirm && (
        <ConfirmDialog
          action={t(confirm.kind === 'delete' ? 'common.delete' : 'users.reset')}
          name={confirm.user.username}
          description={confirm.kind === 'reset' ? t('users.resetHelp') : undefined}
          onClose={() => setConfirm(null)}
          onConfirm={async () => {
            if (confirm.kind === 'delete') await api(`/users/${confirm.user.id}`, 'DELETE')
            else {
              const result = await api<UserCredential>(
                `/users/${confirm.user.id}/reset-password`,
                'POST',
              )
              setSecret(result.temporaryPassword ?? '')
            }
            await refresh()
          }}
        />
      )}
      {secret && <SecretDialog value={secret} onClose={() => setSecret('')} />}
    </>
  )
}
function CreateUserDialog({
  onClose,
  onSaved,
}: {
  onClose: () => void
  onSaved: (result: UserCredential) => Promise<void>
}) {
  const { t } = useTranslation(),
    state = useAction()
  const form = useForm<z.infer<typeof userSchema>>({
    resolver: zodResolver(userSchema),
    defaultValues: { username: '', displayName: '', email: '', password: '' },
  })
  const me = useMe(),
    policy = usePasswordPolicy(),
    [roleIds, setRoleIds] = useState<number[]>([])
  const roles = useQuery({
    queryKey: ['roles'],
    queryFn: () => api<Items<Role>>('/roles'),
    enabled: me.permissions.includes('role:manage'),
  })
  const password = form.watch('password'),
    username = form.watch('username')
  const invalid =
    Boolean(password) &&
    (!policy.data || passwordRules(username, password, policy.data).length > 0)
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('users.create')}
      closable={!state.pending}
    >
      <form
        noValidate
        onSubmit={form.handleSubmit((value) =>
          state.run(async () => {
            if (!invalid)
              await onSaved(
                await api<UserCredential>('/users', 'POST', {
                  ...value,
                  ...(roleIds.length ? { roleIds } : {}),
                }),
              )
          }),
        )}
      >
        <ErrorNotice error={state.error} />
        <Field label={t('auth.username')} error={form.formState.errors.username?.message}>
          <Input autoComplete="off" {...form.register('username')} />
        </Field>
        <Field
          label={t('users.displayName')}
          error={form.formState.errors.displayName?.message}
        >
          <Input {...form.register('displayName')} />
        </Field>
        <Field label={t('users.email')} error={form.formState.errors.email?.message}>
          <Input type="email" {...form.register('email')} />
        </Field>
        <Field
          label={t('auth.password')}
          error={form.formState.errors.password?.message}
          hint={t('users.passwordHelp')}
        >
          <Input type="password" autoComplete="new-password" {...form.register('password')} />
        </Field>
        <PasswordRules username={username} password={password} policy={policy} optional />
        {me.permissions.includes('role:manage') && (
          <fieldset className="identity-role-list">
            <legend>{t('identity.initialRoles')}</legend>
            <ErrorNotice error={roles.error} onRetry={() => void roles.refetch()} />
            {roles.isPending && <Loading />}
            {roles.data?.items.map((role) => (
              <label className="identity-checkbox-row" key={role.id}>
                <input
                  type="checkbox"
                  checked={roleIds.includes(role.id)}
                  onChange={(event) =>
                    setRoleIds(
                      event.target.checked
                        ? [...roleIds, role.id]
                        : roleIds.filter((id) => id !== role.id),
                    )
                  }
                />
                {roleText(role, t).name}
              </label>
            ))}
          </fieldset>
        )}
        <div className="dialog-actions">
          <Button type="button" variant="outline" disabled={state.pending} onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" disabled={state.pending || invalid}>
            {t(state.pending ? 'common.loading' : 'common.save')}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
function EditUserDialog({
  user,
  onClose,
  onSaved,
}: {
  user: User
  onClose: () => void
  onSaved: () => Promise<void>
}) {
  const { t } = useTranslation(),
    state = useAction()
  const [disable, setDisable] = useState<z.infer<typeof profileSchema> | null>(null)
  async function save(value: z.infer<typeof profileSchema>) {
    await api(`/users/${user.id}`, 'PATCH', value)
    await onSaved()
  }
  const form = useForm<z.infer<typeof profileSchema>>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      displayName: user.displayName,
      email: user.email,
      status: user.status,
    },
  })
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('users.edit')}
      description={user.username}
      closable={!state.pending}
    >
      <form
        noValidate
        onSubmit={form.handleSubmit((value) => {
          if (user.status === 'active' && value.status === 'disabled') {
            setDisable(value)
            return
          }
          return state.run(() => save(value))
        })}
      >
        <ErrorNotice error={state.error} />
        <Field
          label={t('users.displayName')}
          error={form.formState.errors.displayName?.message}
        >
          <Input {...form.register('displayName')} />
        </Field>
        <Field label={t('users.email')} error={form.formState.errors.email?.message}>
          <Input type="email" {...form.register('email')} />
        </Field>
        <Field label={t('common.status')}>
          <select className="input" {...form.register('status')}>
            <option value="active">{t('common.active')}</option>
            <option value="disabled">{t('common.disabled')}</option>
          </select>
        </Field>
        <FormActions pending={state.pending} cancel={onClose} />
      </form>
      {disable && (
        <ConfirmDialog
          action={t('users.disable')}
          name={user.username}
          description={t('users.disableHelp')}
          onClose={() => setDisable(null)}
          onConfirm={() => save(disable)}
        />
      )}
    </Dialog>
  )
}
export function UserDetailPage() {
  const id = Number(useParams().id)
  const { t, i18n } = useTranslation(),
    me = useMe(),
    cache = useQueryClient()
  const query = useQuery({
    queryKey: ['user', id],
    queryFn: () => api<User>(`/users/${id}`),
  })
  const overview = useQuery({
    queryKey: ['user-overview', id],
    queryFn: () => api<{ sessions: number; tokens: number }>(`/users/${id}/overview`),
  })
  const [edit, setEdit] = useState(false),
    [reset, setReset] = useState(false),
    [secret, setSecret] = useState('')
  const refresh = async () => {
    await cache.invalidateQueries({ queryKey: ['user', id] })
    await cache.invalidateQueries({ queryKey: ['users'] })
    await cache.invalidateQueries({ queryKey: ['user-overview', id] })
  }
  if (query.isPending) return <Loading />
  if (query.error)
    return <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
  const user = query.data
  return (
    <>
      <PageHeader
        title={user.username}
        description={t('users.detail')}
        actions={
          <>
            <Button variant="outline" onClick={() => setEdit(true)}>
              {t('common.edit')}
            </Button>
            {user.id !== me.user.id && (
              <Button variant="outline" onClick={() => setReset(true)}>
                {t('users.reset')}
              </Button>
            )}
          </>
        }
      />
      <section className="card identity-detail-card">
        <dl className="detail-grid">
          <dt>{t('common.id')}</dt>
          <dd>{user.id}</dd>
          <dt>{t('auth.username')}</dt>
          <dd>{user.username}</dd>
          <dt>{t('users.displayName')}</dt>
          <dd>{user.displayName || t('common.noData')}</dd>
          <dt>{t('users.email')}</dt>
          <dd>{user.email || t('common.noData')}</dd>
          <dt>{t('common.status')}</dt>
          <dd>
            <Status value={user.status} />
            {user.mustChangePassword && <Badge tone="warning">{t('users.mustChange')}</Badge>}
          </dd>
          <dt>{t('common.createdAt')}</dt>
          <dd>{formatDate(user.createdAt, i18n.language)}</dd>
          <dt>{t('users.lastLogin')}</dt>
          <dd>{formatDate(user.lastLoginAt, i18n.language)}</dd>
        </dl>
      </section>
      <section className="section card identity-detail-card">
        <ErrorNotice error={overview.error} onRetry={() => void overview.refetch()} />
        {overview.isPending ? (
          <Loading />
        ) : (
          overview.data && (
            <dl className="detail-grid">
              <dt>{t('identity.activeSessions')}</dt>
              <dd>{overview.data.sessions}</dd>
              <dt>{t('identity.activeTokens')}</dt>
              <dd>{overview.data.tokens}</dd>
            </dl>
          )
        )}
      </section>
      <Permission permissions={me.permissions} required="role:manage">
        <BindingPanel userId={id} />
      </Permission>
      {edit && (
        <EditUserDialog
          user={user}
          onClose={() => setEdit(false)}
          onSaved={async () => {
            setEdit(false)
            await refresh()
          }}
        />
      )}
      {reset && (
        <ConfirmDialog
          action={t('users.reset')}
          name={user.username}
          description={t('users.resetHelp')}
          onClose={() => setReset(false)}
          onConfirm={async () => {
            const result = await api<UserCredential>(`/users/${id}/reset-password`, 'POST')
            setSecret(result.temporaryPassword ?? '')
            await refresh()
          }}
        />
      )}
      {secret && <SecretDialog value={secret} onClose={() => setSecret('')} />}
    </>
  )
}
