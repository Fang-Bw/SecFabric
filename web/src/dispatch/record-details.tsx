import { useTranslation } from 'react-i18next';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../lib/api';
import type { DispatchMatch, DispatchRecord } from '../lib/dispatch';
import type { Page } from '../lib/types';
import { Badge, EmptyState, ErrorNotice, Loading } from '../components/shared';

export function deviceName(name?: string, vendor?: string): string {
  return [name, vendor].filter(Boolean).join(' · ') || '—';
}
export function TicketLink({ record }: { record: Pick<DispatchMatch, 'ticketId' | 'ticketNumber' | 'ticketUrl'> }) {
  const label = record.ticketNumber || record.ticketId || '—';
  const safe = /^https?:\/\//i.test(record.ticketUrl);
  return safe ? <a className="text-link" href={record.ticketUrl} target="_blank" rel="noopener noreferrer">{label}</a> : <span>{label}</span>;
}
export function DispatchFailure({ record }: { record: Pick<DispatchMatch, 'failureCode' | 'failureMessage'> }) {
  const { t } = useTranslation();
  if (!record.failureCode) return null;
  return <div className="field-error dispatch-issue"><code>{record.failureCode}</code><p>{t('dispatch.failure.' + record.failureCode, { defaultValue: record.failureMessage || t('dispatch.failureUnknown') })}</p></div>;
}
export function EnrichmentStatus({ record }: { record: Pick<DispatchMatch, 'enrichmentError' | 'enrichmentMethod'> }) {
  const { t } = useTranslation();
  if (record.enrichmentError === 'SF_ASSET_LOOKUP_EMPTY') return <span className="muted">{t('dispatch.enrichmentEmpty')}</span>;
  if (record.enrichmentError) return <span className="field-error">{t('dispatch.enrichmentWarning')}</span>;
  if (record.enrichmentMethod) return <span>{t('dispatch.enrichment.' + record.enrichmentMethod)}</span>;
  return null;
}
export function LinkedTickets({ changeId, collaboration }: { changeId: number; collaboration: boolean }) {
  const { t } = useTranslation(), filter = collaboration ? 'changeId' : 'sourceChangeId';
  const records = useQuery({ queryKey: ['linked-dispatch-records', filter, changeId], refetchInterval: 5000, queryFn: async () => {
    const items: DispatchRecord[] = [];
    for (let page = 1; ; page++) {
      const result = await api<Page<DispatchRecord>>(`/dispatch-records?${filter}=${changeId}&page=${page}&pageSize=100`);
      items.push(...result.items);
      if (!result.items.length || items.length >= result.total) return items;
    }
  } });
  return <section className="card governance-panel" aria-label={t('dispatch.linkedTickets')}>
    <div className="section-heading"><h2>{t('dispatch.linkedTickets')}</h2><Link to={`/dispatch-records?${filter}=${changeId}`}>{t('dispatch.viewRecords')}</Link></div>
    {records.isPending && <Loading />}<ErrorNotice error={records.error} onRetry={() => void records.refetch()} />
    {records.data?.length === 0 && <EmptyState title={t('dispatch.noLinkedTickets')} description={t('dispatch.linkedTicketsHelp')} />}
    <div className="dispatch-matches">{records.data?.map(record => <article className="dispatch-match" key={record.id}>
      <div className="dispatch-match-heading"><TicketLink record={record} /><Badge tone={['failed', 'blocked'].includes(record.result) ? 'warning' : 'neutral'}>{t('dispatch.result.' + record.result, { defaultValue: record.result })}</Badge></div>
      <p>{deviceName(record.deviceName, record.deviceVendor)}</p><p>{record.ruleName}</p>
      <Link to={`/dispatch-records?recordId=${record.id}#record-${record.id}`}>{t('dispatch.record', { id: record.id })}</Link>
      {record.sourceChangeId > 0 && record.sourceChangeId !== changeId && <p><Link to={'/changes/' + record.sourceChangeId}>{t('dispatch.sourceChange')}: {record.sourceChangeId}</Link></p>}
      <DispatchComment record={record} /><DispatchFailure record={record} />
    </article>)}</div>
  </section>;
}

export function DispatchComment({ record }: { record: Pick<DispatchRecord, 'comment'> }) {
  return record.comment ? <p className="dispatch-status-comment">{record.comment}</p> : null;
}
