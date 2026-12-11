import { useState } from 'react'
import { DeviceSupport } from '../components/device-support'
import { DeviceStatus } from '../components/device-status'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Plus, Server, Pencil } from 'lucide-react'
import { api, ApiError, queryString } from '../lib/api'
import type { Page } from '../lib/types'
import {
  allPackages,
  credentialParts,
  localized,
  schemaDefaults,
  type Device,
  type PackageDetail,
  type PackageSummary,
  type JsonObject,
  type ProbeResult,
  type PackageSwitch,
} from '../lib/resources'
import { useMe } from '../lib/auth'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import { APIErrorMessage } from '../components/api-error'
import {
  PageHeader,
  Input,
  ErrorNotice,
  Loading,
  EmptyState,
  ConfirmDialog,
  useAction,
} from '../components/shared'
import { DataTable, Pagination } from '../components/data-table'
import {
  DetailGrid,
  HealthBadge,
  JsonViewer,
  Labels,
  LabelSelector,
  ResourceTabs,
  ResultWarnings,
} from '../components/resource-widgets'
import { SchemaFields, validateSchema } from '../components/schema-form'
export function DevicesPage() {
  const { t } = useTranslation(),
    me = useMe(),
    [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20),
    [keyword, setKeyword] = useState(''),
    [healthStatus, setHealth] = useState(''),
    [labels, setLabels] = useState<Record<string, string>>({})
  const params = {
      page,
      pageSize,
      keyword,
      healthStatus,
      labels: Object.keys(labels).length ? JSON.stringify(labels) : undefined,
    },
    query = useQuery({
      queryKey: ['devices', params],
      queryFn: () => api<Page<Device>>('/devices' + queryString(params)),
    })
  return (
    <>
      <PageHeader
        title={t('nav.devices')}
        description={t('devices.subtitle')}
        actions={
          me.permissions.includes('device:write') && (
            <Button asChild>
              <Link to="/devices/new">
                <Plus size={16} />
                {t('devices.new')}
              </Link>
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
          <select
            aria-label={t('resource.health')}
            value={healthStatus}
            onChange={(event) => {
              setHealth(event.target.value)
              setPage(1)
            }}
          >
            <option value="">{t('resource.all')}</option>
            {['healthy', 'degraded', 'down', 'unknown'].map((status) => (
              <option key={status} value={status}>
                {t('resource.' + status)}
              </option>
            ))}
          </select>
        </div>
        <div className="filter-labels">
          <LabelSelector
            value={labels}
            onChange={(value) => {
              setLabels(value)
              setPage(1)
            }}
            matched={query.data?.total}
          />
        </div>
        <DataTable
          data={query.data?.items ?? []}
          loading={query.isPending}
          error={query.error}
          retry={() => void query.refetch()}
          emptyTitle={t('devices.empty')}
          emptyHelp={t('devices.emptyHelp')}
          columns={[
            {
              accessorKey: 'name',
              header: t('resource.name'),
              cell: ({ row }) => (
                <Link
                  className="resource-link"
                  to={'/devices/' + row.original.id}
                >
                  <Server size={16} />
                  {row.original.name}
                </Link>
              ),
            },
            {
              accessorKey: 'healthStatus',
              header: t('resource.health'),
              cell: ({ row }) => (
                <HealthBadge status={row.original.healthStatus} />
              ),
            },
            {
              id: 'package',
              header: t('resource.package'),
              cell: ({ row }) => (
                <div>
                  {row.original.packageName}
                  <small className="muted block">
                    {row.original.packageVersion}
                  </small>
                </div>
              ),
            },
            {
              id: 'labels',
              header: t('labels.title'),
              cell: ({ row }) => <Labels value={row.original.labels} />,
            },
            {
              accessorKey: 'productVersion',
              header: t('devices.firmware'),
              cell: ({ row }) => row.original.productVersion || '—',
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
    </>
  )
}
export function DeviceWizardPage() {
  const { id } = useParams(),
    packages = useQuery({
      queryKey: ['package-options'],
      queryFn: allPackages,
    }),
    initial = useQuery({
      queryKey: ['device', id],
      queryFn: () => api<Device>('/devices/' + id),
      enabled: Boolean(id),
    })
  if (packages.isPending || (id && initial.isPending)) return <Loading />
  if (packages.error || initial.error)
    return <ErrorNotice error={packages.error ?? initial.error} />
  return (
    <DeviceWizard
      key={id ?? 'new'}
      packages={packages.data ?? []}
      initial={initial.data}
    />
  )
}
function DeviceWizard({
  packages,
  initial,
}: {
  packages: PackageSummary[]
  initial?: Device
}) {
  const { t } = useTranslation(),
    navigate = useNavigate(),
    cache = useQueryClient(),
    state = useAction(),
    [step, setStep] = useState(0),
    [name, setName] = useState(initial?.name ?? ''),
    [packageID, setPackageID] = useState(
      String(
        packages.find(
          (p) =>
            p.name === initial?.packageName &&
            p.version === initial?.packageVersion,
        )?.id ?? '',
      ),
    ),
    [value, setValue] = useState<JsonObject>(initial?.config ?? {}),
    [labels, setLabels] = useState<Record<string, string>>(
      initial?.labels ?? {},
    ),
    [enabled, setEnabled] = useState(initial?.enabled ?? true),
    [errors, setErrors] = useState<Record<string, string>>({}),
    [probe, setProbe] = useState<ProbeResult>(),
    [confirmFailed, setConfirmFailed] = useState(false),
    [probeFailed, setProbeFailed] = useState(false)
  const pkg = useQuery({
    queryKey: ['package', packageID],
    queryFn: () => api<PackageDetail>('/packages/' + packageID),
    enabled: Boolean(packageID),
  })
  const next = () => {
    if (step === 0) {
      if (!name.trim() || !pkg.data) {
        setErrors({ name: 'schema.required' })
        return
      }
      if (!initial) setValue(schemaDefaults(pkg.data.credentials))
    }
    if (step === 1 && pkg.data) {
      const errors = validateSchema(
        pkg.data.credentials,
        value,
        initial?.secrets,
      )
      setErrors(errors)
      if (Object.keys(errors).length) return
    }
    setErrors({})
    setStep(step + 1)
  }
  const save = () =>
    void state.run(async () => {
      if (!pkg.data) return
      const parts = credentialParts(pkg.data.credentials, value),
        body = {
          name,
          labels,
          enabled,
          ...parts,
          ...(!initial
            ? { packageName: pkg.data.name, packageVersion: pkg.data.version }
            : {}),
        }
      const saved = await api<Device>(
        initial ? '/devices/' + initial.id : '/devices',
        initial ? 'PATCH' : 'POST',
        body,
      ).catch((error: unknown) => {
        if (
          error instanceof ApiError &&
          error.code === 'SF_CREDENTIAL_SCHEMA'
        ) {
          const fields = error.details.fields
          if (fields && typeof fields === 'object') {
            setErrors(
              Object.fromEntries(
                Object.keys(fields).map((key) => [key, 'schema.invalid']),
              ),
            )
            setStep(1)
          }
        }
        throw error
      })
      await cache.invalidateQueries({ queryKey: ['devices'] })
      await cache.invalidateQueries({ queryKey: ['device'] })
      navigate('/devices/' + saved.id)
    })
  const test = () =>
    void state.run(async () => {
      if (!pkg.data) return
      setProbe(undefined)
      setProbeFailed(false)
      try {
        const result = await api<ProbeResult>('/devices/probe', 'POST', {
          packageName: pkg.data.name,
          packageVersion: pkg.data.version,
          ...credentialParts(pkg.data.credentials, value),
        })
        setProbe(result)
        setProbeFailed(!result.success)
      } catch (error) {
        setProbeFailed(true)
        throw error
      }
    })
  const steps = [
    'devices.selectPackage',
    'devices.configure',
    'labels.title',
    'devices.testSave',
  ]
  return (
    <>
      <Link className="back-link" to="/devices">
        <ArrowLeft size={14} />
        {t('nav.devices')}
      </Link>
      <PageHeader
        title={t(initial ? 'devices.edit' : 'devices.new')}
        description={t('devices.subtitle')}
      />
      <div className="wizard">
        <ol className="wizard-progress">
          {steps.map((title, index) => (
            <li
              key={title}
              className={
                step === index ? 'current' : step > index ? 'done' : ''
              }
            >
              <span>{index + 1}</span>
              {t(title)}
            </li>
          ))}
        </ol>
        <section className="card wizard-body">
          <h2>{t(steps[step])}</h2>
          <ErrorNotice error={state.error ?? pkg.error} />
          {step === 0 && (
            <div className="schema-fields">
              <div className="field">
                <label htmlFor="device-name">{t('resource.name')}</label>
                <Input
                  id="device-name"
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                />
                {errors.name && (
                  <p role="alert" className="field-error">
                    {t(errors.name)}
                  </p>
                )}
              </div>
              <div className="field">
                <label htmlFor="device-package">
                  {t('devices.selectPackage')}
                </label>
                <select
                  id="device-package"
                  disabled={Boolean(initial)}
                  value={packageID}
                  onChange={(event) => {
                    setPackageID(event.target.value)
                    setProbe(undefined)
                  }}
                >
                  <option value="">—</option>
                  {packages
                    .filter((p) => p.status === 'active')
                    .map((p) => (
                      <option value={p.id} key={p.id}>
                        {p.name} @ {p.version}
                      </option>
                    ))}
                </select>
              </div>
              {packages.length === 0 && (
                <EmptyState description={t('packages.emptyHelp')} />
              )}
            </div>
          )}
          {step === 1 && pkg.data && (
            <SchemaFields
              schema={pkg.data.credentials}
              value={value}
              onChange={(next) => {
                setValue(next)
                setProbe(undefined)
              }}
              storedSecrets={initial?.secrets}
              errors={errors}
            />
          )}{' '}
          {step === 2 && (
            <div className="resource-stack">
              <div className="notice">
                <strong>{t('devices.xdrTagGuideTitle')}</strong>
                <p className="hint">{t('devices.xdrTagGuideHelp')}</p>
                <div className="ds-toolbar">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() =>
                      setLabels({
                        ...labels,
                        'sf.role': 'vendor',
                        'xdr.data_domain': labels['xdr.data_domain'] || 'default',
                      })
                    }
                  >
                    {t('devices.presetVendor')}
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() =>
                      setLabels({
                        ...labels,
                        'sf.role': 'xdr-internal',
                        'xdr.data_domain': labels['xdr.data_domain'] || 'default',
                      })
                    }
                  >
                    {t('devices.presetXdrInternal')}
                  </Button>
                </div>
              </div>
              <LabelSelector value={labels} onChange={setLabels} />
            </div>
          )}{' '}
          {step === 3 && (
            <>
              <p className="muted">
                {t(initial ? 'devices.editTestHelp' : 'devices.testHelp')}
              </p>
              <DetailGrid
                items={[
                  [t('resource.name'), name],
                  [
                    t('resource.package'),
                    pkg.data?.name + ' @ ' + pkg.data?.version,
                  ],
                  [t('labels.title'), <Labels value={labels} />],
                ]}
              />
              <label className="checkbox-label">
                <input
                  type="checkbox"
                  checked={enabled}
                  onChange={(event) => setEnabled(event.target.checked)}
                />
                {t('devices.enabled')}
              </label>
              <Button variant="outline" disabled={state.pending} onClick={test}>
                {t('resource.test')}
              </Button>
              {probe && <ProbeNotice result={probe} />}
            </>
          )}
          <div className="wizard-actions">
            <Button
              variant="outline"
              disabled={step === 0 || state.pending}
              onClick={() => setStep(step - 1)}
            >
              {t('resource.back')}
            </Button>
            {step < 3 ? (
              <Button
                disabled={state.pending || (step === 0 && pkg.isPending)}
                onClick={next}
              >
                {t('common.stepNext')}
              </Button>
            ) : (
              <Button
                disabled={state.pending}
                onClick={() => (probeFailed ? setConfirmFailed(true) : save())}
              >
                {t('common.save')}
              </Button>
            )}
          </div>
        </section>
      </div>
      <Dialog
        open={confirmFailed}
        onOpenChange={setConfirmFailed}
        title={t('devices.saveFailedTitle')}
        description={t('devices.saveFailedHelp')}
        closable={!state.pending}
      >
        <div className="dialog-actions">
          <Button
            variant="outline"
            disabled={state.pending}
            onClick={() => setConfirmFailed(false)}
          >
            {t('common.cancel')}
          </Button>
          <Button
            disabled={state.pending}
            onClick={() => {
              setConfirmFailed(false)
              save()
            }}
          >
            {t('devices.saveAnyway')}
          </Button>
        </div>
      </Dialog>
    </>
  )
}
export function ProbeNotice({ result }: { result: ProbeResult }) {
  const { t } = useTranslation()
  return (
    <div className="probe-notice">
      <div
        className={
          'notice ' + (result.success ? 'notice-success' : 'notice-error')
        }
      >
        <div>
          <strong>
            {t(result.success ? 'resource.testOK' : 'resource.testFailed')}
          </strong>
          <p>
            {result.productVersion && <>{result.productVersion} · </>}
            {t('resource.duration', { ms: result.latencyMs })}
          </p>
          {result.error && <APIErrorMessage error={result.error} />}
        </div>
      </div>
      <ResultWarnings {...result} />
    </div>
  )
}
export function DevicePage() {
  const { id } = useParams(),
    { t } = useTranslation(),
    me = useMe(),
    navigate = useNavigate(),
    cache = useQueryClient(),
    state = useAction(),
    [tab, setTab] = useState('overview'),
    [probe, setProbe] = useState<ProbeResult>(),
    [confirmation, setConfirmation] = useState(false),
    [switching, setSwitching] = useState(false)
  const query = useQuery({
      queryKey: ['device', id],
      queryFn: () => api<Device>('/devices/' + id),
    }),
    packages = useQuery({
      queryKey: ['package-options'],
      queryFn: allPackages,
      enabled: me.permissions.includes('package:read'),
    })
  const packageID = packages.data?.find(
      (p) =>
        p.name === query.data?.packageName &&
        p.version === query.data?.packageVersion,
    )?.id,
    pkg = useQuery({
      queryKey: ['package', String(packageID)],
      queryFn: () => api<PackageDetail>('/packages/' + packageID),
      enabled: Boolean(packageID),
    })
  if (query.isPending) return <Loading />
  if (query.error) return <ErrorNotice error={query.error} />
  const d = query.data,
    write = me.permissions.includes('device:write'),
    debug = me.permissions.includes('query:execute')
  return (
    <>
      <Link className="back-link" to="/devices">
        <ArrowLeft size={14} />
        {t('nav.devices')}
      </Link>
      <PageHeader
        title={d.name}
        description={d.packageName + ' @ ' + d.packageVersion}
        actions={
          write && (
            <>
              <Button variant="outline" asChild>
                <Link to={'/devices/' + id + '/edit'}>
                  <Pencil size={14} />
                  {t('common.edit')}
                </Link>
              </Button>
              <Button
                variant="outline"
                onClick={() =>
                  void state.run(async () => {
                    setProbe(
                      await api<ProbeResult>(
                        '/devices/' + id + '/probe',
                        'POST',
                      ),
                    )
                    await query.refetch()
                  })
                }
                disabled={state.pending}
              >
                {t('resource.test')}
              </Button>
              <Button variant="outline" onClick={() => setSwitching(true)}>
                {t('devices.switch')}
              </Button>
              <Button variant="outline" onClick={() => setConfirmation(true)}>
                {t('common.delete')}
              </Button>
            </>
          )
        }
      />
      <ErrorNotice error={state.error} />
      {probe && <ProbeNotice result={probe} />}
      <div className="card resource-detail">
        <ResourceTabs
          value={tab}
          onChange={setTab}
          label={t('nav.devices')}
          tabs={[
            { id: 'overview', label: t('packages.overview') },
            { id: 'status', label: t('status.title') },
{ id: 'support', label: t('support.title') },
            ...(debug ? [{ id: 'debug', label: t('devices.debug') }] : []),
          ]}
        />
        <div role="tabpanel" className="resource-panel">
          {tab === 'overview' && (
            <>
              <DetailGrid
                items={[
                  [
                    t('resource.health'),
                    <HealthBadge status={d.healthStatus} />,
                  ],
                  [t('devices.firmware'), d.productVersion],
                  [
                    t('devices.lastCheck'),
                    d.lastCheckedAt
                      ? new Date(d.lastCheckedAt).toLocaleString()
                      : t('common.none'),
                  ],
                  [
                    t('resource.status'),
                    t('common.' + (d.enabled ? 'active' : 'disabled')),
                  ],
                  [t('labels.title'), <Labels value={d.labels} />],
                  [
                    t('resource.package'),
                    packageID ? (
                      <Link className="text-link" to={'/packages/' + packageID}>
                        {d.packageName + ' @ ' + d.packageVersion}
                      </Link>
                    ) : (
                      d.packageName
                    ),
                  ],
                ]}
              />
              {d.healthMessage && (
                <div className="notice notice-warning">
                  <APIErrorMessage error={{ code: d.healthMessage }} />
                </div>
              )}
              <div className="schema-pair">
                <JsonViewer value={d.config} label={t('devices.config')} />
                <div>
                  <h3>{t('devices.secretStates')}</h3>
                  {Object.keys(d.secrets).map((key) => (
                    <div className="credential-state" key={key}>
                      <code>{key}</code>
                      <span className="badge badge-good">
                        {t('schema.set')}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            </>
          )}{' '}
          {tab === 'support' && <DeviceSupport support={d.support} deviceId={d.id} />}
{tab === 'status' && (packages.isLoading || pkg.isLoading ? <Loading /> : packages.error || pkg.error ? <ErrorNotice error={packages.error ?? pkg.error} /> : <DeviceStatus device={d} pkg={pkg.data} canQuery={debug} canReadPackage={me.permissions.includes('package:read')} />)}
          {tab === 'debug' &&
            (pkg.isPending ? (
              <Loading />
            ) : pkg.error ? (
              <ErrorNotice error={pkg.error} />
            ) : pkg.data ? (
              <OperationConsole device={d} pkg={pkg.data} />
            ) : (
              <EmptyState description={t('devices.noReadonly')} />
            ))}
        </div>
      </div>
      {switching && (
        <SwitchDialog
          device={d}
          packages={packages.data ?? []}
          onClose={() => setSwitching(false)}
        />
      )}{' '}
      {confirmation && (
        <ConfirmDialog
          action={t('devices.delete')}
          name={d.name}
          onClose={() => setConfirmation(false)}
          onConfirm={async () => {
            await api('/devices/' + id, 'DELETE')
            await cache.invalidateQueries({ queryKey: ['devices'] })
            navigate('/devices')
          }}
        />
      )}
    </>
  )
}
function OperationConsole({
  device,
  pkg,
}: {
  device: Device
  pkg: PackageDetail
}) {
  const { t, i18n } = useTranslation(),
    operations = pkg.operations.filter((op) => op.kind === 'readonly'),
    [operation, setOperation] = useState(operations[0]?.id ?? ''),
    [input, setInput] = useState<JsonObject>(
      schemaDefaults(operations[0]?.input ?? {}),
    ),
    [result, setResult] = useState<JsonObject>(),
    [errors, setErrors] = useState<Record<string, string>>({}),
    state = useAction()
  const op = operations.find((op) => op.id === operation)
  if (!op) return <EmptyState description={t('devices.noReadonly')} />
  const run = () => {
    const errors = validateSchema(op.input, input)
    setErrors(errors)
    if (Object.keys(errors).length) return
    void state.run(async () =>
      setResult(
        await api<JsonObject>(
          `/devices/${device.id}/operations/${encodeURIComponent(operation)}/invoke`,
          'POST',
          { input },
        ),
      ),
    )
  }
  return (
    <div className="resource-stack">
      <div className="field">
        <label htmlFor="operation">{t('devices.operation')}</label>
        <select
          id="operation"
          value={operation}
          onChange={(event) => {
            setOperation(event.target.value)
            setInput(
              schemaDefaults(
                operations.find((op) => op.id === event.target.value)?.input ??
                  {},
              ),
            )
            setResult(undefined)
          }}
        >
          {operations.map((op) => (
            <option key={op.id} value={op.id}>
              {localized(op.title, i18n.language, op.id)} · {op.id}
            </option>
          ))}
        </select>
      </div>
      <SchemaFields
        schema={op.input}
        value={input}
        onChange={setInput}
        errors={errors}
      />
      <Button disabled={state.pending} onClick={run}>
        {t('devices.invoke')}
      </Button>
      <ErrorNotice error={state.error} />
      {result && (
        <>
          <ResultWarnings
            redacted={result.redacted === true}
            insecureTLS={result.insecureTLS === true}
            truncated={result.truncated === true}
          />
          <p className="hint">
            {t('devices.consoleSummary', {
              status: String(result.status ?? 200),
              total: String(
                result.total ??
                  (Array.isArray(result.items) ? result.items.length : 0),
              ),
              latency: String(result.latencyMs ?? 0),
            })}
          </p>
          <JsonViewer
            value={
              result.data !== null && result.data !== undefined
                ? result.data
                : Array.isArray(result.items)
                  ? result.items
                  : result
            }
          />
        </>
      )}
    </div>
  )
}
function SwitchDialog({
  device,
  packages,
  onClose,
}: {
  device: Device
  packages: PackageSummary[]
  onClose: () => void
}) {
  const { t } = useTranslation(),
    cache = useQueryClient(),
    state = useAction(),
    [selected, setSelected] = useState(''),
    [preview, setPreview] = useState<PackageSwitch>()
  const apply = (dryRun: boolean) =>
    void state.run(async () => {
      const pkg = packages.find((p) => p.id === Number(selected))
      if (!pkg) return
      const result = await api<PackageSwitch>(
        '/devices/' + device.id + '/package',
        'POST',
        { packageName: pkg.name, packageVersion: pkg.version, dryRun },
      )
      setPreview(result)
      if (!dryRun) {
        await cache.invalidateQueries({ queryKey: ['device'] })
        await cache.invalidateQueries({ queryKey: ['devices'] })
        onClose()
      }
    })
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('devices.switch')}
      wide
    >
      <div className="field">
        <label htmlFor="package-version">{t('devices.newVersion')}</label>
        <select
          id="package-version"
          value={selected}
          onChange={(event) => {
            setSelected(event.target.value)
            setPreview(undefined)
          }}
        >
          <option value="">—</option>
          {packages
            .filter(
              (p) =>
                p.status === 'active' &&
                (p.name !== device.packageName ||
                  p.version !== device.packageVersion),
            )
            .map((p) => (
              <option key={p.id} value={p.id}>
                {p.name} @ {p.version}
              </option>
            ))}
        </select>
      </div>
      <ErrorNotice error={state.error} />
      {preview && (
        <div className="schema-pair">
          {(['operations', 'capabilities'] as const).map((kind) => (
            <div key={kind}>
              <h3>
                {t(
                  kind === 'operations'
                    ? 'packages.operations'
                    : 'nav.capabilities',
                )}
              </h3>
              {(['added', 'removed', 'changed'] as const).map((change) => (
                <p className="diff-row" key={change}>
                  <span>{t('devices.' + change)}</span>
                  <code>{preview[kind][change].join(', ') || '—'}</code>
                </p>
              ))}
            </div>
          ))}
        </div>
      )}
      <div className="dialog-actions">
        <Button
          variant="outline"
          onClick={() => apply(true)}
          disabled={!selected || state.pending}
        >
          {t('devices.preview')}
        </Button>
        <Button
          disabled={!preview || state.pending}
          onClick={() => apply(false)}
        >
          {t('devices.switchConfirm')}
        </Button>
      </div>
    </Dialog>
  )
}
