import { randomUUID } from '../lib/uuid';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQuery } from '@tanstack/react-query';
import { api } from '../lib/api';
import { useMe } from '../lib/auth';
import type { DispatchMatch, DispatchResponse, DispatchRule } from '../lib/dispatch';
import { localized, type JsonObject } from '../lib/resources';
import type { DataField, DataKind } from '../data-search/types';
import { Badge, EmptyState, ErrorNotice, Field, Input, Loading, Textarea, useAction } from '../components/shared';
import { Button } from '../components/ui/button';
import { Dialog } from '../components/ui/dialog';
import { deviceName, DispatchFailure, EnrichmentStatus, TicketLink } from './record-details';
import { dispatchFields } from './fields';
import { AssignmentWarnings } from './assignment';

export function parseObject(text: string): JsonObject {
  const value: unknown = JSON.parse(text);
  if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error('object');
  return value as JsonObject;
}
export function DispatchMatches({ matches, canReadChange = true }: { matches: DispatchMatch[]; canReadChange?: boolean }) {
  const { t } = useTranslation();
  if (!matches.length) return <EmptyState title={t('dispatch.noMatches')} description={t('dispatch.previewHelp')} />;
  return <div className="dispatch-matches">{matches.map((match, index) => <article className="panel dispatch-match" key={`${match.ruleId}-${match.deviceId}-${index}`}>
    <div className="dispatch-match-heading"><h3>{match.ruleName || `#${match.ruleId}`}</h3><Badge tone={match.result === 'failed' ? 'warning' : 'neutral'}>{t('dispatch.result.' + match.result, { defaultValue: match.result })}</Badge></div>
    <p className="muted">{match.deviceName ? deviceName(match.deviceName, match.deviceVendor) : t('dispatch.device', { id: match.deviceId })}</p>
    {match.ticket && <dl className="dispatch-ticket">{Object.entries(match.ticket).map(([key, value]) => <div key={key}><dt>{t('dispatch.ticketField.' + key, { defaultValue: key })}</dt><dd>{typeof value === 'object' ? JSON.stringify(value) : String(value ?? '—')}</dd></div>)}</dl>}
    <p>{t('dispatch.key')}: <code>{match.dedupKey}</code></p>
    {(match.ticketNumber || match.ticketId) && <p><TicketLink record={match} /></p>}
    {match.changeId > 0 && (canReadChange ? <Link to={'/changes/' + match.changeId}>{t('dispatch.change', { id: match.changeId })}</Link> : <span>{t('dispatch.change', { id: match.changeId })}</span>)}
    <EnrichmentStatus record={match} /><DispatchFailure record={match} />
    {match.suppressedCount > 0 && <p>{t('dispatch.suppressedCount')}: {match.suppressedCount}</p>}
  </article>)}</div>;
}
function sampleValue(field: DataField, kind?: DataKind): unknown {
  if (field.key === 'kind') return kind?.key;
  if (field.key === 'data_type') return kind?.data_types[0]?.key;
  if (field.enum?.length) return field.enum[0].value;
  if (field.key.endsWith('_ip') || field.key === 'ip') return '192.0.2.8';
  if (field.key.endsWith('_time')) return '2026-10-28T00:00:00Z';
  if (['NUMBER', 'INT', 'FLOAT'].includes(field.type)) return 1;
  if (['BOOL', 'BOOLEAN'].includes(field.type)) return false;
  if (field.type === 'ARRAY') return [];
  if (field.type === 'JSON') return {};
  return 'example-' + field.key;
}
function sampleFields(fields: DataField[], kind?: DataKind): DataField[] {
  const common = new Set(['event_time', 'kind', 'data_type', 'severity', 'host_ip', 'host_name']);
  const useful = new Set(['alert_name', 'description', 'action', 'object', 'result', 'detail', 'src_ip', 'dst_ip', 'domain', ...(kind?.default_columns ?? [])]);
  const specific = fields.filter(field => field.tier !== 'common');
  return fields.filter(field => common.has(field.key) || specific.includes(field) && (useful.has(field.key) || specific.indexOf(field) < 4));
}
function defaultKind(rules: DispatchRule[]): string {
  const counts = new Map<string, number>();
  rules.filter(rule => rule.enabled).forEach(rule => counts.set(rule.kind, (counts.get(rule.kind) ?? 0) + 1));
  return [...counts].sort((a, b) => b[1] - a[1])[0]?.[0] ?? 'event';
}
const fallbackPreviewKinds: Pick<DataKind, 'key' | 'title' | 'reserved'>[] = [
  'alert', 'event', 'asset', 'vulnerability', 'risk', 'baseline', 'intel', 'config', 'metric', 'incident',
].map(key => ({ key, title: { en: key, zh: key }, reserved: false }));

export function RulePreview({ onClose, rules = [] }: { onClose: () => void; rules?: DispatchRule[] }) {
  const { t, i18n } = useTranslation(), me = useMe(), action = useAction();
  const [kind, setKind] = useState(() => defaultKind(rules)), [sample, setSample] = useState<string>();
  const [invalid, setInvalid] = useState(false), [result, setResult] = useState<DispatchResponse>();
  const canSearch = me.permissions.includes('data:search');
  const kinds = useQuery({ queryKey: ['data-kinds'], queryFn: () => api<{ items: DataKind[] }>('/data/kinds'), enabled: canSearch });
  const fields = dispatchFields(kinds.data?.items ?? [], kind).filter(field => !field.key.startsWith('asset.'));
  const definition = kinds.data?.items.find(item => item.key === kind);
  const sampleText = sample ?? JSON.stringify(Object.fromEntries(sampleFields(fields, definition).map(field => [field.key, sampleValue(field, definition)])), null, 2);
  const clear = () => { setResult(undefined); setInvalid(false); action.clear(); };
  return <Dialog open wide title={t('dispatch.previewRules')} onOpenChange={open => { if (!open) onClose(); }}>
    <p className="hint">{t('dispatch.previewHelp')}</p>
    <Field label={t('dispatch.kind')}><select value={kind} onChange={e => { setKind(e.target.value); setSample(undefined); clear(); }}>{(kinds.data?.items ?? fallbackPreviewKinds).filter(k => !k.reserved).map(k => <option key={k.key} value={k.key}>{localized(k.title, i18n.language, k.key)}</option>)}</select></Field>
    <ErrorNotice error={kinds.error} />
    <Field label={t('dispatch.sample')} error={invalid ? 'dispatch.invalidJSON' : undefined}><Textarea rows={8} value={sampleText} onChange={e => { setSample(e.target.value); clear(); }} /></Field>
    <details className="dispatch-field-hints"><summary>{t('dispatch.fieldHints')}</summary><ul>{fields.map(field => <li key={field.key}><code>{field.key}</code> · {localized(field.title, i18n.language)} · {field.type}{field.enum?.length ? ' · ' + field.enum.map(item => `${item.value} = ${localized(item.title, i18n.language)}`).join(', ') : ''}</li>)}</ul></details>
    <ErrorNotice error={action.error} />
    <Button disabled={action.pending} onClick={() => {
      let event: JsonObject;
      try { event = parseObject(sampleText); } catch { setInvalid(true); return; }
      setResult(undefined);
      void action.run(async () => setResult(await api<DispatchResponse>('/dispatches/preview', 'POST', { kind, event })));
    }}>{t('dispatch.runPreview')}</Button>
    {action.pending && <Loading />}
    {result && <AssignmentWarnings warnings={result.warnings} />}{result && <DispatchMatches matches={result.matches ?? []} />}
  </Dialog>;
}
export function EventDispatch({ kind, event, initialReason, permissions, onClose }: {
  kind: string; event: JsonObject; initialReason: string; permissions: string[]; onClose: () => void;
}) {
  const { t } = useTranslation(), action = useAction();
  const [reason, setReason] = useState(initialReason), [result, setResult] = useState<DispatchResponse>();
  // Keep one key through an uncertain network response so retrying does not create another ticket.
  const [idempotencyKey] = useState(() => randomUUID());
  const preview = useQuery({ queryKey: ['dispatch-preview', idempotencyKey], retry: false,
    queryFn: () => api<DispatchResponse>('/dispatches/preview', 'POST', { kind, event }) });
  const allowed = permissions.includes('dispatch:execute') && permissions.includes('change:create');
  return <Dialog open wide title={t(result ? 'dispatch.complete' : 'dispatch.preview')} closable={!action.pending} onOpenChange={open => { if (!open && !action.pending) onClose(); }}>
    <p className="hint">{t(result ? 'dispatch.recordsHelp' : 'dispatch.confirmHelp')}</p>
    {preview.isPending && <Loading />}
    <ErrorNotice error={preview.error} onRetry={() => void preview.refetch()} />
    <AssignmentWarnings warnings={(result ?? preview.data)?.warnings} />
    {(result ?? preview.data) && <DispatchMatches matches={(result ?? preview.data)!.matches ?? []} canReadChange={permissions.includes('change:read')} />}
    {!result && <Field label={t('dispatch.reason')}><Input value={reason} minLength={4} required onChange={e => setReason(e.target.value)} /></Field>}
    <ErrorNotice error={action.error} />
    <div className="dialog-actions"><Button variant="outline" disabled={action.pending} onClick={onClose}>{t('common.close')}</Button>
      {!result && <Button disabled={!allowed || action.pending || preview.isFetching || !!preview.error || !preview.data?.matches?.length || Array.from(reason.trim()).length < 4} onClick={() => void action.run(async () => {
        setResult(await api<DispatchResponse>('/dispatches', 'POST', { kind, event, reason: reason.trim(), idempotencyKey }));
      })}>{t('dispatch.confirm')}</Button>}
    </div>
  </Dialog>;
}
