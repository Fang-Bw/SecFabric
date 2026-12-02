import './identity.css'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { selectorSchema } from '../lib/schemas'
import type { Selector } from '../lib/types'
import { Button } from './ui/button'
import { Field, Input, Textarea } from './shared'
export function ScopeEditor({
  value,
  onChange,
  error,
}: {
  value: string
  onChange: (value: string) => void
  error?: string
}) {
  const { t } = useTranslation()
  const [key, setKey] = useState(''),
    [values, setValues] = useState('')
  let labels: Record<string, string[]> = {}
  try {
    if (value.trim() && selectorSchema.safeParse(value).success)
      labels = (JSON.parse(value) as Selector).labels ?? {}
  } catch {
    /* Advanced invalid input stays editable. */
  }
  const write = (next: Record<string, string[]>) => onChange(JSON.stringify({ labels: next }))
  return (
    <fieldset className="section identity-scope-editor">
      <legend>{t('common.scope')}</legend>
      <label className="identity-checkbox-row">
        <input
          type="checkbox"
          checked={!value.trim() || value.trim() === 'null'}
          onChange={(event) => onChange(event.target.checked ? '' : '{"labels":{}}')}
        />
        {t('identity.allDevices')}
      </label>
      {value.trim() && value.trim() !== 'null' && (
        <>
          {Object.entries(labels).map(([name, entries]) => (
            <div className="row-actions" key={name}>
              <span>
                {name}: {entries.join(', ')}
              </span>
              <Button
                type="button"
                variant="ghost"
                aria-label={`${t('common.delete')} ${name}`}
                onClick={() =>
                  write(Object.fromEntries(Object.entries(labels).filter(([k]) => k !== name)))
                }
              >
                {t('common.delete')}
              </Button>
            </div>
          ))}
          <div className="form-grid">
            <Field label={t('identity.labelKey')}>
              <Input value={key} onChange={(event) => setKey(event.target.value)} />
            </Field>
            <Field label={t('identity.labelValues')}>
              <Input value={values} onChange={(event) => setValues(event.target.value)} />
            </Field>
          </div>
          <Button
            type="button"
            variant="outline"
            disabled={!key.trim() || !values.split(',').some((v) => v.trim())}
            onClick={() => {
              write({
                ...labels,
                [key.trim()]: [
                  ...new Set(
                    values
                      .split(',')
                      .map((v) => v.trim())
                      .filter(Boolean),
                  ),
                ],
              })
              setKey('')
              setValues('')
            }}
          >
            {t('identity.addLabel')}
          </Button>
        </>
      )}
      <details>
        <summary>{t('identity.advanced')}</summary>
        <Field label={t('identity.scopeJson')} error={error}>
          <Textarea rows={4} value={value} onChange={(event) => onChange(event.target.value)} />
        </Field>
      </details>
      {error && <p role="alert">{t(error)}</p>}
    </fieldset>
  )
}
