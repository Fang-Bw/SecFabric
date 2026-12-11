import { ScopeEditor } from '../components/scope-editor'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { z } from 'zod'
import { useTranslation } from 'react-i18next'
import type { ColumnDef } from '@tanstack/react-table'
import { Plus } from 'lucide-react'
import { api } from '../lib/api'
import { useMe } from '../lib/auth'
import type { CreatedToken, Items, Token } from '../lib/types'
import { parseSelector, tokenSchema } from '../lib/schemas'
import { formatDate } from '../lib/utils'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import {
  ConfirmDialog,
  ErrorNotice,
  Field,
  FormActions,
  Input,
  PageHeader,
  PermissionMatrix,
  PermissionList,
  SecretDialog,
  Status,
  useAction,
} from '../components/shared'
import { DataTable } from '../components/data-table'
export function TokensPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={t('tokens.title')}
        description={t('tokens.subtitle')}
        actions={
          <Button variant="outline" asChild>
            <Link to="/profile">{t('tokens.personalLink')}</Link>
          </Button>
        }
      />
      <TokenTable admin />
    </>
  )
}
export function TokenTable({ admin = false }: { admin?: boolean }) {
  const { t, i18n } = useTranslation(),
    cache = useQueryClient(),
    [create, setCreate] = useState(false),
    [secret, setSecret] = useState(''),
    [remove, setRemove] = useState<Token | null>(null),
    [detail, setDetail] = useState<Token | null>(null)
  const base = admin ? '/tokens' : '/auth/tokens'
  const query = useQuery({
    queryKey: ['tokens', admin],
    queryFn: () => api<Items<Token>>(base),
  })
  const refresh = () => cache.invalidateQueries({ queryKey: ['tokens'] })
  const columns: ColumnDef<Token>[] = [
    {
      accessorKey: 'name',
      header: t('common.name'),
      enableHiding: false,
      cell: ({ row }) => (
        <Button
          variant="ghost"
          size="sm"
          className="name-link"
          onClick={() => setDetail(row.original)}
        >
          {row.original.name}
        </Button>
      ),
    },
    {
      accessorKey: 'prefix',
      header: t('tokens.prefix'),
      cell: ({ row }) => <code>{row.original.prefix}…</code>,
    },
    ...(admin ? [{ accessorKey: 'userId', header: t('common.owner') }] : []),
    {
      id: 'status',
      header: t('common.status'),
      cell: ({ row }) => (
        <Status
          value={
            row.original.revokedAt
              ? 'revoked'
              : row.original.expiresAt && Date.parse(row.original.expiresAt) <= Date.now()
                ? 'expired'
                : 'active'
          }
        />
      ),
    },
    {
      accessorKey: 'expiresAt',
      header: t('common.expiresAt'),
      cell: ({ row }) =>
        row.original.expiresAt
          ? formatDate(row.original.expiresAt, i18n.language)
          : t('common.never'),
    },
    {
      accessorKey: 'lastUsedAt',
      header: t('common.lastUsedAt'),
      cell: ({ row }) => formatDate(row.original.lastUsedAt, i18n.language),
    },
    {
      id: 'actions',
      header: t('common.actions'),
      enableHiding: false,
      cell: ({ row }) =>
        !row.original.revokedAt && (
          <Button
            variant="ghost"
            size="sm"
            className="danger-text"
            onClick={() => setRemove(row.original)}
          >
            {t('common.revoke')}
          </Button>
        ),
    },
  ]
  return (
    <>
      {!admin && (
        <div className="section-heading">
          <div>
            <h2>{t('profile.tokens')}</h2>
            <p className="muted">{t('profile.tokensHelp')}</p>
          </div>
          <Button size="sm" onClick={() => setCreate(true)}>
            <Plus size={16} />
            {t('tokens.create')}
          </Button>
        </div>
      )}
      <DataTable
        data={query.data?.items ?? []}
        columns={columns}
        loading={query.isPending}
        error={query.error}
        retry={() => void query.refetch()}
      />
      {create && (
        <TokenEditor
          onClose={() => setCreate(false)}
          onSaved={async (result) => {
            setCreate(false)
            setSecret(result.secret)
            await refresh()
          }}
        />
      )}
      {secret && <SecretDialog value={secret} onClose={() => setSecret('')} />}
      {remove && (
        <ConfirmDialog
          action={t('common.revoke')}
          name={remove.name}
          onClose={() => setRemove(null)}
          onConfirm={async () => {
            await api(`${base}/${remove.id}`, 'DELETE')
            await refresh()
          }}
        />
      )}
      {detail && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setDetail(null)
          }}
          title={t('tokens.detail')}
        >
          <dl className="detail-grid">
            <dt>{t('common.name')}</dt>
            <dd>{detail.name}</dd>
            <dt>{t('common.owner')}</dt>
            <dd>{detail.userId}</dd>
            <dt>{t('tokens.prefix')}</dt>
            <dd>
              <code>{detail.prefix}</code>
            </dd>
            <dt>{t('common.createdAt')}</dt>
            <dd>{formatDate(detail.createdAt, i18n.language)}</dd>
            <dt>{t('common.permissions')}</dt>
            <dd>
              <PermissionList permissions={detail.scopes} />
            </dd>
            <dt>{t('common.scope')}</dt>
            <dd>
              <code className="wrap-code">
                {detail.selector ? JSON.stringify(detail.selector) : t('common.unrestricted')}
              </code>
            </dd>
          </dl>
        </Dialog>
      )}
    </>
  )
}
function TokenEditor({
  onClose,
  onSaved,
}: {
  onClose: () => void
  onSaved: (result: CreatedToken) => Promise<void>
}) {
  const { t } = useTranslation(),
    me = useMe(),
    state = useAction()
  const form = useForm<z.infer<typeof tokenSchema>>({
    resolver: zodResolver(tokenSchema),
    defaultValues: { name: '', scopes: [], selector: '', expiresAt: '' },
  })
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('tokens.create')}
      wide
      closable={!state.pending}
    >
      <form
        noValidate
        onSubmit={form.handleSubmit((value) =>
          state.run(async () => {
            const result = await api<CreatedToken>('/auth/tokens', 'POST', {
              name: value.name,
              scopes: value.scopes,
              selector: parseSelector(value.selector),
              ...(value.expiresAt
                ? { expiresAt: new Date(value.expiresAt).toISOString() }
                : {}),
            })
            await onSaved(result)
          }),
        )}
      >
        <ErrorNotice error={state.error} />
        <div className="form-grid">
          <Field label={t('tokens.name')} error={form.formState.errors.name?.message}>
            <Input autoComplete="off" {...form.register('name')} />
          </Field>
          <Field
            label={t('common.expiresAt')}
            hint={t('tokens.expiryHelp')}
            error={form.formState.errors.expiresAt?.message}
          >
            <Input type="datetime-local" {...form.register('expiresAt')} />
          </Field>
        </div>
        <h3 className="field-heading">{t('common.permissions')}</h3>
        <p className="hint">{t('tokens.permissionHelp')}</p>
        <PermissionMatrix
          catalog={me.permissions}
          value={form.watch('scopes')}
          onChange={(value) => form.setValue('scopes', value)}
        />
        <ScopeEditor
          value={form.watch('selector')}
          onChange={(value) => form.setValue('selector', value, { shouldValidate: true })}
          error={form.formState.errors.selector?.message}
        />
        <FormActions pending={state.pending} cancel={onClose} />
      </form>
    </Dialog>
  )
}
