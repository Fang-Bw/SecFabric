import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api } from '../lib/api'
import { useMe } from '../lib/auth'
import type { Items, Page } from '../lib/types'
import type { Change } from '../lib/governance'
import { ChangeTable } from '../pages/changes'
import { ErrorNotice, Loading } from './shared'
export function ChangeOverview() {
  const { t } = useTranslation(),
    me = useMe(),
    canRead = me.permissions.includes('change:read'),
    canApprove = me.permissions.includes('change:approve')
  const changes = useQuery({
      queryKey: ['overview-changes'],
      queryFn: () => api<Page<Change>>('/changes?pageSize=5'),
      enabled: canRead,
      refetchInterval: 5000,
    }),
    drift = useQuery({
      queryKey: ['overview-drift'],
      queryFn: () => api<Page<Change>>('/changes?drift=true&pageSize=1'),
      enabled: canRead,
      refetchInterval: 5000,
    }),
    pending = useQuery({
      queryKey: ['approvals'],
      queryFn: () => api<Items<Change>>('/approvals?status=pending'),
      enabled: canApprove,
      refetchInterval: 5000,
    }),
    active = useQuery({
      queryKey: ['overview-active'],
      queryFn: async () => {
        const counts = await Promise.all(
          ['approved', 'applying', 'verifying', 'rolling_back'].map((status) =>
            api<Page<Change>>('/changes?status=' + status + '&pageSize=1'),
          ),
        )
        return counts.reduce((sum, p) => sum + p.total, 0)
      },
      enabled: canRead,
      refetchInterval: 5000,
    })
  if (!canRead && !canApprove) return null
  return (
    <section className="section">
      <ErrorNotice
        error={changes.error ?? drift.error ?? pending.error ?? active.error}
      />
      <div className="stats-grid">
        {canApprove && (
          <Link
            className={`card stat-card ${(pending.data?.items.length ?? 0) > 0 ? 'kpi-warn' : ''}`}
            to="/changes?tab=pending"
          >
            <span>{t('governance.pendingMine')}</span>
            <strong
              className={
                (pending.data?.items.length ?? 0) === 0 ? 'kpi-zero' : undefined
              }
            >
              {pending.data?.items.length ?? '—'}
            </strong>
          </Link>
        )}
        {canRead && (
          <>
            <Link className="card stat-card" to="/changes?tab=all">
              <span>{t('governance.active')}</span>
              <strong className={(active.data ?? 0) === 0 ? 'kpi-zero' : undefined}>
                {active.data ?? '—'}
              </strong>
            </Link>
            <Link
              className={`card stat-card ${(drift.data?.total ?? 0) > 0 ? 'kpi-alert' : ''}`}
              to="/changes?tab=all"
            >
              <span>{t('governance.driftAlerts')}</span>
              <strong
                className={(drift.data?.total ?? 0) === 0 ? 'kpi-zero' : undefined}
              >
                {drift.data?.total ?? '—'}
              </strong>
            </Link>
          </>
        )}
      </div>
      {canRead && (
        <div className="section">
          <h2>{t('governance.recent')}</h2>
          {changes.isPending ? (
            <Loading />
          ) : (
            <ChangeTable rows={changes.data?.items ?? []} hideToolbar />
          )}
        </div>
      )}
    </section>
  )
}
