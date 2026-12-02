import { roleText } from '../lib/identity-i18n'
import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { z } from 'zod'
import { useTranslation } from 'react-i18next'
import type { ColumnDef } from '@tanstack/react-table'
import { Plus, Link2 } from 'lucide-react'
import { api } from '../lib/api'
import type { Items, Role } from '../lib/types'
import { roleSchema } from '../lib/schemas'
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
  PermissionMatrix,
  Textarea,
  useAction,
} from '../components/shared'
import { DataTable } from '../components/data-table'
import { BindingManager } from './bindings'
export function RolesPage() {
  const { t } = useTranslation(),
    cache = useQueryClient()
  const query = useQuery({
    queryKey: ['roles'],
    queryFn: () => api<Items<Role>>('/roles'),
  })
  const [editor, setEditor] = useState<Role | 'new' | null>(null),
    [remove, setRemove] = useState<Role | null>(null),
    [bindings, setBindings] = useState(false)
  const refresh = () => cache.invalidateQueries({ queryKey: ['roles'] })
  const columns: ColumnDef<Role>[] = [
    {
      accessorKey: 'name',
      header: t('roles.name'),
      enableHiding: false,
      cell: ({ row }) => (
        <div className="cell-stack">
          <strong>{row.original.name}</strong>
          <span className="muted">{roleText(row.original, t).name}</span>
        </div>
      ),
    },
    {
      accessorKey: 'description',
      header: t('roles.description'),
      cell: ({ row }) => roleText(row.original, t).description,
    },
    {
      id: 'type',
      header: t('roles.type'),
      cell: ({ row }) => (
        <Badge>{t(row.original.builtin ? 'roles.builtin' : 'roles.custom')}</Badge>
      ),
    },
    {
      id: 'permissions',
      header: t('common.permissions'),
      cell: ({ row }) => t('roles.permissionCount', { count: row.original.permissions.length }),
    },
    {
      id: 'actions',
      header: t('common.actions'),
      enableHiding: false,
      cell: ({ row }) => (
        <div className="row-actions">
          <Button variant="ghost" size="sm" onClick={() => setEditor(row.original)}>
            {t(row.original.builtin ? 'common.view' : 'common.edit')}
          </Button>
          {!row.original.builtin && (
            <Button
              variant="ghost"
              size="sm"
              className="danger-text"
              onClick={() => setRemove(row.original)}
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
        title={t('roles.title')}
        description={t('roles.subtitle')}
        actions={
          <>
            <Button variant="outline" onClick={() => setBindings(true)}>
              <Link2 size={16} />
              {t('roles.manageBindings')}
            </Button>
            <Button onClick={() => setEditor('new')}>
              <Plus size={17} />
              {t('roles.create')}
            </Button>
          </>
        }
      />
      <div className="notice notice-neutral">{t('roles.builtinHelp')}</div>
      <DataTable
        data={query.data?.items ?? []}
        columns={columns}
        loading={query.isPending}
        error={query.error}
        retry={() => void query.refetch()}
      />
      {editor && (
        <RoleEditor
          role={editor === 'new' ? undefined : editor}
          onClose={() => setEditor(null)}
          onSaved={async () => {
            setEditor(null)
            await refresh()
          }}
        />
      )}
      {remove && (
        <ConfirmDialog
          action={t('common.delete')}
          name={remove.name}
          onClose={() => setRemove(null)}
          onConfirm={async () => {
            await api(`/roles/${remove.id}`, 'DELETE')
            await refresh()
          }}
        />
      )}
      {bindings && <BindingManager onClose={() => setBindings(false)} />}
    </>
  )
}
function RoleEditor({
  role,
  onClose,
  onSaved,
}: {
  role?: Role
  onClose: () => void
  onSaved: () => Promise<void>
}) {
  const { t } = useTranslation(),
    state = useAction()
  const catalog = useQuery({
    queryKey: ['permissions'],
    queryFn: () => api<Items<string>>('/permissions'),
  })
  const form = useForm<z.infer<typeof roleSchema>>({
    resolver: zodResolver(roleSchema),
    defaultValues: {
      name: role?.name ?? '',
      displayName: role ? roleText(role, t).name : '',
      description: role ? roleText(role, t).description : '',
      permissions: role?.permissions ?? [],
    },
  })
  const selected = form.watch('permissions')
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t(role?.builtin ? 'roles.view' : role ? 'roles.edit' : 'roles.create')}
      description={role?.builtin ? t('roles.builtinHelp') : undefined}
      wide
      closable={!state.pending}
    >
      <form
        noValidate
        onSubmit={form.handleSubmit((value) =>
          state.run(async () => {
            if (role)
              await api(`/roles/${role.id}`, 'PATCH', {
                displayName: value.displayName,
                description: value.description,
                permissions: value.permissions,
              })
            else await api('/roles', 'POST', value)
            await onSaved()
          }),
        )}
      >
        <ErrorNotice error={state.error} />
        <div className="form-grid">
          <Field label={t('roles.name')} error={form.formState.errors.name?.message}>
            <Input readOnly={Boolean(role)} {...form.register('name')} />
          </Field>
          <Field
            label={t('users.displayName')}
            error={form.formState.errors.displayName?.message}
          >
            <Input readOnly={role?.builtin} {...form.register('displayName')} />
          </Field>
        </div>
        <Field
          label={t('roles.description')}
          error={form.formState.errors.description?.message}
        >
          <Textarea readOnly={role?.builtin} {...form.register('description')} />
        </Field>
        <h3 className="field-heading">{t('common.permissions')}</h3>
        {catalog.isPending ? (
          <Loading />
        ) : catalog.error ? (
          <ErrorNotice error={catalog.error} onRetry={() => void catalog.refetch()} />
        ) : (
          <PermissionMatrix
            catalog={catalog.data.items}
            value={selected}
            onChange={(value) => form.setValue('permissions', value)}
            disabled={role?.builtin}
          />
        )}
        {role?.builtin ? (
          <div className="dialog-actions">
            <Button type="button" onClick={onClose}>
              {t('common.close')}
            </Button>
          </div>
        ) : (
          <FormActions pending={state.pending || !catalog.data} cancel={onClose} />
        )}
      </form>
    </Dialog>
  )
}
