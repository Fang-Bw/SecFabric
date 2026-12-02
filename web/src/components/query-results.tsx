import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ColumnDef, VisibilityState } from '@tanstack/react-table'
import { ChevronDown, Download } from 'lucide-react'
import {
  schemaKeys,
  schemaTitle,
  type JsonObject,
  type JsonSchema,
  type QueryResponse,
} from '../lib/resources'
import { Button } from './ui/button'
import { formatDate } from '../lib/utils'
import { QueryError } from './query-error'
import { DataTable, Pagination } from './data-table'
import {
  JsonViewer,
  ResourceTabs,
  ResultWarnings,
  HealthBadge,
} from './resource-widgets'
export function mergedRows(response: QueryResponse): JsonObject[] {
  return response.results
    .filter((result) => result.status === 'ok')
    .flatMap((result) => {
      const data = result.data ?? {}
      const items = Array.isArray(data.items) ? data.items : [data]
      return items.map((item) => ({
        ...(typeof item === 'object' && item !== null ? item : { value: item }),
        _device: result.deviceName,
      }))
    })
}
export function csv(
  rows: JsonObject[],
  columns?: { key: string; title: string }[],
): string {
  const fields =
    columns ??
    Array.from(new Set(rows.flatMap(Object.keys)))
      .filter((key) => key !== 'raw')
      .map((key) => ({ key, title: key === '_device' ? 'device' : key }))
  const cell = (value: unknown) => {
    let text =
      typeof value === 'object' ? JSON.stringify(value) : String(value ?? '')
    if (/^[=+\-@\t\r]/.test(text)) text = "'" + text
    return '"' + text.replaceAll('"', '""') + '"'
  }
  return [
    fields.map((field) => cell(field.title)).join(','),
    ...rows.map((row) => fields.map((field) => cell(row[field.key])).join(',')),
  ].join('\r\n')
}
export function queryExportName(
  capability: string,
  extension: string,
  now = new Date(),
) {
  return `secfabric-${capability.replace(/[^a-zA-Z0-9._-]/g, '_')}-${now
    .toISOString()
    .replace(/[-:]/g, '')
    .replace(/\.\d+Z$/, 'Z')}.${extension}`
}
function download(name: string, data: string, type: string) {
  const url = URL.createObjectURL(new Blob([data], { type }))
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 0)
}
export function QueryResults({
  response,
  outputSchema = {},
}: {
  response: QueryResponse
  outputSchema?: JsonSchema
}) {
  const { t, i18n } = useTranslation(),
    [tab, setTab] = useState('merged'),
    [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20),
    [visibility, setVisibility] = useState<VisibilityState>({})
  const rows = mergedRows(response),
    rowSchema = outputSchema.properties?.items?.items ?? outputSchema,
    keys = Array.from(
      new Set([...schemaKeys(rowSchema), ...rows.flatMap(Object.keys)]),
    ),
    initialVisibility = Object.fromEntries(
      keys
        .filter((key) => /^raw(?:$|[_A-Z])/.test(key))
        .map((key) => [key, false]),
    )
  const columns: ColumnDef<JsonObject>[] = [
    { accessorKey: '_device', header: t('query.device'), enableHiding: false },
    ...keys
      .filter((key) => key !== '_device')
      .map((key) => ({
        accessorKey: key,
        header: schemaTitle(rowSchema.properties?.[key], i18n.language, key),
        cell: ({ getValue }: { getValue: () => unknown }) => {
          const value = getValue()
          // The original built-in blocklist contract allowed empty/null expiry
          // strings without a format. Preserve that contract while displaying
          // valid expiry timestamps consistently with annotated date-time fields.
          const isDateTime =
            rowSchema.properties?.[key]?.format === 'date-time' ||
            (response.capability === 'blocklist.read' && key === 'expiresAt')
          if (
            isDateTime &&
            typeof value === 'string' &&
            !Number.isNaN(Date.parse(value))
          )
            return (
              <time dateTime={value} title={value}>
                {formatDate(value, i18n.language)}
              </time>
            )
          return typeof value === 'object'
            ? JSON.stringify(value)
            : String(value ?? '—')
        },
      })),
  ]
  const selected = response.results.find(
    (result) => String(result.deviceId) === tab,
  )
  const failures = response.results.filter(
    (result) => result.status !== 'ok' && result.status !== 'unsupported',
  )
  const unsupported = response.results.filter(
    (result) => result.status === 'unsupported',
  )
  const tabResults = response.results.filter(
    (result) => result.status !== 'unsupported',
  )
  return (
    <section className="query-results">
      <div className="result-heading">
        <div>
          <h2>{t(response.partial ? 'query.partial' : 'query.complete')}</h2>
          <p className="muted">
            {response.capability} ·{' '}
            {t('resource.duration', { ms: response.latencyMs })}
          </p>
        </div>
        <div className="actions">
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              download(
                queryExportName(response.capability, 'json'),
                JSON.stringify(response, null, 2),
                'application/json',
              )
            }
          >
            <Download size={14} />
            {t('query.exportJSON')}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              download(
                queryExportName(response.capability, 'csv'),
                csv(rows, [
                  { key: '_device', title: t('query.device') },
                  ...keys
                    .filter(
                      (key) =>
                        key !== '_device' &&
                        (visibility[key] ?? initialVisibility[key]) !== false,
                    )
                    .map((key) => ({
                      key,
                      title: schemaTitle(
                        rowSchema.properties?.[key],
                        i18n.language,
                        key,
                      ),
                    })),
                ]),
                'text/csv;charset=utf-8',
              )
            }
          >
            <Download size={14} />
            {t('query.exportCSV')}
          </Button>
        </div>
      </div>
      <div className="query-summary">
        {(['matched', 'ok', 'failed', 'timeout', 'unsupported'] as const).map(
          (key) => (
            <div key={key} className={'summary-' + key}>
              <span>
                {t(
                  {
                    matched: 'query.matched',
                    ok: 'query.success',
                    failed: 'query.failed',
                    timeout: 'query.timeouts',
                    unsupported: 'query.unsupported',
                  }[key],
                )}
              </span>
              <strong>{response.summary[key]}</strong>
            </div>
          ),
        )}
      </div>
      <ResultWarnings truncated={response.truncated} />
      {failures.length > 0 && (
        <div className="notice notice-error device-failure">
          <div className="query-failure-list">
            {failures.map((result) => (
              <div className="query-failure-row" key={result.deviceId}>
                <strong>{result.deviceName}</strong>
                {result.error && <QueryError error={result.error} />}
              </div>
            ))}
            <p className="hint">{t('query.errorHelp')}</p>
          </div>
        </div>
      )}
      {unsupported.length > 0 && (
        <details className="notice notice-neutral query-unsupported">
          <summary>
            <span>
              {i18n.language.startsWith('zh')
                ? `${unsupported.length} 台设备不支持 ${response.capability}（已跳过）`
                : `${unsupported.length} devices do not support ${response.capability} (skipped)`}
            </span>
            <ChevronDown size={15} />
          </summary>
          <div className="query-unsupported-list">
            {unsupported.map((result) => (
              <div className="query-unsupported-row" key={result.deviceId}>
                <strong>{result.deviceName}</strong>
                {result.error && <QueryError error={result.error} />}
              </div>
            ))}
          </div>
        </details>
      )}
      <ResourceTabs
        label={t('query.target')}
        tabs={[
          { id: 'merged', label: t('query.merged') },
          ...tabResults.map((result) => ({
            id: String(result.deviceId),
            label: result.deviceName,
          })),
          { id: 'raw', label: t('resource.raw') },
        ]}
        value={tab}
        onChange={setTab}
      />
      <div role="tabpanel" className="result-panel">
        {tab === 'merged' && (
          <>
            <DataTable
              data={rows.slice((page - 1) * pageSize, page * pageSize)}
              columns={columns}
              initialVisibility={initialVisibility}
              visibility={{ ...initialVisibility, ...visibility }}
              onVisibilityChange={setVisibility}
              columnTitles={Object.fromEntries(keys.map((key) => [key, key]))}
              emptyTitle={t('query.noRows')}
              emptyHelp={t('query.noRowsHelp')}
            />
            <Pagination
              page={page}
              total={rows.length}
              pageSize={pageSize}
              setPage={setPage}
              setPageSize={setPageSize}
            />
          </>
        )}
        {tab === 'raw' && <JsonViewer value={response} />}{' '}
        {selected && (
          <>
            <div className="result-heading">
              <h3>{selected.deviceName}</h3>
              <HealthBadge status={selected.status} />
            </div>
            <ResultWarnings {...selected} />
            {selected.error ? (
              <QueryError error={selected.error} />
            ) : (
              <JsonViewer value={selected.data} />
            )}
          </>
        )}
      </div>
    </section>
  )
}
