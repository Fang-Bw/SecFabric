import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import { ArrowUpRight } from 'lucide-react'
import { useMe } from '../lib/auth'
import { allDevices } from '../lib/resources'
import { Button } from './ui/button'
import { ErrorNotice, Loading } from './shared'
import { HealthBadge } from './resource-widgets'
export function DeviceOverview() {
  const { t } = useTranslation(),
    me = useMe(),
    canRead = me.permissions.includes('device:read'),
    query = useQuery({
      queryKey: ['device-options'],
      queryFn: allDevices,
      enabled: canRead,
    })
  if (!canRead) return null
  return (
    <section className="section">
      <div className="section-heading">
        <h2>{t('overview.health')}</h2>
        {me.permissions.includes('query:execute') && (
          <Button asChild variant="outline">
            <Link to="/query">
              {t('overview.start')}
              <ArrowUpRight size={15} />
            </Link>
          </Button>
        )}
      </div>
      <p className="muted">{t('overview.help')}</p>
      {query.isPending ? (
        <Loading />
      ) : query.error ? (
        <ErrorNotice error={query.error} />
      ) : (
        <div className="health-grid">
          {['healthy', 'degraded', 'down', 'unknown'].map((status) => {
            const count = query.data.filter(
              (d) => d.healthStatus === status,
            ).length
            const tone =
              count === 0
                ? ''
                : status === 'down'
                  ? 'kpi-alert'
                  : status === 'degraded'
                    ? 'kpi-warn'
                    : ''
            return (
              <Link
                to="/devices"
                className={`card health-stat ${tone}`}
                key={status}
              >
                <HealthBadge status={status} />
                <strong className={count === 0 ? 'kpi-zero' : undefined}>
                  {count}
                </strong>
              </Link>
            )
          })}
        </div>
      )}
    </section>
  )
}
