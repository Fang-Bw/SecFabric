import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Plus, X, Copy, Check, ChevronRight } from 'lucide-react'
import { Button } from './ui/button'
import { Input } from './shared'
export function HealthBadge({ status }: { status: string }) {
  const { t } = useTranslation()
  return (
    <span className={`badge health-${status}`}>
      <span className="status-dot" />
      {t('resource.' + status, { defaultValue: status })}
    </span>
  )
}
export function RiskBadge({ risk }: { risk: string }) {
  return <span className={`badge risk-${risk}`}>{risk}</span>
}
export function Labels({ value }: { value: Record<string, string> }) {
  return (
    <div className="label-chips">
      {Object.entries(value).map(([key, item]) => (
        <span className="label-chip" key={key}>
          <span>{key}</span>
          <b>{item}</b>
        </span>
      ))}
    </div>
  )
}
export function LabelSelector({
  value,
  onChange,
  matched,
}: {
  value: Record<string, string>
  onChange: (value: Record<string, string>) => void
  matched?: number
}) {
  const { t } = useTranslation(),
    [key, setKey] = useState(''),
    [text, setText] = useState(''),
    [invalid, setInvalid] = useState(false)
  const add = () => {
    if (
      !/^[a-z0-9]([a-z0-9._-]{0,61}[a-z0-9])?$/.test(key) ||
      Array.from(text).length > 128
    ) {
      setInvalid(true)
      return
    }
    onChange({ ...value, [key]: text })
    setKey('')
    setText('')
    setInvalid(false)
  }
  return (
    <div className="label-selector">
      <div className="label-chips">
        {Object.entries(value).map(([key, item]) => (
          <span className="label-chip" key={key}>
            {key}=<b>{item}</b>
            <button
              type="button"
              aria-label={t('labels.remove', { label: key + '=' + item })}
              onClick={() => {
                const next = { ...value }
                delete next[key]
                onChange(next)
              }}
            >
              <X size={12} />
            </button>
          </span>
        ))}
      </div>
      <div className="label-editor">
        <Input
          aria-label={t('labels.key')}
          placeholder={t('labels.key')}
          value={key}
          onChange={(event) => setKey(event.target.value)}
        />
        <Input
          aria-label={t('labels.value')}
          placeholder={t('labels.value')}
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault()
              add()
            }
          }}
        />
        <Button type="button" variant="outline" onClick={add}>
          <Plus size={14} />
          {t('labels.add')}
        </Button>
      </div>
      {invalid && (
        <p role="alert" className="field-error">
          {t('labels.invalid')}
        </p>
      )}
      {matched !== undefined && (
        <p className="hint" aria-live="polite">
          {t('labels.matches', { count: matched })}
        </p>
      )}
    </div>
  )
}
export function ResourceTabs({
  tabs,
  value,
  onChange,
  label,
}: {
  tabs: { id: string; label: string }[]
  value: string
  onChange: (id: string) => void
  label: string
}) {
  return (
    <div className="resource-tabs" role="tablist" aria-label={label}>
      {tabs.map((tab, index) => (
        <button
          type="button"
          role="tab"
          key={tab.id}
          aria-selected={value === tab.id}
          tabIndex={value === tab.id ? 0 : -1}
          onClick={() => onChange(tab.id)}
          onKeyDown={(event) => {
            if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
              event.preventDefault()
              const next =
                (index + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) %
                tabs.length
              onChange(tabs[next].id)
              ;(
                event.currentTarget.parentElement?.children[
                  next
                ] as HTMLButtonElement
              )?.focus()
            }
          }}
        >
          {tab.label}
        </button>
      ))}
    </div>
  )
}
export function ResultWarnings({
  redacted,
  insecureTLS,
  truncated,
}: {
  redacted?: boolean
  insecureTLS?: boolean
  truncated?: boolean
}) {
  const { t } = useTranslation()
  return (
    <>
      {redacted && (
        <p className="notice notice-warning">{t('resource.redacted')}</p>
      )}
      {insecureTLS && (
        <p className="notice notice-warning">{t('resource.insecure')}</p>
      )}
      {truncated && (
        <p className="notice notice-warning">{t('resource.truncated')}</p>
      )}
    </>
  )
}
export function JsonViewer({
  value,
  label,
}: {
  value: unknown
  label?: string
}) {
  const { t } = useTranslation(),
    [copied, setCopied] = useState(false),
    [failed, setFailed] = useState(false)
  return (
    <div className="json-viewer">
      <div className="json-toolbar">
        <span>{label ?? t('resource.raw')}</span>
        <Button
          size="sm"
          variant="ghost"
          onClick={() =>
            void navigator.clipboard
              .writeText(JSON.stringify(value, null, 2))
              .then(() => setCopied(true))
              .catch(() => setFailed(true))
          }
        >
          {copied ? <Check size={14} /> : <Copy size={14} />}{' '}
          {t(copied ? 'common.copied' : 'resource.copy')}
        </Button>
      </div>
      {failed && (
        <p role="alert" className="field-error">
          {t('common.copyFailed')}
        </p>
      )}
      <div className="json-body">
        <JsonNode value={value} depth={0} />
      </div>
    </div>
  )
}
function JsonNode({
  value,
  name,
  depth,
}: {
  value: unknown
  name?: string
  depth: number
}) {
  const { t } = useTranslation(),
    [open, setOpen] = useState(depth === 0),
    [limit, setLimit] = useState(40)
  if (!value || typeof value !== 'object')
    return (
      <div className="json-leaf">
        {name !== undefined && <span className="json-key">{name}: </span>}
        <span>{JSON.stringify(value) ?? 'null'}</span>
      </div>
    )
  const entries = Object.entries(value),
    array = Array.isArray(value)
  return (
    <div className="json-node">
      <button
        type="button"
        className="json-toggle"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <ChevronRight size={13} className={open ? 'rotated' : ''} />
        {name !== undefined && <span className="json-key">{name}: </span>}
        {array ? '[' : '{'}
        {entries.length}
        {array ? ']' : '}'}
      </button>
      {open && (
        <div className="json-children">
          {entries.slice(0, limit).map(([key, item]) => (
            <JsonNode key={key} name={key} value={item} depth={depth + 1} />
          ))}
          {entries.length > limit && (
            <Button
              size="sm"
              variant="ghost"
              onClick={() => setLimit(limit + 40)}
            >
              {t('resource.more')}
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
export function DetailGrid({ items }: { items: [string, ReactNode][] }) {
  return (
    <dl className="detail-grid">
      {items.map(([label, value]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>{value || '—'}</dd>
        </div>
      ))}
    </dl>
  )
}
