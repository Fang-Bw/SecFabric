import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type { ColumnDef } from '@tanstack/react-table'
import { ShieldCheck, Filter } from 'lucide-react'
import { api, queryString } from '../lib/api'
import type { AuditEvent, Page, Verify } from '../lib/types'
import { formatDate } from '../lib/utils'
import { Button } from '../components/ui/button'
import { Dialog } from '../components/ui/dialog'
import {
  Badge,
  ErrorNotice,
  Field,
  Input,
  PageHeader,
  useAction,
} from '../components/shared'
import { DataTable, Pagination } from '../components/data-table'
const initial = {
  from: '',
  to: '',
  actorName: '',
  action: '',
  resourceKind: '',
  resourceId: '',
}
export function AuditPage() {
  const { t, i18n } = useTranslation(),
    state = useAction()
  const [draft, setDraft] = useState(initial),
    [filters, setFilters] = useState(initial),
    [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20),
    [detail, setDetail] = useState<AuditEvent | null>(null),
    [verified, setVerified] = useState<Verify | null>(null),
    [rangeError, setRangeError] = useState(false)
  const query = useQuery({
    queryKey: ['audit', page, pageSize, filters],
    queryFn: () =>
      api<Page<AuditEvent>>(
        '/audit' +
          queryString({
            ...filters,
            from: filters.from ? new Date(filters.from).toISOString() : '',
            to: filters.to ? new Date(filters.to).toISOString() : '',
            page,
            pageSize,
          }),
      ),
  })
  const columns: ColumnDef<AuditEvent>[] = [
    {
      accessorKey: 'ts',
      header: t('audit.timestamp'),
      cell: ({ row }) => formatDate(row.original.ts, i18n.language),
    },
    {
      accessorKey: 'actorName',
      header: t('audit.actorName'),
      cell: ({ row }) => (
        <div className="cell-stack">
          <span>{row.original.actorName || t('common.noData')}</span>
          <small className="muted">#{row.original.actorId}</small>
        </div>
      ),
    },
    {
      accessorKey: 'action',
      header: t('audit.action'),
      enableHiding: false,
      cell: ({ row }) => (
        <span title={row.original.action}>
          {t('audit.action.' + row.original.action, {
            defaultValue: row.original.action,
          })}
        </span>
      ),
    },
    { accessorKey: 'resourceKind', header: t('audit.resourceKind') },
    { accessorKey: 'resourceId', header: t('audit.resourceId') },
    {
      accessorKey: 'result',
      header: t('audit.result'),
      cell: ({ row }) => (
        <Badge tone={row.original.result === 'success' ? 'good' : 'warning'}>
          {t('audit.result.' + row.original.result, {
            defaultValue: row.original.result,
          })}
        </Badge>
      ),
    },
    {
      id: 'actions',
      header: t('common.actions'),
      enableHiding: false,
      cell: ({ row }) => (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setDetail(row.original)}
        >
          {t('common.details')}
        </Button>
      ),
    },
  ]
  return (
    <>
      <PageHeader
        title={t('audit.title')}
        description={t('audit.subtitle')}
        actions={
          <Button
            variant="outline"
            disabled={state.pending}
            onClick={() =>
              void state.run(async () =>
                setVerified(await api<Verify>('/audit/verify')),
              )
            }
          >
            <ShieldCheck size={17} />
            {t(state.pending ? 'common.loading' : 'audit.verify')}
          </Button>
        }
      />
      <ErrorNotice error={state.error} />
      {verified && (
        <div
          role="status"
          className={`notice ${verified.ok ? 'notice-success' : 'notice-error'}`}
        >
          <ShieldCheck size={19} />
          {t(verified.ok ? 'audit.verified' : 'audit.broken', {
            count: verified.checked,
            id: verified.brokenAt,
          })}
        </div>
      )}
      <form
        className="filter-card"
        onSubmit={(event) => {
          event.preventDefault()
          const invalid = Boolean(
            draft.from && draft.to && new Date(draft.from) > new Date(draft.to),
          )
          setRangeError(invalid)
          if (!invalid) {
            setFilters(draft)
            setPage(1)
          }
        }}
      >
        <div className="filter-grid">
          {(Object.keys(initial) as (keyof typeof initial)[]).map((key) => (
            <Field
              key={key}
              label={t(key === 'actorName' ? 'audit.username' : 'audit.' + key)}
            >
              <Input
                type={
                  key === 'from' || key === 'to'
                    ? 'datetime-local'
                    : key === 'actorName'
                      ? 'search'
                      : 'text'
                }
                list={key === 'actorName' ? 'audit-usernames' : undefined}
                placeholder={
                  key === 'actorName' ? t('audit.usernameHelp') : undefined
                }
                value={draft[key]}
                onChange={(event) =>
                  setDraft({ ...draft, [key]: event.target.value })
                }
              />
            </Field>
          ))}
        </div>
        <datalist id="audit-usernames">
          {Array.from(
            new Set(
              query.data?.items.map((event) => event.actorName).filter(Boolean),
            ),
          ).map((name) => (
            <option key={name} value={name} />
          ))}
        </datalist>
        {rangeError && (
          <p role="alert" className="field-error">
            {t('audit.range')}
          </p>
        )}
        <div className="actions">
          <Button type="submit" variant="outline">
            <Filter size={15} />
            {t('audit.filters')}
          </Button>
          <Button
            type="button"
            variant="ghost"
            onClick={() => {
              setDraft(initial)
              setFilters(initial)
              setPage(1)
              setRangeError(false)
            }}
          >
            {t('audit.clear')}
          </Button>
        </div>
      </form>
      <DataTable
        data={query.data?.items ?? []}
        columns={columns}
        loading={query.isPending}
        error={query.error}
        retry={() => void query.refetch()}
      />
      <Pagination
        page={page}
        pageSize={pageSize}
        total={query.data?.total ?? 0}
        setPage={setPage}
        setPageSize={setPageSize}
      />
      {detail && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setDetail(null)
          }}
          title={t('audit.detail')}
          wide
        >
          <pre className="json-detail">{JSON.stringify(detail, null, 2)}</pre>
        </Dialog>
      )}
    </>
  )
}
