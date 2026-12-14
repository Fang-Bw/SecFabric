import { Link, useInRouterContext } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { localized, type PackageSupport } from '../lib/resources';
import { DataTable } from './data-table';
import { RiskBadge } from './resource-widgets';
import { Button } from './ui/button';
import { EmptyState } from './shared';

export function DeviceSupport({ support, deviceId }: { support?: PackageSupport; deviceId?: number }) {
  const { t, i18n } = useTranslation();
  const inRouter = useInRouterContext();
  if (!support) return <EmptyState title={t('support.unavailable')} description={t('support.unavailableHelp')} />;
  return <div className="resource-stack">
    <div className="notice notice-warning">
      <strong>{support.deviceVersions?.length ? t('catalog.deviceVersions', { versions: support.deviceVersions.join(', ') }) : t('catalog.verification.' + support.verification, { defaultValue: support.verification })}</strong>
      {support.verificationNote && <p>{localized(support.verificationNote, i18n.language)}</p>}
    </div>
    {support.limitations && <p className="muted">{localized(support.limitations, i18n.language)}</p>}
    <p>{t('support.deviceStatus')}: {t(support.deviceStatus ? 'selection.supported' : 'selection.unsupported')}</p>
    <DataTable data={support.capabilities} emptyTitle={t('support.noCapabilities')} emptyHelp={t('support.unavailableHelp')} columns={[
      { accessorKey: 'id', header: t('governance.capability'), cell: ({ row }) => <div>{localized(row.original.title, i18n.language, row.original.id)}<small className="muted block">{row.original.id}</small>{row.original.deviceVersions?.length ? <small>{t(row.original.kind === 'mutation' ? 'support.labDevice' : 'catalog.deviceVersions', { versions: row.original.deviceVersions.join(', ') })}</small> : null}</div> },
      { accessorKey: 'risk', header: t('governance.riskReasons'), cell: ({ row }) => <RiskBadge risk={row.original.risk} /> },
      { id: 'rollback', header: t('support.rollback'), cell: ({ row }) => row.original.kind === 'readonly' ? t('support.readonly') : <div><span className={'badge ' + (row.original.reversible ? 'badge-good' : 'badge-warn')}>{t(row.original.reversible ? 'support.reversible' : 'support.irreversible')}</span>{row.original.irreversible && <p className="hint">{localized(row.original.irreversible, i18n.language)}</p>}</div> },
      { id: 'verify', header: t('support.verification'), cell: ({ row }) => row.original.kind === 'readonly' ? t('support.readonly') : t(row.original.verified ? 'support.verify' : 'support.submission') },
    ]} />
    <h3>{t('packages.datasets')}</h3>
    <DataTable data={support.datasets} emptyTitle={t('packages.noDatasets')} emptyHelp={t('packages.noDatasetsHelp')} columns={[
      { accessorKey: 'id', header: t('resource.name') },
      { accessorKey: 'kind', header: t('support.kind') },
      { id: 'deviceEvidence', header: t('support.evidence'), cell: ({ row }) => row.original.deviceVersions?.length ? t('catalog.deviceVersions', { versions: row.original.deviceVersions.join(', ') }) : '—' },
      {
        id: 'searchLink',
        header: '',
        cell: ({ row }) => {
          const href = `/data-search?kind=${encodeURIComponent(row.original.kind)}${
            deviceId ? `&deviceIds=${deviceId}` : ''
          }&autorun=1`;
          return (
            <Button size="sm" variant="outline" asChild>
              {inRouter ? (
                <Link to={href}>{t('support.searchDataset')}</Link>
              ) : (
                <a href={href}>{t('support.searchDataset')}</a>
              )}
            </Button>
          );
        },
      },
    ]} />
    {support.unboundOperations.length > 0 && <p className="hint">{t('support.unbound', { count: support.unboundOperations.length })}</p>}
  </div>;
}
