import { useTranslation } from 'react-i18next';
import type { AssignmentWarning, DispatchDevice, DispatchRule } from '../lib/dispatch';

function requirement(message: string, language: string) {
  const parts = message.split(' / ');
  return parts.length === 2 ? parts[language.startsWith('zh') ? 0 : 1] : message;
}
export function AssignmentHints({ id, devices, selector, ticketType, field }: { id: string; devices: DispatchDevice[]; selector: DispatchRule['target']; ticketType: string; field: string }) {
  const { t, i18n } = useTranslation();
  const labels = Object.entries(selector.labels ?? {});
  const selected = devices.filter(d => selector.deviceIds?.includes(d.id) || labels.length > 0 && labels.every(([key, value]) => d.labels[key] === value));
  return <div id={id} className="dispatch-assignment-hints hint">{selected.map(device => {
    const support = device.assignment?.[ticketType]?.[field];
    return <p key={device.id}>{t('dispatch.assignment.target', { name: device.name, support: t('dispatch.assignment.' + (support?.status ?? 'unknown')) })}{support?.status === 'constrained' && <> · {support.requirements.map(text => requirement(text, i18n.language)).join('; ')}</>}</p>;
  })}</div>;
}
export function AssignmentWarnings({ warnings }: { warnings?: AssignmentWarning[] }) {
  const { t, i18n } = useTranslation();
  if (!warnings?.length) return null;
  return <div className="notice" role="status"><div><p>{t('dispatch.assignmentWarning')}</p>{warnings.map((warning, index) => <p key={`${warning.deviceId}-${index}`}>{warning.deviceName} · {warning.fields.map(field => t('dispatch.ticketField.' + field)).join(', ')}: {warning.requirements.map(text => requirement(text, i18n.language)).join('; ')}</p>)}</div></div>;
}
