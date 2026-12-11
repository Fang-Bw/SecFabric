import { useTranslation } from 'react-i18next'
import { AlertCircle, CheckCircle2 } from 'lucide-react'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import { localizedAPIError } from '../lib/api-error'
import type { FilterNode, Source } from './types'

function countConditions(node: FilterNode): number {
  return node.children ? node.children.reduce((n, child) => n + countConditions(child), 0) : node.op ? 1 : 0
}
function groupSources(sources: Source[]): Source[][] {
  const devices = new Map<number, Source[]>()
  for (const source of sources) {
    const datasets = devices.get(source.deviceId) ?? []
    datasets.push(source)
    devices.set(source.deviceId, datasets)
  }
  return [...devices.values()]
}
function summary(sources: Source[]) {
  const first = sources[0]
  return {
    ...first,
    status: sources.every(s => s.status === first.status) ? first.status : sources.some(s => s.status === 'ok') ? 'partialStatus' : 'unavailableStatus',
    fetched: sources.reduce((n, s) => n + s.fetched, 0),
    matched: sources.reduce((n, s) => n + s.matched, 0),
    mappingErrors: sources.reduce((n, s) => n + (s.mappingErrors ?? 0), 0),
    latencyMs: Math.max(...sources.map(s => s.latencyMs)),
    truncated: sources.some(s => s.truncated),
    requiredConfig: [...new Set(sources.flatMap(s => s.requiredConfig ?? []))],
    requiredAllOf: [...new Set(sources.flatMap(s => s.requiredFilters?.allOf ?? []))],
    requiredAnyOf: [...new Set(sources.flatMap(s => s.requiredFilters?.anyOf ?? []))],
  }
}
export function SourceBar({
  sources,
  onDetail,
  onAddFilter,
}: {
  sources: Source[]
  onDetail: (sources: Source[]) => void
  onAddFilter?: (field: string) => void
}) {
  const { t } = useTranslation()
  const missingFields = [
    ...new Set(
      sources
        .filter(s => s.status === 'filter_required')
        .flatMap(s => [...(s.requiredFilters?.allOf ?? []), ...(s.requiredFilters?.anyOf ?? [])]),
    ),
  ]
  return <section className="ds-sources" aria-label={t('data.sources')}>
    <strong>{t('data.sources')}</strong>
    <div>{groupSources(sources).map(datasets => {
      const source = summary(datasets)
      return <button className={`ds-source ${['ok', 'unsupported', 'unconfigured', 'filter_required'].includes(source.status) ? '' : 'ds-source-error'}`} key={source.deviceId} onClick={() => onDetail(datasets)}>
        <span className="ds-source-name">
          {source.status === 'ok' ? <CheckCircle2 size={15} /> : <AlertCircle size={15} />}
          <b>{source.deviceName}</b><span>{t('data.' + source.status)}</span>
        </span>
        {datasets.length > 1 && <span>{t('data.datasetCount', { count: datasets.length })}</span>}
        {!!source.requiredConfig.length && <span>{t('data.requiredConfig', { fields: source.requiredConfig.join(', ') })}</span>}
        {!!source.requiredAllOf.length && source.status === 'filter_required' && <span>{t('data.requiredFiltersAll', { fields: source.requiredAllOf.join(', ') })}</span>}
        {!!source.requiredAnyOf.length && source.status === 'filter_required' && <span>{t('data.requiredFiltersAny', { fields: source.requiredAnyOf.join(', ') })}</span>}
        {datasets.some(s => s.status === 'ok') && <span>{t('data.fetched', { count: source.fetched })} · {t('data.matched', { count: source.matched })}</span>}
        {source.mappingErrors > 0 && <span className="badge badge-warn">{t('data.mappingErrors', { count: source.mappingErrors })}</span>}
        {!['ok', 'partialStatus', 'unavailableStatus'].includes(source.status) && <span>{localizedAPIError({ code: source.errorCode ?? 'SF_UNAVAILABLE' }, t, 'query')}</span>}
        <span>{t('data.conditions', { pushed: datasets.reduce((n, s) => n + (s.pushed?.length ?? 0), 0), local: datasets.reduce((n, s) => n + countConditions(s.local), 0) })}</span>
        <span className="hint">{t('data.latency', { ms: source.latencyMs })}{source.truncated && ` · ${t('data.truncated')}`}</span>
      </button>
    })}</div>
    {onAddFilter && missingFields.length > 0 && (
      <div className="ds-toolbar ds-required-quick">
        {missingFields.map(field => (
          <Button key={field} size="sm" variant="outline" onClick={() => onAddFilter(field)}>
            {t('data.quickAddFilter', { field })}
          </Button>
        ))}
      </div>
    )}
  </section>
}
export function SourceDetail({
  source: sources,
  onClose,
  onAddFilter,
}: {
  source: Source[]
  onClose: () => void
  onAddFilter?: (field: string) => void
}) {
  const { t } = useTranslation()
  return <Dialog open drawer title={t('data.sourceDetail')} onOpenChange={open => { if (!open) onClose() }}>
    <h3>{sources[0]?.deviceName}</h3>
    {sources.map(source => <section className="operation-card" key={source.dataset}>
      <code>{source.dataset}</code>
      <p>{t('data.' + source.status)}</p>
      {!!source.requiredConfig?.length && <p>{t('data.requiredConfig', { fields: source.requiredConfig.join(', ') })}</p>}
      {!!source.requiredFilters?.allOf?.length && <p>{t('data.requiredFiltersAll', { fields: source.requiredFilters.allOf.join(', ') })}</p>}
      {!!source.requiredFilters?.anyOf?.length && <p>{t('data.requiredFiltersAny', { fields: source.requiredFilters.anyOf.join(', ') })}</p>}
      {onAddFilter && source.status === 'filter_required' && (
        <div className="ds-toolbar">
          {[...(source.requiredFilters?.allOf ?? []), ...(source.requiredFilters?.anyOf ?? [])].map(field => (
            <Button key={field} size="sm" variant="outline" onClick={() => { onClose(); onAddFilter(field) }}>
              {t('data.quickAddFilter', { field })}
            </Button>
          ))}
        </div>
      )}
      <p>{t('data.fetched', { count: source.fetched })} · {t('data.matched', { count: source.matched })}</p>
      {source.mappingErrors > 0 && (
        <div className="notice notice-warning">
          <p>{t('data.mappingErrors', { count: source.mappingErrors })}</p>
          {source.errors?.slice(0, 3).map((msg, i) => <small className="block" key={i}>{msg}</small>)}
        </div>
      )}
      <p>{t('data.conditions', { pushed: source.pushed?.length ?? 0, local: countConditions(source.local) })}</p>
      <p>{t('data.latency', { ms: source.latencyMs })}</p>
      {source.errorCode && <p className={`notice ${['unsupported', 'unconfigured', 'filter_required'].includes(source.status) ? 'notice-warning' : 'notice-error'}`}>
        {localizedAPIError({ code: source.errorCode }, t, 'query')}
      </p>}
      {source.truncated && <p className="notice notice-warning">{t('data.truncateHelp')}</p>}
      <details><summary>{t('data.original')}</summary><pre className="ds-json">{JSON.stringify(source, null, 2)}</pre></details>
    </section>)}
  </Dialog>
}
