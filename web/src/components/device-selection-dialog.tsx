import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { DeviceSelector, type SelectableDevice } from './device-selector';
import { Dialog } from './ui/dialog';
import { Button } from './ui/button';
import { Field, Input } from './shared';

// Shared by data search and dispatch; filtering never discards already selected IDs.
export function DeviceSelectionDialog({ title, devices, value, onChange, onClose, description }: {
  description?: string; title: string; devices: SelectableDevice[]; value: number[]; onChange: (ids: number[]) => void; onClose: () => void;
}) {
  const { t } = useTranslation(), [search, setSearch] = useState('');
  const needle = search.trim().toLocaleLowerCase();
  const filtered = devices.filter(device => [device.name, device.vendor, ...Object.entries(device.labels).map(([key, item]) => `${key}=${item}`)].join(' ').toLocaleLowerCase().includes(needle));
  return <Dialog open wide title={title} onOpenChange={open => { if (!open) onClose(); }}>
    <Field label={t('dispatch.searchDevices')}><Input type="search" value={search} onChange={e => setSearch(e.target.value)} /></Field>
    <p className="hint">{description ?? t('data.sourceSelection', { count: devices.length })}</p>
    <DeviceSelector devices={filtered} capability={{ devices: devices.map(d => d.name) }} value={value} onChange={onChange} />
    <div className="dialog-actions"><Button type="button" onClick={onClose}>{t('common.confirm')}</Button></div>
  </Dialog>;
}
