import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  flexRender,
  getCoreRowModel,
  useReactTable,
  type ColumnDef,
  type VisibilityState,
  type OnChangeFn,
} from '@tanstack/react-table'
import * as Dropdown from '@radix-ui/react-dropdown-menu'
import { Columns3, Check } from 'lucide-react'
import { Button } from './ui/button'
import { EmptyState, ErrorNotice } from './shared'
export function DataTable<T>({
  data,
  columns,
  loading,
  error,
  retry,
  emptyTitle,
  emptyHelp,
  initialVisibility = {},
  columnTitles = {},
  visibility: controlledVisibility,
  onVisibilityChange,
  hideToolbar = false,
}: {
  data: T[]
  columns: ColumnDef<T>[]
  loading?: boolean
  error?: unknown
  retry?: () => void
  emptyTitle?: string
  emptyHelp?: string
  initialVisibility?: VisibilityState
  columnTitles?: Record<string, string>
  visibility?: VisibilityState
  onVisibilityChange?: OnChangeFn<VisibilityState>
  hideToolbar?: boolean
}) {
  const { t } = useTranslation(),
    [visibility, setVisibility] = useState<VisibilityState>(initialVisibility),
    [compact, setCompact] = useState(false)
  const table = useReactTable({
    data,
    columns,
    getCoreRowModel: getCoreRowModel(),
    state: { columnVisibility: controlledVisibility ?? visibility },
    onColumnVisibilityChange: onVisibilityChange ?? setVisibility,
  })
  if (error) return <ErrorNotice error={error} onRetry={retry} />
  return (
    <div className="data-table">
      {!hideToolbar && (
      <div className="table-toolbar">
        <Dropdown.Root>
          <Dropdown.Trigger asChild>
            <Button size="sm" variant="outline">
              <Columns3 size={15} />
              {t('common.columns')}
            </Button>
          </Dropdown.Trigger>
          <Dropdown.Portal>
            <Dropdown.Content className="dropdown-content" align="end">
              {table
                .getAllLeafColumns()
                .filter((column) => column.getCanHide())
                .map((column) => (
                  <Dropdown.CheckboxItem
                    key={column.id}
                    className="dropdown-item"
                    checked={column.getIsVisible()}
                    onCheckedChange={(value) => column.toggleVisibility(value)}
                    onSelect={(event) => event.preventDefault()}
                  >
                    <span className="check-space">
                      <Dropdown.ItemIndicator>
                        <Check size={14} />
                      </Dropdown.ItemIndicator>
                    </span>
                    {typeof column.columnDef.header === 'string'
                      ? column.columnDef.header
                      : column.id}
                  </Dropdown.CheckboxItem>
                ))}
            </Dropdown.Content>
          </Dropdown.Portal>
        </Dropdown.Root>
        <label className="density-label">
          {t('common.density')}
          <select
            value={compact ? 'compact' : 'comfortable'}
            onChange={(event) => setCompact(event.target.value === 'compact')}
          >
            <option value="comfortable">{t('common.comfortable')}</option>
            <option value="compact">{t('common.compact')}</option>
          </select>
        </label>
      </div>
      )}
      <div className={`table-scroll ${compact ? 'table-compact' : ''}`}>
        <table>
          <thead>
            {table.getHeaderGroups().map((group) => (
              <tr key={group.id}>
                {group.headers.map((header) => (
                  <th key={header.id} title={columnTitles[header.column.id]}>
                    {header.isPlaceholder
                      ? null
                      : flexRender(
                          header.column.columnDef.header,
                          header.getContext(),
                        )}
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody>
            {loading
              ? Array.from({ length: 4 }, (_, index) => (
                  <tr key={index}>
                    <td colSpan={columns.length}>
                      <div
                        className="skeleton"
                        aria-label={t('common.loading')}
                      />
                    </td>
                  </tr>
                ))
              : table.getRowModel().rows.map((row) => (
                  <tr key={row.id}>
                    {row.getVisibleCells().map((cell) => (
                      <td key={cell.id}>
                        {flexRender(
                          cell.column.columnDef.cell,
                          cell.getContext(),
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
          </tbody>
        </table>
        {!loading && data.length === 0 && (
          <EmptyState title={emptyTitle} description={emptyHelp} />
        )}
      </div>
    </div>
  )
}
export function Pagination({
  page,
  total,
  pageSize,
  setPage,
  setPageSize,
}: {
  page: number
  total: number
  pageSize: number
  setPage: (page: number) => void
  setPageSize: (size: number) => void
}) {
  const { t } = useTranslation()
  return (
    <div className="pagination">
      <span className="muted">{t('common.pagination', { page, total })}</span>
      <div className="actions">
        <label>
          {t('common.rows')}{' '}
          <select
            aria-label={t('common.rows')}
            value={pageSize}
            onChange={(event) => {
              setPageSize(Number(event.target.value))
              setPage(1)
            }}
          >
            {[10, 20, 50, 100].map((size) => (
              <option key={size}>{size}</option>
            ))}
          </select>
        </label>
        <Button
          variant="outline"
          size="sm"
          disabled={page <= 1}
          onClick={() => setPage(page - 1)}
        >
          {t('common.previous')}
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={page * pageSize >= total}
          onClick={() => setPage(page + 1)}
        >
          {t('common.next')}
        </Button>
      </div>
    </div>
  )
}
