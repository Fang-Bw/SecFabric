import { useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowDown, ArrowUp } from 'lucide-react';
import type { ColumnDef } from '@tanstack/react-table';
import { api, queryString } from '../lib/api';
import { useMe } from '../lib/auth';
import type { Page } from '../lib/types';
import type { DispatchRecord, DispatchRule } from '../lib/dispatch';
import { Badge, ConfirmDialog, ErrorNotice, Field, Input, PageHeader, useAction } from '../components/shared';
import { DataTable, Pagination } from '../components/data-table';
import { Button } from '../components/ui/button';
import { RuleEditor, newRule } from '../dispatch/editor';
import { RulePreview } from '../dispatch/preview';
import '../dispatch/style.css';
import { conditionLabel } from '../data-search/filters';
import type { DataKind } from '../data-search/types';
import { dispatchFields } from '../dispatch/fields';
import { deviceName, DispatchFailure, EnrichmentStatus, TicketLink, DispatchComment } from '../dispatch/record-details';

async function allRules() {
  const rules: DispatchRule[] = [];
  for (let page = 1; ; page++) {
    const result = await api<Page<DispatchRule>>(`/dispatch-rules?page=${page}&pageSize=100`);
    rules.push(...result.items);
    if (!result.items.length || rules.length >= result.total) return rules;
  }
}
export function DispatchRulesPage() {
  const { t, i18n } = useTranslation(), me = useMe(), cache = useQueryClient(), action = useAction();
  const [editing, setEditing] = useState<DispatchRule>(), [deleting, setDeleting] = useState<DispatchRule>(), [preview, setPreview] = useState(false);
  const rules = useQuery({ queryKey: ['dispatch-rules'], queryFn: allRules });
  const kinds = useQuery({ queryKey: ['data-kinds'], queryFn: () => api<{ items: DataKind[] }>('/data/kinds'), enabled: me.permissions.includes('data:search') });
  const canWrite = me.permissions.includes('dispatch:write');
  const canPreview = me.permissions.includes('dispatch:execute') && me.permissions.includes('change:create');
  async function move(id: number, delta: number) {
    const ids = (rules.data ?? []).map(r => r.id), index = ids.indexOf(id);
    if (index < 0 || index + delta < 0 || index + delta >= ids.length) return;
    [ids[index], ids[index + delta]] = [ids[index + delta], ids[index]];
    await api('/dispatch-rules/order', 'PUT', { ids });
    await cache.invalidateQueries({ queryKey: ['dispatch-rules'] });
  }
  const columns: ColumnDef<DispatchRule>[] = [
    { id: 'order', header: t('dispatch.order'), cell: ({ row }) => <div className="actions"><span>{row.index + 1}</span>{canWrite && <><Button size="icon" variant="ghost" aria-label={t('dispatch.up', { name: row.original.name })} disabled={action.pending || row.index === 0} onClick={() => void action.run(() => move(row.original.id, -1))}><ArrowUp size={16} /></Button><Button size="icon" variant="ghost" aria-label={t('dispatch.down', { name: row.original.name })} disabled={action.pending || row.index === (rules.data?.length ?? 0) - 1} onClick={() => void action.run(() => move(row.original.id, 1))}><ArrowDown size={16} /></Button></>}</div> },
    { accessorKey: 'name', header: t('common.name') },
    { id: 'type', header: t('dispatch.type'), cell: ({ row }) => t('dispatch.type.' + row.original.type) },
    { id: 'enabled', header: t('common.status'), cell: ({ row }) => <Badge tone={row.original.enabled ? 'good' : 'neutral'}>{t(row.original.enabled ? 'dispatch.enabled' : 'common.disabled')}</Badge> },
    { id: 'target', header: t('dispatch.target'), cell: ({ row }) => <div>{row.original.targetDevices?.map(device => <p key={device.id}>{deviceName(device.name, device.vendor)}</p>)}{!row.original.targetDevices?.length && '—'}</div> },
    { id: 'conditions', header: t('dispatch.conditions'), cell: ({ row }) => Object.keys(row.original.filter ?? {}).length ? conditionLabel(row.original.filter, dispatchFields(kinds.data?.items ?? [], row.original.kind), i18n.language, t) : t('dispatch.matchAll') },
    { id: 'ticketType', header: t('dispatch.ticketType'), cell: ({ row }) => t('dispatch.ticket.' + row.original.ticketType) },
    { id: 'hits24h', header: t('dispatch.hits24h'), cell: ({ row }) => row.original.hits24h ?? 0 },
    { id: 'failures24h', header: t('dispatch.failures24h'), cell: ({ row }) => row.original.failures24h ?? 0 },
    { id: 'actions', header: t('common.actions'), enableHiding: false, cell: ({ row }) => canWrite && <div className="actions"><Button size="sm" variant="outline" onClick={() => setEditing(row.original)}>{t('common.edit')}</Button><Button size="sm" variant="ghost" onClick={() => setDeleting(row.original)}>{t('common.delete')}</Button></div> },
  ];
  return <><PageHeader title={t('nav.dispatchRules')} description={t('dispatch.rulesHelp')} actions={<>{canPreview && <Button variant="outline" onClick={() => setPreview(true)}>{t('dispatch.previewRules')}</Button>}{canWrite && <Button onClick={() => setEditing(newRule((rules.data?.length ?? 0) + 1))}>{t('dispatch.new')}</Button>}</>} />
    <p className="hint">{t('dispatch.triggerHelp')}</p>
    <ErrorNotice error={action.error} /><DataTable data={rules.data ?? []} columns={columns} loading={rules.isPending} error={rules.error} retry={() => void rules.refetch()} emptyTitle={t('dispatch.empty')} emptyHelp={t('dispatch.emptyHelp')} />
    {editing && <RuleEditor initial={editing} onClose={() => setEditing(undefined)} />}
    {preview && <RulePreview rules={rules.data ?? []} onClose={() => setPreview(false)} />}
    {deleting && <ConfirmDialog action={t('common.delete')} name={deleting.name} onClose={() => setDeleting(undefined)} onConfirm={async () => { await api('/dispatch-rules/' + deleting.id, 'DELETE'); await cache.invalidateQueries({ queryKey: ['dispatch-rules'] }); }} />}
  </>;
}
export function DispatchRecordsPage() {
  const { t, i18n } = useTranslation(), me = useMe();
  const [search, setSearch] = useSearchParams();
  const [page, setPage] = useState(1), [pageSize, setPageSize] = useState(20);
  const ruleId = search.get('ruleId') ?? '', result = search.get('result') ?? '', from = search.get('from') ?? '', to = search.get('to') ?? '';
  const validTime = (value: string) => value && Number.isFinite(Date.parse(value)) ? new Date(value).toISOString() : '';
  const query = queryString({ page, pageSize, recordId: search.get('recordId') ?? '', ruleId, result, from: validTime(from), to: validTime(to), sourceChangeId: search.get('sourceChangeId') ?? '', changeId: search.get('changeId') ?? '' });
  const records = useQuery({ queryKey: ['dispatch-records', query], queryFn: () => api<Page<DispatchRecord>>('/dispatch-records' + query) });
  const rules = useQuery({ queryKey: ['dispatch-rules'], queryFn: allRules });
  function filter(key: string, value: string) {
    const next = new URLSearchParams(search); next.delete('recordId'); if (value) next.set(key, value); else next.delete(key); setSearch(next); setPage(1);
  }
  const change = (id: number) => !id ? '—' : me.permissions.includes('change:read') ? <Link to={'/changes/' + id}>{t('dispatch.change', { id })}</Link> : t('dispatch.change', { id });
  const columns: ColumnDef<DispatchRecord>[] = [
    { id: 'ruleName', header: t('dispatch.rule'), cell: ({ row }) => <span id={'record-' + row.original.id}>{row.original.ruleName || '—'}</span> },
    { id: 'device', header: t('dispatch.target'), cell: ({ row }) => deviceName(row.original.deviceName, row.original.deviceVendor) },
    { accessorKey: 'dedupKey', header: t('dispatch.key') },
    { id: 'result', header: t('common.status'), cell: ({ row }) => <Badge tone={['failed', 'blocked'].includes(row.original.result) ? 'warning' : 'neutral'}>{t('dispatch.result.' + row.original.result, { defaultValue: row.original.result })}</Badge> },
    { id: 'comment', header: t('dispatch.comment'), cell: ({ row }) => <DispatchComment record={row.original} /> },
    { id: 'failureCode', header: t('dispatch.deliveryIssue'), cell: ({ row }) => <DispatchFailure record={row.original} /> },
    { id: 'ticket', header: t('dispatch.ticket'), cell: ({ row }) => <TicketLink record={row.original} /> },
    { id: 'changeId', header: t('nav.changes'), cell: ({ row }) => change(row.original.changeId) },
    { id: 'sourceChangeId', header: t('dispatch.sourceChange'), cell: ({ row }) => change(row.original.sourceChangeId) },
    { accessorKey: 'suppressedCount', header: t('dispatch.suppressedCount') },
    { id: 'enrichmentError', header: t('dispatch.cmdb'), cell: ({ row }) => <EnrichmentStatus record={row.original} /> },
    { id: 'createdAt', header: t('common.createdAt'), cell: ({ row }) => new Date(row.original.createdAt).toLocaleString(i18n.language) },
  ];
  return <><PageHeader title={t('nav.dispatchRecords')} description={t('dispatch.recordsHelp')} />
    <div className="card filter-card dispatch-grid">
      <Field label={t('dispatch.rule')}><select value={ruleId} onChange={e => filter('ruleId', e.target.value)}><option value="">{t('resource.all')}</option>{rules.data?.map(rule => <option key={rule.id} value={rule.id}>{rule.name}</option>)}</select></Field>
      <Field label={t('common.status')}><select value={result} onChange={e => filter('result', e.target.value)}><option value="">{t('resource.all')}</option>{['created', 'commented', 'suppressed', 'failed', 'blocked', 'pending'].map(value => <option key={value} value={value}>{t('dispatch.result.' + value)}</option>)}</select></Field>
      <Field label={t('data.from')}><Input type="datetime-local" value={from} onChange={e => filter('from', e.target.value)} /></Field>
      <Field label={t('data.to')}><Input type="datetime-local" value={to} onChange={e => filter('to', e.target.value)} /></Field>
      {search.get('recordId') && <p>{t('dispatch.record', { id: search.get('recordId') })}</p>}
      {(search.get('sourceChangeId') || search.get('changeId')) && <p>{t('dispatch.filteredChange')}: {change(Number(search.get('sourceChangeId') || search.get('changeId')))}</p>}
    </div>
    <ErrorNotice error={rules.error} onRetry={() => void rules.refetch()} />
    <DataTable data={records.data?.items ?? []} columns={columns} loading={records.isPending} error={records.error} retry={() => void records.refetch()} emptyTitle={t('dispatch.recordsEmpty')} emptyHelp={t('dispatch.recordsEmptyHelp')} />
    <Pagination page={page} total={records.data?.total ?? 0} pageSize={pageSize} setPage={setPage} setPageSize={setPageSize} />
  </>;
}
