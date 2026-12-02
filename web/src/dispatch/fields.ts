import type { DataField, DataKind } from '../data-search/types';

// Keep ownership fields aligned with the asset.lookup output accepted by dispatch.
const ownership: Record<string, string> = {
  ci_id: 'STRING', ci_class: 'STRING', name: 'STRING', ips: 'ARRAY', owner: 'STRING',
  owner_group: 'STRING', department: 'STRING', business_name: 'STRING', environment: 'STRING',
  criticality: 'STRING', contacts: 'ARRAY', source_device_id: 'NUMBER',
};
export function dispatchFields(kinds: DataKind[], kind: string): DataField[] {
  const standard = (kinds.find(k => k.key === kind)?.fields ?? []).filter(f => f.key !== 'raw' && !f.key.startsWith('secret') && !f.key.startsWith('x-'));
  const asset = kinds.find(k => k.key === 'asset')?.fields ?? [];
  return [...standard, ...Object.entries(ownership).map(([key, type]): DataField => {
    const source = asset.find(f => f.key === key);
    return { ...source, key: 'asset.' + key, type, title: source?.title ?? { en: key, zh: key }, tier: 'core', facet: false, default_column: false,
      operators: source?.operators ?? (type === 'ARRAY' ? ['array_has', 'array_has_any', 'array_has_all'] : type === 'NUMBER' ? ['eq', 'ne', 'gt', 'gte', 'lt', 'lte', 'exists', 'not_exists'] : ['eq', 'ne', 'in', 'not_in', 'contains', 'exists', 'not_exists']) };
  })];
}
