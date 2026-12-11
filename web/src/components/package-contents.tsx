import { useTranslation } from 'react-i18next'
import { localized, type PackageSupport } from '../lib/resources'
import type { Dataset } from '../data-search/types'
import { Badge } from './shared'

export function datasetLabel(dataset: Pick<Dataset, 'kind' | 'dataTypes' | 'kindTitle' | 'dataTypeTitles'>, language: string) {
  const kind = localized(dataset.kindTitle, language, dataset.kind)
  const types = (dataset.dataTypes ?? []).map(type => localized(dataset.dataTypeTitles?.[type], language, type))
  return [kind, types.join(', ')].filter(Boolean).join(' / ')
}
export function PackageContents({ datasets, capabilities, showDatasets = true }: {
  datasets: Pick<Dataset, 'id' | 'kind' | 'dataTypes' | 'kindTitle' | 'dataTypeTitles'>[]
  capabilities: PackageSupport['capabilities']
  showDatasets?: boolean
}) {
  const { t, i18n } = useTranslation()
  return <div className="package-contents">
    {showDatasets && <section>
      <h3>{t('packages.datasets')}</h3>
      {datasets.length ? <ul>{datasets.map(dataset => <li key={dataset.id}>
        <span>{datasetLabel(dataset, i18n.language)}</span><code className="muted">{dataset.id}</code>
      </li>)}</ul> : <p className="muted">{t('packages.noDatasets')}</p>}
    </section>}
    <section>
      <h3>{t('nav.capabilities')}</h3>
      {capabilities.length ? <ul>{capabilities.map(capability => <li key={capability.id}>
        <span>{localized(capability.title, i18n.language, capability.id)}</span>
        <Badge tone={capability.kind === 'readonly' ? 'neutral' : 'warning'}>{t(capability.kind === 'readonly' ? 'support.readonly' : 'support.mutation')}</Badge>
        <code className="muted">{capability.id}</code>
      </li>)}</ul> : <p className="muted">{t('support.noCapabilities')}</p>}
    </section>
  </div>
}
