import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { z } from 'zod'
import { useTranslation } from 'react-i18next'
import type { ColumnDef } from '@tanstack/react-table'
import { Plus } from 'lucide-react'
import { api } from '../lib/api'
import { useMe } from '../lib/auth'
import { ScopeEditor } from '../components/scope-editor'
import { roleText } from '../lib/identity-i18n'
import type { Binding, Items, Role, User, Page } from '../lib/types'
import { bindingSchema, parseSelector } from '../lib/schemas'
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
  useAction,
} from '../components/shared'
import { DataTable } from '../components/data-table'
export function BindingManager({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation(),
    me = useMe(),
    state = useAction()
  const [input, setInput] = useState(''),
    [user, setUser] = useState<Pick<User, 'id' | 'username' | 'displayName'>>()
  const canSearch = me.permissions.includes('user:manage')
  const search = useQuery({
    queryKey: ['binding-user-search', input],
    enabled: canSearch && input.length > 0,
    queryFn: () =>
      api<Page<User>>('/users?keyword=' + encodeURIComponent(input) + '&pageSize=20'),
  })
  async function resolve(username: string) {
    await state.run(async () =>
      setUser(
        await api<Pick<User, 'id' | 'username' | 'displayName'>>(
          '/role-binding-user?username=' + encodeURIComponent(username),
        ),
      ),
    )
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('roles.manageBindings')}
      wide
    >
      <form
        className="inline-form"
        onSubmit={(event) => {
          event.preventDefault()
          void resolve(input)
        }}
      >
        <Field label={t(canSearch ? 'identity.searchUser' : 'identity.exactUser')}>
          <Input
            value={input}
            onChange={(event) => {
              setInput(event.target.value)
              setUser(undefined)
            }}
          />
        </Field>
        <Button type="submit" disabled={!input || state.pending}>
          {t('roles.loadBindings')}
        </Button>
      </form>
      <ErrorNotice error={state.error || search.error} />
      {canSearch && input && !user && search.isFetching && <Loading />}
      {canSearch && input && !user && search.data && (
        <ul aria-label={t('identity.searchUser')}>
          {search.data.items.map((item) => (
            <li key={item.id}>
              <Button variant="ghost" onClick={() => void resolve(item.username)}>
                {item.username} · {item.displayName}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {user && (
        <>
          <p>
            <strong>{user.username}</strong> · {user.displayName}
          </p>
          <BindingPanel key={user.id} userId={user.id} />
        </>
      )}
    </Dialog>
  )
}
export function BindingPanel({ userId }: { userId: number }) {
  const { t } = useTranslation(),
    cache = useQueryClient()
  const query = useQuery({
    queryKey: ['bindings', userId],
    queryFn: () => api<Items<Binding>>(`/users/${userId}/bindings`),
  })
  const roles = useQuery({
    queryKey: ['roles'],
    queryFn: () => api<Items<Role>>('/roles'),
  })
  const [editor, setEditor] = useState<Binding | 'new' | null>(null),
    [remove, setRemove] = useState<Binding | null>(null),
    [partial, setPartial] = useState<unknown>(null)
  const refresh = () => cache.invalidateQueries({ queryKey: ['bindings', userId] })
  const columns: ColumnDef<Binding>[] = [
    { accessorKey: 'id', header: t('common.id') },
    {
      accessorKey: 'roleId',
      header: t('roles.role'),
      cell: ({ row }) => (
        <span>
          {(roles.data?.items.find((role) => role.id === row.original.roleId) &&
            roleText(
              roles.data.items.find((role) => role.id === row.original.roleId)!,
              t,
            ).name) ??
            `#${row.original.roleId}`}
        </span>
      ),
    },
    {
      id: 'scope',
      header: t('common.scope'),
      cell: ({ row }) =>
        row.original.scope ? (
          <code className="wrap-code">{JSON.stringify(row.original.scope)}</code>
        ) : (
          <Badge>{t('common.unrestricted')}</Badge>
        ),
    },
    {
      id: 'actions',
      header: t('common.actions'),
      enableHiding: false,
      cell: ({ row }) => (
        <div className="row-actions">
          <Button size="sm" variant="ghost" onClick={() => setEditor(row.original)}>
            {t('roles.editScope')}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            className="danger-text"
            onClick={() => setRemove(row.original)}
          >
            {t('roles.removeBinding')}
          </Button>
        </div>
      ),
    },
  ]
  return (
    <section className="section">
      <div className="section-heading">
        <h2>{t('users.bindings')}</h2>
        <Button
          size="sm"
          onClick={() => {
            setPartial(null)
            setEditor('new')
          }}
          disabled={!roles.data}
        >
          <Plus size={15} />
          {t('roles.addBinding')}
        </Button>
      </div>
      <ErrorNotice error={roles.error} onRetry={() => void roles.refetch()} />
      {Boolean(partial) && (
        <div className="notice notice-warning">
          <div>
            <p>{t('roles.partial')}</p>
            <ErrorNotice error={partial} />
          </div>
        </div>
      )}
      <DataTable
        data={query.data?.items ?? []}
        columns={columns}
        loading={query.isPending}
        error={query.error}
        retry={() => void query.refetch()}
        emptyTitle={t('roles.noBindings')}
        emptyHelp={t('roles.noBindingsHelp')}
      />
      {editor && (
        <BindingEditor
          binding={editor === 'new' ? undefined : editor}
          roles={roles.data?.items ?? []}
          onClose={() => setEditor(null)}
          save={async (value) => {
            await api(`/users/${userId}/bindings`, 'POST', {
              roleId: Number(value.roleId),
              scope: parseSelector(value.scope),
            })
            if (editor !== 'new') {
              try {
                await api(`/bindings/${editor.id}`, 'DELETE')
              } catch (error) {
                setPartial(error)
              }
            }
            await refresh()
            setEditor(null)
          }}
        />
      )}
      {remove && (
        <ConfirmDialog
          action={t('roles.removeBinding')}
          name={`#${remove.id}`}
          onClose={() => setRemove(null)}
          onConfirm={async () => {
            await api(`/bindings/${remove.id}`, 'DELETE')
            setPartial(null)
            await refresh()
          }}
        />
      )}
    </section>
  )
}
function BindingEditor({
  binding,
  roles,
  onClose,
  save,
}: {
  binding?: Binding
  roles: Role[]
  onClose: () => void
  save: (value: z.infer<typeof bindingSchema>) => Promise<void>
}) {
  const { t } = useTranslation(),
    state = useAction()
  const form = useForm<z.infer<typeof bindingSchema>>({
    resolver: zodResolver(bindingSchema),
    defaultValues: {
      roleId: binding ? String(binding.roleId) : '',
      scope: binding?.scope ? JSON.stringify(binding.scope, null, 2) : '',
    },
  })
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t(binding ? 'roles.editScope' : 'roles.addBinding')}
      description={binding ? t('roles.scopeEditHelp') : t('identity.scopeHelp')}
      closable={!state.pending}
    >
      <form noValidate onSubmit={form.handleSubmit((value) => state.run(() => save(value)))}>
        <ErrorNotice error={state.error} />
        <Field label={t('roles.role')} error={form.formState.errors.roleId?.message}>
          <select className="input" {...form.register('roleId')} disabled={Boolean(binding)}>
            <option value="">{t('roles.selectRole')}</option>
            {roles.map((role) => (
              <option key={role.id} value={role.id}>
                {roleText(role, t).name} ({role.name})
              </option>
            ))}
          </select>
        </Field>
        <ScopeEditor
          value={form.watch('scope')}
          onChange={(value) => form.setValue('scope', value, { shouldValidate: true })}
          error={form.formState.errors.scope?.message}
        />
        <FormActions pending={state.pending} cancel={onClose} />
      </form>
    </Dialog>
  )
}
