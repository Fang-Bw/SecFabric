import { PackageContents, datasetLabel } from "../components/package-contents"
import { useRef, useState } from 'react'
import { Link, useParams, useSearchParams, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Upload, ArrowLeft, Package } from 'lucide-react'
import { api, ApiError, queryString } from '../lib/api'
import type { Page } from '../lib/types'
import {
  localized,
  type PackageSummary,
  type PackageDetail,
  type JsonSchema,
} from '../lib/resources'
import { useMe } from '../lib/auth'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import {
  PageHeader,
  Input,
  ErrorNotice,
  EmptyState,
  Loading,
  Badge,
  ConfirmDialog,
  useAction,
} from '../components/shared'
import { DataTable, Pagination } from '../components/data-table'
import {
  DetailGrid,
  JsonViewer,
  ResourceTabs,
  RiskBadge,
} from '../components/resource-widgets'
export function PackagesPage() {
  const { t, i18n } = useTranslation(),
    me = useMe(),
    [searchParams, setSearchParams] = useSearchParams(),
    [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20),
    [keyword, setKeyword] = useState(''),
    [status, setStatus] = useState(''),
    [vendor, setVendor] = useState(''),
    [deviceType, setDeviceType] = useState(''),
    [upload, setUpload] = useState(
      () =>
        searchParams.get('action') === 'import' &&
        me.permissions.includes('package:import'),
    )
  const params = { page, pageSize, keyword, status, vendor, deviceType },
    query = useQuery({
      queryKey: ['packages', params],
      queryFn: () =>
        api<Page<PackageSummary>>('/packages' + queryString(params)),
    })
  return (
    <>
      <PageHeader
        title={t('nav.packages')}
        description={t('packages.subtitle')}
        actions={
          me.permissions.includes('package:import') && (
            <Button onClick={() => setUpload(true)}>
              <Upload size={16} />
              {t('packages.import')}
            </Button>
          )
        }
      />
      <div className="card">
        <div className="resource-filters">
          <Input
            aria-label={t('resource.search')}
            placeholder={t('resource.search')}
            value={keyword}
            onChange={(event) => {
              setKeyword(event.target.value)
              setPage(1)
            }}
          />
          <Input
            aria-label={t('resource.vendor')}
            placeholder={t('resource.vendor')}
            value={vendor}
            onChange={(event) => {
              setVendor(event.target.value)
              setPage(1)
            }}
          />
          <Input
            aria-label={t('resource.type')}
            placeholder={t('resource.type')}
            value={deviceType}
            onChange={(event) => {
              setDeviceType(event.target.value)
              setPage(1)
            }}
          />
          <select
            aria-label={t('resource.status')}
            value={status}
            onChange={(event) => {
              setStatus(event.target.value)
              setPage(1)
            }}
          >
            <option value="">{t('resource.all')}</option>
            {['active', 'disabled'].map((value) => (
              <option key={value} value={value}>
                {t('common.' + value)}
              </option>
            ))}
          </select>
        </div>
        <DataTable
          data={query.data?.items ?? []}
          loading={query.isPending}
          error={query.error}
          retry={() => void query.refetch()}
          emptyTitle={t('packages.empty')}
          emptyHelp={t('packages.emptyHelp')}
          columns={[
            {
              accessorKey: 'name',
              header: t('resource.name'),
              cell: ({ row }) => (
                <Link
                  className="resource-link"
                  to={'/packages/' + row.original.id}
                >
                  <Package size={16} />
                  <span>
                    {localized(
                      row.original.displayName,
                      i18n.language,
                      row.original.name,
                    )}
                    <small>{row.original.name}</small>
                  </span>
                </Link>
              ),
            },
            { accessorKey: 'version', header: t('resource.version') },
            { accessorKey: 'vendor', header: t('resource.vendor') },
            {
              accessorKey: 'deviceTypes',
              header: t('resource.type'),
              cell: ({ row }) => row.original.deviceTypes.join(', '),
            },
            {
              accessorKey: 'status',
              header: t('resource.status'),
              cell: ({ row }) => (
                <Badge
                  tone={row.original.status === 'active' ? 'good' : 'neutral'}
                >
                  {t('common.' + row.original.status)}
                </Badge>
              ),
            },
            {
              accessorKey: 'license',
              header: t('packages.license'),
              cell: ({ row }) => (
                <span>
                  {row.original.license}
                  {!row.original.redistributable && (
                    <span className="restricted-label">
                      {t('packages.restricted')}
                    </span>
                  )}
                </span>
              ),
            },
          ]}
        />
        <Pagination
          page={page}
          total={query.data?.total ?? 0}
          pageSize={pageSize}
          setPage={setPage}
          setPageSize={setPageSize}
        />
      </div>
      {upload && (
        <ImportDialog
          onClose={() => {
            setUpload(false)
            if (searchParams.has('action')) {
              const next = new URLSearchParams(searchParams)
              next.delete('action')
              setSearchParams(next, { replace: true })
            }
          }}
        />
      )}
    </>
  )
}
export function PackageImportPage() {
  const { t } = useTranslation()
  const me = useMe(),
    navigate = useNavigate()
  return (
    <>
      <PageHeader
        title={t('packages.import')}
        description={t('packages.importHelp')}
      />
      <ImportDialog
        onClose={() =>
          navigate(
            me.permissions.includes('package:read') ? '/packages' : '/',
            { replace: true },
          )
        }
      />
    </>
  )
}
function ImportDialog({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation(),
    cache = useQueryClient(),
    state = useAction(),
    inputRef = useRef<HTMLInputElement>(null),
    [file, setFile] = useState<File>(),
    [result, setResult] = useState<Record<string, unknown>>()
  const submit = () =>
    void state.run(async () => {
      if (!file) return
      const form = new FormData()
      form.append('file', file)
      const data = await api<Record<string, unknown>>(
        '/packages/import',
        'POST',
        form,
      )
      setResult(data)
      await cache.invalidateQueries({ queryKey: ['packages'] })
    })
  const details =
    state.error instanceof ApiError ? state.error.details : undefined
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('packages.import')}
      description={t('packages.importHelp')}
      wide
    >
      <div
        className="drop-zone"
        onDragOver={(event) => event.preventDefault()}
        onDrop={(event) => {
          event.preventDefault()
          setFile(event.dataTransfer.files[0])
          setResult(undefined)
          state.clear()
        }}
      >
        <Upload size={30} />
        <p>{t('packages.drop')}</p>
        <input
          ref={inputRef}
          hidden
          type="file"
          accept=".sfpkg"
          aria-label={t('packages.select')}
          onChange={(event) => {
            setFile(event.target.files?.[0])
            setResult(undefined)
            state.clear()
          }}
        />
        <Button
          variant="outline"
          onClick={() => inputRef.current?.click()}
          disabled={state.pending}
        >
          {t('packages.select')}
        </Button>
        {file && (
          <strong>
            {file.name} · {(file.size / 1024).toFixed(1)} KiB
          </strong>
        )}
      </div>
      <ErrorNotice error={state.error} />
      {details && <ImportReport report={details} />}{' '}
      {result && (
        <>
          <p className="notice notice-success">{t('packages.imported')}</p>
          <ImportReport report={result} />
        </>
      )}
      <div className="dialog-actions">
        <Button variant="outline" onClick={onClose}>
          {t('common.close')}
        </Button>
        <Button
          disabled={!result && (!file || state.pending)}
          onClick={result ? onClose : submit}
        >
          {t(result ? 'packages.done' : 'packages.import')}
        </Button>
      </div>
    </Dialog>
  )
}
function UnclassifiedNotice({ count }: { count: number }) {
  const { t } = useTranslation()
  if (count <= 0) return null
  return <p className="notice notice-warning">{t('packages.unclassified', { count })}</p>
}
function ImportReport({ report }: { report: Record<string, unknown> }) {
  const { t } = useTranslation()
  const validation = report.validation as
    | { errors?: unknown[]; warnings?: unknown[] }
    | undefined
  const tests = report.tests as
    | { generated?: number; cases?: { status: string; tags?: string[] }[] }
    | undefined
  const cases = tests?.cases ?? []
  return (
    <div className="resource-stack">
      <UnclassifiedNotice count={Number(report.unclassifiedCount ?? 0)} />
      {validation && (
        <p>
          {t('packages.validationSummary', {
            errors: validation.errors?.length ?? 0,
            warnings: validation.warnings?.length ?? 0,
          })}
        </p>
      )}
      {tests && (
        <p>
          {t('packages.testSummary', {
            passed: cases.filter((test) => test.status === 'PASS').length,
            failed: cases.filter((test) => test.status === 'FAIL').length,
            skipped: cases.filter(
              (test) => !['PASS', 'FAIL'].includes(test.status),
            ).length,
            generated:
              tests.generated ??
              cases.filter((test) => test.tags?.includes('generated')).length,
          })}
        </p>
      )}
      <details>
        <summary>{t('packages.originalJSON')}</summary>
        <JsonViewer value={{ validation, tests }} label={t('packages.tests')} />
      </details>
    </div>
  )
}
export function PackagePage() {
  const { id } = useParams(),
    { t, i18n } = useTranslation(),
    me = useMe(),
    cache = useQueryClient(),
    state = useAction(),
    [tab, setTab] = useState('overview'),
    [confirmation, setConfirmation] = useState<'disabled' | 'delete'>()
  const query = useQuery({
    queryKey: ['package', id],
    queryFn: () => api<PackageDetail>('/packages/' + id),
  })
  if (query.isPending) return <Loading />
  if (query.error)
    return (
      <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
    )
  const p = query.data,
    vendorTitle = (p.manifest?.catalog as { vendor?: { title?: Record<string, string> } } | undefined)?.vendor?.title,
    manage = me.permissions.includes('package:manage')
  const changeStatus = async (status: string) => {
    await api('/packages/' + id, 'PATCH', { status })
    await cache.invalidateQueries({ queryKey: ['package', id] })
    await cache.invalidateQueries({ queryKey: ['packages'] })
  }
  return (
    <>
      <Link className="back-link" to="/packages">
        <ArrowLeft size={14} />
        {t('nav.packages')}
      </Link>
      <PageHeader
        title={localized(p.displayName, i18n.language, p.name)}
        description={p.name + ' @ ' + p.version}
        actions={
          manage && (
            <>
              <Button
                variant="outline"
                disabled={state.pending}
                onClick={() =>
                  p.status === 'active'
                    ? setConfirmation('disabled')
                    : void state.run(() => changeStatus('active'))
                }
              >
                {t(
                  p.status === 'active'
                    ? 'packages.disable'
                    : 'packages.enable',
                )}
              </Button>
              <Button
                variant="outline"
                onClick={() => setConfirmation('delete')}
              >
                {t('packages.delete')}
              </Button>
            </>
          )
        }
      />
      <ErrorNotice error={state.error} />
      <UnclassifiedNotice count={p.unclassifiedCount ?? 0} />
      {!p.redistributable && (
        <p className="notice notice-warning">{t('packages.restricted')}</p>
      )}
      <div className="card resource-detail">
        <ResourceTabs
          label={t('nav.packages')}
          value={tab}
          onChange={setTab}
          tabs={[
            'overview',
            'datasets',
            'operations',
            'bindings',
            'credentials',
            'tests',
            'source',
            'readme',
          ].map((id) => ({ id, label: t('packages.' + id) }))}
        />
        <div role="tabpanel" className="resource-panel">
          {tab === 'overview' && (
            <>
            <DetailGrid
              items={[
                [t('resource.vendor'), localized(vendorTitle, i18n.language, p.vendor)],
                [t('resource.type'), p.deviceTypes.join(', ')],
                [t('resource.status'), t('common.' + p.status)],
                [t('packages.auth'), p.authType],
                [t('packages.license'), p.license],
                [t('packages.digest'), <code>{p.digest}</code>],
              ]}
            />
            <PackageContents datasets={p.datasets ?? []} capabilities={p.support?.capabilities ?? []} />
            </>
          )}{' '}
          {tab === 'datasets' && (
            <div className="resource-stack">
              {!p.datasets?.length && (
                <EmptyState
                  title={t("packages.noDatasets")}
                  description={t("packages.noDatasetsHelp")}
                />
              )}
              {p.datasets?.map((dataset) => (
                <section className="operation-card" key={dataset.id}>
                  <h3>
                    {datasetLabel(dataset, i18n.language)}
                  </h3>
                  <p className="hint">{dataset.id}</p>
                  <p>
                    {t("packages.datasetLimit", { count: dataset.maxRows })}
                  </p>
                  <p>
                    {t(
                      dataset.timePushdown
                        ? "packages.timePushdown"
                        : "packages.timeLocal",
                    )}
                  </p>
                  <h4>{t("packages.pushdown")}</h4>
                  {Object.entries(dataset.pushdown).map(([key, ops]) => (
                    <p key={key}>
                      <code>
                        {key}: {ops.join(", ")}
                      </code>
                    </p>
                  ))}
                  {!Object.keys(dataset.pushdown).length && (
                    <p className="muted">{t("common.none")}</p>
                  )}
                </section>
              ))}
            </div>
          )}
          {tab === 'operations' && (
            <div className="resource-stack">
              {p.operations.map((op) => (
                <details className="operation-card" key={op.id}>
                  <summary>
                    <div>
                      <strong>
                        {localized(op.title, i18n.language, op.id)}
                      </strong>
                      <code>{op.id}</code>
                    </div>
                    <RiskBadge risk={op.risk} />
                  </summary>
                  <div className="schema-pair">
                    <JsonViewer value={op.input} label={t('resource.input')} />
                    <JsonViewer
                      value={op.output}
                      label={t('resource.output')}
                    />
                  </div>
                  {op.sourceRef && <p className="hint">{op.sourceRef}</p>}
                </details>
              ))}
            </div>
          )}{' '}
          {tab === 'bindings' && (
            <div className="resource-stack">
              <PackageContents showDatasets={false} datasets={[]} capabilities={p.support?.capabilities ?? []} />
              {p.bindings.map((binding) => (
                <JsonViewer
                  key={binding.capability}
                  value={binding}
                  label={binding.capability}
                />
              ))}
            </div>
          )}{' '}
          {tab === 'credentials' && <CredentialFields schema={p.credentials} />}{' '}
          {tab === 'tests' && <TestResults report={p.tests} />}{' '}
          {tab === 'source' && (
            <>
              <DetailGrid
                items={[
                  [t('packages.license'), p.license],
                  [t('resource.vendor'), localized(vendorTitle, i18n.language, p.vendor)],
                ]}
              />
              <JsonViewer value={p.source} label={t('packages.source')} />
              {p.conversionReport && (
                <>
                  <h3>{t('packages.conversion')}</h3>
                  <pre className="readme">{p.conversionReport}</pre>
                </>
              )}
            </>
          )}{' '}
          {tab === 'readme' && <pre className="readme">{p.readme}</pre>}
        </div>
      </div>
      {confirmation && (
        <ConfirmDialog
          action={t(
            confirmation === 'delete' ? 'packages.delete' : 'packages.disable',
          )}
          name={p.name + '@' + p.version}
          onClose={() => setConfirmation(undefined)}
          onConfirm={async () => {
            if (confirmation === 'delete') {
              await api('/packages/' + id, 'DELETE')
              await cache.invalidateQueries({ queryKey: ['packages'] })
              window.location.assign('/packages')
            } else await changeStatus('disabled')
            setConfirmation(undefined)
          }}
        />
      )}
    </>
  )
}
function CredentialFields({ schema }: { schema: JsonSchema }) {
  const { t, i18n } = useTranslation()
  return (
    <div className="credential-catalog">
      {Object.entries(schema.properties ?? {}).map(([key, field]) => (
        <article className="credential-row" key={key}>
          <div>
            <strong>{localized(field.title, i18n.language, key)}</strong>
            <code>{key}</code>
          </div>
          <span>
            {Array.isArray(field.type) ? field.type.join(' | ') : field.type}
          </span>
          {field['x-sf-secret'] && (
            <Badge tone="warning">{t('schema.secretHelp')}</Badge>
          )}
          {field.description && (
            <p className="hint">
              {localized(field.description, i18n.language)}
            </p>
          )}
          {field.type === 'object' && <CredentialFields schema={field} />}
        </article>
      ))}
    </div>
  )
}
function TestResults({ report }: { report: PackageDetail['tests'] }) {
  const { t } = useTranslation()
  if (!report.cases?.length)
    return <p className="muted">{t('packages.testsSkipped')}</p>
  const generated =
      report.generated ??
      report.cases.filter((test) => test.tags?.includes('generated')).length,
    manual = report.manual ?? report.cases.length - generated
  return (
    <div className="resource-stack">
      <div className="result-heading">
        <Badge>{t('packages.generatedCount', { count: generated })}</Badge>
        <Badge>{t('packages.manualCount', { count: manual })}</Badge>
      </div>
      {generated > 0 && <p className="hint">{t('packages.generatedHelp')}</p>}
      {report.cases.map((test) => (
        <article className="test-case" key={test.name}>
          <Badge
            tone={
              test.status === 'PASS'
                ? 'good'
                : test.status === 'FAIL'
                  ? 'warning'
                  : 'neutral'
            }
          >
            {t(
              test.status === 'PASS'
                ? 'packages.pass'
                : test.status === 'FAIL'
                  ? 'packages.fail'
                  : 'packages.skipped',
            )}
          </Badge>
          <span>{test.name}</span>
          {test.tags?.includes('generated') && (
            <Badge>{t('packages.generated')}</Badge>
          )}
          {test.message && <p className="hint">{test.message}</p>}
        </article>
      ))}
    </div>
  )
}
