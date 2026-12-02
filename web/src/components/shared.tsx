import { createContext, useContext, useState, type ReactNode, type ComponentProps, useId } from 'react'
import { useTranslation } from 'react-i18next'
import { AlertCircle, Inbox, Copy, Check, LoaderCircle } from 'lucide-react'
import { ApiError } from '../lib/api'
import { APIErrorMessage } from './api-error'
import type { ErrorContext } from '../lib/api-error'
import { Button } from './ui/button'
import { Dialog } from './ui/dialog'
export const EmbeddedPageContext = createContext(false)
export function PageHeader({
  title,
  description,
  actions,
}: {
  title: string
  description?: string
  actions?: ReactNode
}) {
  const embedded = useContext(EmbeddedPageContext)
  return (
    <div className="page-header">
      <div>
        {!embedded && <h1>{title}</h1>}
        {description && <p className="muted">{description}</p>}
      </div>
      {actions && <div className="actions">{actions}</div>}
    </div>
  )
}
export function ErrorNotice({
  error,
  onRetry,
  context,
}: {
  error: unknown
  onRetry?: () => void
  context?: ErrorContext
}) {
  const { t } = useTranslation()
  if (!error) return null
  const known = error instanceof ApiError
  return (
    <div role="alert" className="notice notice-error">
      <AlertCircle size={18} />
      <div>
        {known ? (
          <APIErrorMessage error={error} context={context} />
        ) : (
          <p>{t('common.error')}</p>
        )}
        {known && error.requestId && (
          <p className="error-trace">
            {t('common.requestId', { id: error.requestId })}
          </p>
        )}
        {onRetry && (
          <Button variant="outline" size="sm" onClick={onRetry}>
            {t('common.retry')}
          </Button>
        )}
      </div>
    </div>
  )
}
export function EmptyState({
  title,
  description,
  children,
}: {
  title?: string
  description?: string
  children?: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <div className="empty-state">
      <span className="empty-icon">
        <Inbox size={25} />
      </span>
      <h3>{title ?? t('common.empty')}</h3>
      <p className="muted">{description ?? t('common.emptyHelp')}</p>
      {children}
    </div>
  )
}
export function Loading() {
  const { t } = useTranslation()
  return (
    <div role="status" className="loading">
      <LoaderCircle className="spin" size={20} />
      {t('common.loading')}
    </div>
  )
}
export function Field({
  label,
  error,
  hint,
  children,
  htmlFor,
}: {
  label: string
  error?: string
  hint?: string
  children: ReactNode
  htmlFor?: string
}) {
  const { t } = useTranslation()
  return (
    <div className="field">
      <label htmlFor={htmlFor}>
        {label}
        {children}
      </label>
      {hint && <p className="hint">{hint}</p>}
      {error && (
        <p role="alert" className="field-error">
          {t(error)}
        </p>
      )}
    </div>
  )
}
export function Input(props: ComponentProps<'input'>) {
  return <input className="input" {...props} />
}
export function Textarea(props: ComponentProps<'textarea'>) {
  return <textarea className="input textarea" {...props} />
}
export function Badge({
  children,
  tone = 'neutral',
}: {
  children: ReactNode
  tone?: 'neutral' | 'good' | 'warning'
}) {
  return <span className={`badge badge-${tone}`}>{children}</span>
}
export function Status({ value }: { value: string }) {
  const { t } = useTranslation()
  return (
    <Badge tone={value === 'active' ? 'good' : 'neutral'}>
      {t('common.' + value, { defaultValue: value })}
    </Badge>
  )
}
export function FormActions({
  pending,
  cancel,
}: {
  pending: boolean
  cancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <div className="dialog-actions">
      <Button
        type="button"
        variant="outline"
        disabled={pending}
        onClick={cancel}
      >
        {t('common.cancel')}
      </Button>
      <Button type="submit" disabled={pending}>
        {pending ? <LoaderCircle size={16} className="spin" /> : null}
        {t('common.save')}
      </Button>
    </div>
  )
}
export function useAction() {
  const [pending, setPending] = useState(false),
    [error, setError] = useState<unknown>(null)
  async function run(action: () => Promise<void>) {
    setError(null)
    setPending(true)
    try {
      await action()
    } catch (caught) {
      setError(caught)
    } finally {
      setPending(false)
    }
  }
  return { pending, error, run, clear: () => setError(null) }
}
export function ConfirmDialog({
  action,
  name,
  onConfirm,
  onClose,
  description,
}: {
  action: string
  name: string
  onConfirm: () => Promise<void>
  onClose: () => void
  description?: string
}) {
  const { t } = useTranslation(),
    state = useAction()
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('common.dangerTitle')}
      description={t('common.dangerHelp', { action, name })}
      closable={!state.pending}
    >
      {description && <p className="muted">{description}</p>}
      <ErrorNotice error={state.error} />
      <div className="dialog-actions">
        <Button variant="outline" onClick={onClose} disabled={state.pending}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="destructive"
          disabled={state.pending}
          onClick={() =>
            void state.run(async () => {
              await onConfirm()
              onClose()
            })
          }
        >
          {t('common.confirm')}
        </Button>
      </div>
    </Dialog>
  )
}
export function SecretDialog({
  value,
  onClose,
}: {
  value: string
  onClose: () => void
}) {
  const { t } = useTranslation(),
    [copied, setCopied] = useState(false),
    [copyError, setCopyError] = useState(false)
  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
    } catch {
      setCopyError(true)
    }
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('common.secretTitle')}
      description={t('common.secretHelp')}
    >
      <pre className="secret" tabIndex={0}>
        {value}
      </pre>
      {copyError && (
        <p role="alert" className="field-error">
          {t('common.copyFailed')}
        </p>
      )}
      <div className="dialog-actions">
        <Button variant="outline" onClick={() => void copy()}>
          {copied ? <Check size={16} /> : <Copy size={16} />}{' '}
          {t(copied ? 'common.copied' : 'common.copy')}
        </Button>
        <Button onClick={onClose}>{t('common.secretDone')}</Button>
      </div>
    </Dialog>
  )
}
export function PermissionMatrix({
  catalog,
  value,
  onChange,
  disabled = false,
}: {
  catalog: string[]
  value: string[]
  onChange: (value: string[]) => void
  disabled?: boolean
}) {
  const { t } = useTranslation(),
    id = useId()
  const groups = catalog.reduce<Record<string, string[]>>((result, item) => {
    const group = item.split(':')[0]
    ;(result[group] ??= []).push(item)
    return result
  }, {})
  return (
    <div className="permission-matrix">
      {Object.entries(groups).map(([group, items]) => (
        <fieldset key={group}>
          <legend>{t('permission.' + group, { defaultValue: group })}</legend>
          {items?.map((permission) => (
            <label
              className="checkbox-label"
              key={permission}
              htmlFor={id + permission}
            >
              <input
                id={id + permission}
                type="checkbox"
                checked={value.includes(permission)}
                disabled={disabled}
                onChange={(event) =>
                  onChange(
                    event.target.checked
                      ? [...value, permission]
                      : value.filter((item) => item !== permission),
                  )
                }
              />
              <PermissionLabel permission={permission} />
            </label>
          ))}
        </fieldset>
      ))}
    </div>
  )
}

export function PermissionLabel({ permission }: { permission: string }) {
  const { t } = useTranslation()
  return (
    <span className="permission-label">
      <span>
        {t('permissionLabel.' + permission.replace(':', '.'), {
          defaultValue: t('permission.other'),
        })}
      </span>{' '}
      <code>{permission}</code>
    </span>
  )
}
export function PermissionList({ permissions }: { permissions: string[] }) {
  const { t } = useTranslation()
  if (!permissions.length) return <p className="muted">{t('common.none')}</p>
  return (
    <ul className="permission-list">
      {permissions.map((permission) => (
        <li key={permission}>
          <PermissionLabel permission={permission} />
        </li>
      ))}
    </ul>
  )
}
