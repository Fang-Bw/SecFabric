import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import { Activity } from 'lucide-react'
import { api } from '../lib/api'
import type { Items } from '../lib/types'
import { localized, type Capability } from '../lib/resources'
import {
  PageHeader,
  ErrorNotice,
  Loading,
  Input,
  Badge,
} from '../components/shared'
import { JsonViewer, RiskBadge } from '../components/resource-widgets'
export function CapabilitiesPage() {
  const { t, i18n } = useTranslation(),
    [selected, setSelected] = useState(''),
    [search, setSearch] = useState(''),
    query = useQuery({
      queryKey: ['capabilities'],
      queryFn: () => api<Items<Capability>>('/capabilities'),
    })
  if (query.isPending) return <Loading />
  if (query.error)
    return (
      <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
    )
  const list = query.data.items.filter((c) =>
      (c.id + ' ' + localized(c.title, i18n.language))
        .toLowerCase()
        .includes(search.toLowerCase()),
    ),
    current = list.find((c) => c.id === selected) ?? list[0]
  return (
    <>
      <PageHeader
        title={t('nav.capabilities')}
        description={t('capabilities.subtitle')}
      />
      <div className="capability-browser">
        <aside className="card capability-list">
          <Input
            aria-label={t('resource.search')}
            placeholder={t('resource.search')}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
          {list.map((c) => (
            <button
              key={c.id}
              className={
                'capability-item ' + (c.id === current?.id ? 'selected' : '')
              }
              onClick={() => setSelected(c.id)}
            >
              <Activity size={18} />
              <span>
                <strong>{localized(c.title, i18n.language, c.id)}</strong>
                <code>{c.id}</code>
              </span>
              <RiskBadge risk={c.risk} />
            </button>
          ))}
        </aside>
        {current && (
          <section className="card capability-detail">
            <div className="result-heading">
              <div>
                <h2>{localized(current.title, i18n.language, current.id)}</h2>
                <code className="muted">{current.id}</code>
              </div>
              <RiskBadge risk={current.risk} />
            </div>
            <Badge tone={current.kind === 'readonly' ? 'good' : 'warning'}>
              {t(
                current.kind === 'readonly'
                  ? 'capabilities.readonly'
                  : 'capabilities.mutation',
              )}
            </Badge>
            {!!current.sourcePackages?.length && (
              <div className="resource-stack">
                <h3>{t('capabilities.sources')}</h3>
                {current.sourcePackages.map((source) => (
                  <Link key={source.id} to={'/packages/' + source.id}>
                    <code>{source.name + '@' + source.version}</code>
                  </Link>
                ))}
              </div>
            )}
            <div className="support-grid">
              <article>
                <h3>
                  {t('capabilities.packages')}{' '}
                  <span>{current.packageCount}</span>
                </h3>
                {current.packages.map((name) => (
                  <code key={name}>{name}</code>
                ))}
              </article>
              <article>
                <h3>
                  {t('capabilities.devices')} <span>{current.deviceCount}</span>
                </h3>
                {current.devices.map((name) => (
                  <span key={name}>{name}</span>
                ))}
              </article>
            </div>
            {current.deviceCount === 0 && (
              <p className="hint">{t('capabilities.noSupport')}</p>
            )}
            <div className="resource-stack">
              <JsonViewer
                key={current.id + 'input'}
                value={current.input}
                label={t('resource.input')}
              />
              <JsonViewer
                key={current.id + 'output'}
                value={current.output}
                label={t('resource.output')}
              />
            </div>
          </section>
        )}
      </div>
    </>
  )
}
