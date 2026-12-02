import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../lib/api';
import { useMe } from '../lib/auth';
import { dispatchRuleInput, type DispatchDevice, type DispatchRule, type DispatchTemplate } from '../lib/dispatch';
import { localized } from '../lib/resources';
import type { DataKind, SearchSpec } from '../data-search/types';
import { FilterEditor, conditionLabel } from '../data-search/filters';
import '../data-search/i18n';
import '../data-search/style.css';
import { ErrorNotice, Field, FormActions, Input, Loading, Textarea, useAction } from '../components/shared';
import { Button } from '../components/ui/button';
import { Dialog } from '../components/ui/dialog';
import { parseObject } from './preview';
import { DeviceSelectionDialog } from '../components/device-selection-dialog';
import { LabelSelector } from '../components/resource-widgets';
import { dispatchFields } from './fields';
import { AssignmentHints, AssignmentWarnings } from './assignment';

type Selector = NonNullable<SearchSpec['selector']>;
export function newRule(order: number): DispatchRule {
  return { id: 0, name: '', enabled: true, order, type: 'event', kind: 'event', filter: {}, target: {}, cmdb: {}, ticketType: 'incident',
    template: { title: '${host_name}', description: '${detail}', priority: 'p3', priorityMap: {}, assignmentGroup: '', category: '', assignee: '' },
    dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 10, suppressionSeconds: 300, continueMatching: false };
}
function SelectorFields({ title, devices, value, onChange }: {
  title: string; devices: DispatchDevice[]; value: Selector; onChange: (value: Selector) => void;
}) {
  const { t } = useTranslation(), [open, setOpen] = useState(false);
  return <fieldset className="dispatch-selector"><legend>{title}</legend>
    <Button type="button" variant="outline" aria-label={t('dispatch.selectDevices', { title })} onClick={() => setOpen(true)}>{t('dispatch.devices')} · {value.deviceIds?.length ?? 0}</Button>
    <p className="hint">{devices.filter(device => value.deviceIds?.includes(device.id)).map(device => device.name).join(', ')}</p>
    <LabelSelector value={value.labels ?? {}} onChange={labels => onChange({ ...value, labels })} />
    {open && <DeviceSelectionDialog description={t('dispatch.availableDevices', { count: devices.length })} title={title} devices={devices} value={value.deviceIds ?? []} onChange={deviceIds => onChange({ ...value, deviceIds })} onClose={() => setOpen(false)} />}
  </fieldset>;
}
function mappingObject(text: string) {
  try { return parseObject(text); } catch { return {}; }
}
const fallbackKinds: Pick<DataKind, 'key' | 'title' | 'reserved'>[] = [
  'alert', 'event', 'asset', 'vulnerability', 'risk', 'baseline', 'intel', 'config', 'metric', 'incident',
].map(key => ({ key, title: { en: key, zh: key }, reserved: false }));

export function RuleEditor({ initial, onClose }: { initial: DispatchRule; onClose: () => void }) {
  const { t, i18n } = useTranslation(), me = useMe(), action = useAction(), cache = useQueryClient();
  const [rule, setRule] = useState(initial), [editingFilter, setEditingFilter] = useState(false);
  const [savedRule, setSavedRule] = useState<DispatchRule>();
  const [priorityMap, setPriorityMap] = useState(JSON.stringify(initial.template.priorityMap ?? {})), [invalid, setInvalid] = useState('');
  const canSearch = me.permissions.includes('data:search');
  const kinds = useQuery({ queryKey: ['data-kinds'], queryFn: () => api<{ items: DataKind[] }>('/data/kinds'), enabled: canSearch });
  const devices = useQuery({ queryKey: ['dispatch-devices'], queryFn: async () => {
    const items: DispatchDevice[] = [];
    for (let page = 1; ; page++) {
      const result = await api<{ items: DispatchDevice[]; total: number }>(`/dispatch-targets?page=${page}&pageSize=100`);
      items.push(...result.items);
      if (!result.items.length || items.length >= result.total) return items;
    }
  } });
  const update = <K extends keyof DispatchRule>(key: K, value: DispatchRule[K]) => { setSavedRule(undefined); setRule(previous => ({ ...previous, [key]: value })); };
  const template = <K extends keyof DispatchTemplate>(key: K, value: DispatchTemplate[K]) => update('template', { ...rule.template, [key]: value });
  const fields = dispatchFields(kinds.data?.items ?? [], rule.kind);
  const targets = (devices.data ?? []).filter(d => d.capabilities.includes('ticket.create') && d.ticketTypes.includes(rule.ticketType));
  const cmdbDevices = (devices.data ?? []).filter(d => d.capabilities.includes('asset.lookup'));
  const priorityEnums = fields.find(f => f.key === rule.template.priorityField)?.enum ?? [];
  function ticketType(type: string, approval = false) {
    const supported = (devices.data ?? []).filter(d => d.capabilities.includes('ticket.create') && d.ticketTypes.includes(type)).map(d => d.id);
    setRule(previous => ({ ...previous, ticketType: type, target: { ...previous.target, deviceIds: previous.target.deviceIds?.filter(id => supported.includes(id)) }, ...(approval ? { type: 'change_approval', kind: 'event', filter: {} } : {}) }));
  }
  async function save() {
    let target: Selector, cmdb: Selector, mapping: Record<string, unknown>;
    try {
      target = rule.target;
      cmdb = rule.cmdb ?? {};
      if ([target, cmdb].some(selector => Object.entries(selector.labels ?? {}).some(([key, value]) => !key.trim() || !value.trim()))) throw new Error('dispatch.invalidLabels');
      mapping = parseObject(priorityMap || '{}');
      if (Object.values(mapping).some(v => !['p1', 'p2', 'p3', 'p4'].includes(String(v)))) throw new Error('dispatch.invalidPriority');
      if (!target.deviceIds?.length && !Object.keys(target.labels ?? {}).length) throw new Error('dispatch.targetRequired');
    } catch (error) {
      setInvalid(error instanceof Error && error.message.startsWith('dispatch.') ? error.message : 'dispatch.invalidJSON'); return;
    }
    setInvalid('');
    await action.run(async () => {
      const saved = await api<DispatchRule>(rule.id ? '/dispatch-rules/' + rule.id : '/dispatch-rules', rule.id ? 'PUT' : 'POST', { ...dispatchRuleInput(rule), order: rule.id ? rule.order : undefined, name: rule.name.trim(), target, cmdb, template: { ...rule.template, priorityMap: mapping } });
      await cache.invalidateQueries({ queryKey: ['dispatch-rules'] });
      if (saved.warnings?.length) { setRule(saved); setSavedRule(saved); } else onClose();
    });
  }
  return <Dialog open wide drawer title={t(rule.id ? 'dispatch.edit' : 'dispatch.new')} closable={!action.pending} onOpenChange={open => { if (!open && !action.pending) onClose(); }}>
    <form className="dispatch-editor" onChange={() => setSavedRule(undefined)} onSubmit={e => { e.preventDefault(); if (!savedRule) void save(); }}>
      <Field label={t('common.name')}><Input required maxLength={200} value={rule.name} onChange={e => update('name', e.target.value)} /></Field>
      <div className="dispatch-grid"><Field label={t('dispatch.type')}><select value={rule.type} onChange={e => {
        const type = e.target.value as DispatchRule['type']; if (type === 'change_approval') ticketType('change', true); else update('type', type);
      }}>{['event', 'change_approval'].map(type => <option key={type} value={type}>{t('dispatch.type.' + type)}</option>)}</select></Field>
      <Field label={t('dispatch.kind')}><select disabled={rule.type === 'change_approval'} value={rule.kind} onChange={e => setRule(previous => ({ ...previous, kind: e.target.value, filter: {} }))}>{(kinds.data?.items ?? fallbackKinds).filter(k => !k.reserved).map(k => <option key={k.key} value={k.key}>{localized(k.title, i18n.language, k.key)}</option>)}</select></Field></div>
      {rule.type === 'change_approval' && <p className="notice">{t('dispatch.approvalHelp')}</p>}
      <label className="checkbox-label"><input type="checkbox" checked={rule.enabled} onChange={e => update('enabled', e.target.checked)} />{t('dispatch.enabled')}</label>
      <section><h3>{t('dispatch.conditions')}</h3><p className="hint">{Object.keys(rule.filter ?? {}).length ? conditionLabel(rule.filter, fields, i18n.language, t) : t('dispatch.matchAll')}</p>
        <div className="actions"><Button type="button" variant="outline" disabled={!fields.length} onClick={() => setEditingFilter(true)}>{t('dispatch.editConditions')}</Button><Button type="button" variant="ghost" onClick={() => update('filter', {})}>{t('dispatch.clearConditions')}</Button></div>
      </section>
      {((canSearch && kinds.isPending) || devices.isPending) && <Loading />}<ErrorNotice error={kinds.error || devices.error} onRetry={() => { if (canSearch) void kinds.refetch(); void devices.refetch(); }} />
      <p className="hint">{t('dispatch.selectorHelp')}</p><div className="dispatch-grid">
        <SelectorFields title={t('dispatch.target')} devices={targets} value={rule.target} onChange={v => update('target', v)} />
        <SelectorFields title={t('dispatch.cmdb')} devices={cmdbDevices} value={rule.cmdb ?? {}} onChange={v => update('cmdb', v)} />
      </div>
      <Field label={t('dispatch.ticketType')}><select disabled={rule.type === 'change_approval'} value={rule.ticketType} onChange={e => ticketType(e.target.value)}>{['incident', 'service_request', 'change', 'problem', 'task'].map(type => <option key={type} value={type}>{t('dispatch.ticket.' + type)}</option>)}</select></Field>
      <p className="hint">{t('dispatch.templateHelp')}</p>
      <Field label={t('dispatch.titleTemplate')}><Input required value={rule.template.title} onChange={e => template('title', e.target.value)} /></Field>
      <Field label={t('dispatch.descriptionTemplate')}><Textarea required rows={4} value={rule.template.description} onChange={e => template('description', e.target.value)} /></Field>
      <div className="dispatch-grid"><Field label={t('dispatch.priority')}><select value={rule.template.priority} onChange={e => template('priority', e.target.value)}>{['p1', 'p2', 'p3', 'p4'].map(p => <option key={p}>{p}</option>)}</select></Field>
      <Field label={t('dispatch.priorityField')}><select value={rule.template.priorityField ?? ''} onChange={e => template('priorityField', e.target.value)}><option value="">{t('common.none')}</option>{fields.map(f => <option key={f.key} value={f.key}>{localized(f.title, i18n.language, f.key)}</option>)}</select></Field></div>
      {priorityEnums.length ? <fieldset className="dispatch-selector"><legend>{t('dispatch.priorityMap')}</legend><div className="dispatch-grid">{priorityEnums.map(item => <Field key={String(item.value)} label={`${item.value} = ${localized(item.title, i18n.language)}`}><select value={String(mappingObject(priorityMap)[String(item.value)] ?? '')} onChange={e => {
        const next = mappingObject(priorityMap); if (e.target.value) next[String(item.value)] = e.target.value; else delete next[String(item.value)]; setPriorityMap(JSON.stringify(next));
      }}><option value="">{t('dispatch.useDefaultPriority')}</option>{['p1', 'p2', 'p3', 'p4'].map(p => <option key={p}>{p}</option>)}</select></Field>)}</div></fieldset> : <Field label={t('dispatch.priorityMap')}><Input value={priorityMap} onChange={e => setPriorityMap(e.target.value)} placeholder='{"high":"p1"}' /></Field>}
      <div className="dispatch-grid">{(['assignmentGroup', 'category', 'assignee'] as const).map(key => <div key={key}><Field label={t('dispatch.' + key)}><Input aria-describedby={key + '-support'} value={rule.template[key]} onChange={e => template(key, e.target.value)} /></Field>{key !== 'category' && <AssignmentHints id={key + '-support'} devices={targets} selector={rule.target} ticketType={rule.ticketType} field={key === 'assignmentGroup' ? 'assignment_group' : key} />}</div>)}</div>
      <Field label={t('dispatch.dedupKey')}><Input required value={rule.dedupKeyTemplate} onChange={e => update('dedupKeyTemplate', e.target.value)} /></Field>
      <div className="dispatch-grid">{([['windowSeconds', 'window', 1], ['windowLimit', 'limit', 1], ['suppressionSeconds', 'suppression', 0]] as const).map(([key, label, min]) => <Field key={key} label={t('dispatch.' + label)}><Input type="number" required min={min} step={1} value={rule[key]} onChange={e => update(key, Number(e.target.value))} /></Field>)}</div>
      <label className="checkbox-label"><input type="checkbox" checked={rule.continueMatching} onChange={e => update('continueMatching', e.target.checked)} />{t('dispatch.continue')}</label>
      {invalid && <p role="alert" className="field-error">{t(invalid)}</p>}<ErrorNotice error={action.error} />{savedRule ? <><p role="status">{t('dispatch.savedWarnings')}</p><AssignmentWarnings warnings={savedRule.warnings} /><Button type="button" onClick={onClose}>{t('dispatch.done')}</Button></> : <FormActions pending={action.pending} cancel={onClose} />}
    </form>
    {editingFilter && <FilterEditor fields={fields} initial={rule.filter.field || rule.filter.logic ? rule.filter : undefined} onSave={filter => update('filter', filter)} onClose={() => setEditingFilter(false)} />}
  </Dialog>;
}
