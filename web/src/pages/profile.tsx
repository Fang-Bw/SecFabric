import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router-dom'
import type { ColumnDef } from '@tanstack/react-table'
import { KeyRound } from 'lucide-react'
import { api } from '../lib/api'
import { useMe } from '../lib/auth'
import type { Items, Session } from '../lib/types'
import { formatDate } from '../lib/utils'
import { Button } from '../components/ui/button'
import { Badge, ConfirmDialog, PageHeader, PermissionList, Status } from '../components/shared'
import { DataTable } from '../components/data-table'
import { TokenTable } from './tokens'
export function ProfilePage() {
  const { t, i18n } = useTranslation(),
    me = useMe(),
    cache = useQueryClient(),
    navigate = useNavigate(),
    [remove, setRemove] = useState<Session | null>(null)
  const query = useQuery({
    queryKey: ['sessions'],
    queryFn: () => api<Items<Session>>('/auth/sessions'),
  })
  const columns: ColumnDef<Session>[] = [
    {
      accessorKey: 'userAgent',
      header: t('profile.browser'),
      enableHiding: false,
      cell: ({ row }) => (
        <div className="cell-stack">
          <span className="client-name">{row.original.userAgent || t('common.noData')}</span>
          {row.original.current && <Badge tone="good">{t('common.current')}</Badge>}
        </div>
      ),
    },
    { accessorKey: 'ip', header: t('profile.ip') },
    {
      accessorKey: 'lastSeenAt',
      header: t('profile.lastSeen'),
      cell: ({ row }) => formatDate(row.original.lastSeenAt, i18n.language),
    },
    {
      accessorKey: 'expiresAt',
      header: t('common.expiresAt'),
      cell: ({ row }) => formatDate(row.original.expiresAt, i18n.language),
    },
    {
      id: 'status',
      header: t('common.status'),
      cell: ({ row }) => (
        <Status
          value={
            row.original.revokedAt
              ? 'revoked'
              : Date.parse(row.original.expiresAt) <= Date.now()
                ? 'expired'
                : 'active'
          }
        />
      ),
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
      <PageHeader
        title={t('profile.title')}
        description={t('profile.subtitle')}
        actions={
          <Button asChild variant="outline">
            <Link to="/change-password">
              <KeyRound size={16} />
              {t('auth.change')}
            </Link>
          </Button>
        }
      />
      <section className="card profile-card">
        <div className="profile-avatar">{me.user.username.slice(0, 1).toUpperCase()}</div>
        <div>
          <h2>{me.user.displayName || me.user.username}</h2>
          <p className="muted">
            {me.user.username} · {me.user.email || t('common.noData')}
          </p>
          <div className="profile-meta">
            <Status value={me.user.status} />
            <span className="muted">
              {t('common.id')}: {me.user.id}
            </span>
            <span className="muted">
              {t('common.createdAt')}: {formatDate(me.user.createdAt, i18n.language)}
            </span>
          </div>
        </div>
      </section>
      <section className="section">
        <div className="section-heading">
          <div>
            <h2>{t('profile.sessions')}</h2>
            <p className="muted">{t('profile.sessionsHelp')}</p>
          </div>
        </div>
        <DataTable
          data={query.data?.items ?? []}
          columns={columns}
          loading={query.isPending}
          error={query.error}
          retry={() => void query.refetch()}
        />
      </section>
      <section className="section">
        <TokenTable />
      </section>
      <section className="section" aria-labelledby="my-permissions">
        <div className="section-heading">
          <div>
            <h2 id="my-permissions">{t('profile.permissions')}</h2>
            <p className="muted">{t('home.accessHelp')}</p>
          </div>
        </div>
        <div className="card permissions-card"><PermissionList permissions={me.permissions} /></div>
      </section>
      {remove && (
        <ConfirmDialog
          action={t('common.revoke')}
          name={remove.current ? t('common.current') : `#${remove.id}`}
          onClose={() => setRemove(null)}
          onConfirm={async () => {
            await api(`/auth/sessions/${remove.id}`, 'DELETE')
            if (remove.current) {
              cache.clear()
              navigate('/login', { replace: true })
            } else await cache.invalidateQueries({ queryKey: ['sessions'] })
          }}
        />
      )}
    </>
  )
}
