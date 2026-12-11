import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from './ui/button'
import { Input, Textarea } from './shared'
import {
  localized,
  schemaKeys,
  schemaTitle,
  type JsonObject,
  type JsonSchema,
} from '../lib/resources'

function fieldSchema(schema: JsonSchema, stored: unknown): z.ZodType {
  if (schema['x-sf-secret'] && stored === 'set') return z.unknown()
  const base = baseFieldSchema(schema, stored)
  if (!schema.anyOf) return base
  // Alternatives supplement the surrounding constraints. Retain the object
  // shape so a branch containing only required can validate its fields.
  const alternatives = schema.anyOf.map((branch) =>
    fieldSchema(
      {
        type: schema.type,
        properties: schema.properties,
        items: schema.items,
        ...branch,
      },
      stored,
    ),
  )
  return base.refine((value) =>
    alternatives.some((alternative) => alternative.safeParse(value).success),
  )
}
function baseFieldSchema(schema: JsonSchema, stored: unknown): z.ZodType {
  if (schema.enum?.length)
    return z
      .unknown()
      .refine((value) => schema.enum?.some((item) => item === value) ?? false)
  if (schema.type === 'object')
    return objectSchema(schema, stored as JsonObject | undefined)
  if (schema.type === 'boolean') return z.boolean()
  if (schema.type === 'number' || schema.type === 'integer') {
    let number = z.number()
    if (schema.type === 'integer') number = number.int()
    if (schema.minimum !== undefined) number = number.min(schema.minimum)
    if (schema.maximum !== undefined) number = number.max(schema.maximum)
    return number
  }
  if (schema.type === 'array') {
    let array = z.array(
      fieldSchema(schema.items ?? { type: 'string' }, undefined),
    )
    if (schema.minItems !== undefined) array = array.min(schema.minItems)
    if (schema.maxItems !== undefined) array = array.max(schema.maxItems)
    return array
  }
  let string = z.string()
  if (schema.minLength !== undefined) string = string.min(schema.minLength)
  if (schema.maxLength !== undefined) string = string.max(schema.maxLength)
  if (schema.pattern) string = string.regex(new RegExp(schema.pattern))
  if (schema['x-sf-secret']) return string.min(1)
  switch (schema.format) {
    case 'uri':
      return string.refine((value) => {
        try {
          return Boolean(new URL(value).protocol)
        } catch {
          return false
        }
      })
    case 'ipv4':
      return z.ipv4()
    case 'ipv6':
      return z.ipv6()
    case 'duration':
    case 'sf-duration':
      return string
        .regex(/^(?:[0-9]+(?:\.[0-9]+)?(?:ns|us|µs|ms|s|m|h))+$/)
        .refine((value) => /[1-9]/.test(value))
    default:
      return string
  }
}
function objectSchema(schema: JsonSchema, stored?: JsonObject): z.ZodType {
  const shape: Record<string, z.ZodType> = {}
  Object.entries(schema.properties ?? {}).forEach(([key, spec]) => {
    const field = fieldSchema(spec, stored?.[key])
    shape[key] =
      schema.required?.includes(key) && stored?.[key] !== 'set'
        ? field
        : field.optional()
  })
  return z.object(shape).passthrough()
}
export function validateSchema(
  schema: JsonSchema,
  value: JsonObject,
  stored?: JsonObject,
): Record<string, string> {
  const result = fieldSchema(
    { ...schema, type: schema.type ?? 'object' }, stored,
  ).safeParse(value)
  const errors: Record<string, string> = {}
  if (!result.success)
    result.error.issues.forEach((issue) => {
      errors[issue.path.join('.')] = 'schema.invalid'
    })
  return errors
}
export function SchemaFields({
  schema,
  value,
  onChange,
  storedSecrets = {},
  errors = {},
  path = '',
}: {
  schema: JsonSchema
  value: JsonObject
  onChange: (value: JsonObject) => void
  storedSecrets?: JsonObject
  errors?: Record<string, string>
  path?: string
}) {
  const { t, i18n } = useTranslation(),
    prefix = useId()
  const hint = localized(
    schema['x-sf-description'] ?? schema.description, i18n.language,
  )
  const change = (key: string, item: unknown) => {
    const next = { ...value }
    if (item === undefined) delete next[key]
    else next[key] = item
    onChange(next)
  }
  return (
    <div className="schema-fields">
      {hint && <p className="hint">{hint}</p>}
      {errors[path] && (
        <p role="alert" className="field-error">
          {t(errors[path])}
        </p>
      )}
      {schemaKeys(schema).map((key) => {
        const spec = schema.properties![key]
        const label = schemaTitle(spec, i18n.language, key),
          hint = localized(
            spec['x-sf-description'] ?? spec.description, i18n.language,
          ),
          fieldPath = path ? `${path}.${key}` : key,
          id = prefix + '-' + key
        if (spec.type === 'object')
          return (
            <fieldset className="schema-object" key={key}>
              <legend title={fieldPath}>{label}</legend>
              <SchemaFields
                schema={spec}
                value={(value[key] as JsonObject) ?? {}}
                onChange={(next) => change(key, next)}
                storedSecrets={(storedSecrets[key] as JsonObject) ?? {}}
                errors={errors}
                path={fieldPath}
              />
            </fieldset>
          )
        if (spec['x-sf-secret'])
          return (
            <SecretField
              key={key}
              label={label}
              fieldName={fieldPath}
              id={id}
              value={value[key]}
              stored={storedSecrets[key] === 'set'}
              onChange={(next) => change(key, next)}
              error={errors[fieldPath]}
              hint={hint}
            />
          )
        const common = {
          id,
          'aria-label': label,
          'aria-invalid': Boolean(errors[fieldPath]),
          'aria-describedby': hint ? id + '-hint' : undefined,
        }
        let control
        if (spec.enum)
          control = (
            <select
              {...common}
              value={String(value[key] ?? '')}
              onChange={(event) =>
                change(
                  key,
                  spec.enum?.find(
                    (item) => String(item) === event.target.value,
                  ),
                )
              }
            >
              <option value="">—</option>
              {spec.enum.map((item) => (
                <option key={String(item)} value={String(item)}>
                  {String(item)}
                </option>
              ))}
            </select>
          )
        else if (spec.type === 'boolean')
          control = (
            <input
              {...common}
              type="checkbox"
              checked={value[key] === true}
              onChange={(event) => change(key, event.target.checked)}
            />
          )
        else if (spec.type === 'array')
          control = (
            <Textarea
              {...common}
              value={
                Array.isArray(value[key])
                  ? (value[key] as string[]).join('\n')
                  : ''
              }
              onChange={(event) =>
                change(
                  key,
                  event.target.value === ''
                    ? []
                    : event.target.value.split('\n'),
                )
              }
            />
          )
        else
          control = (
            <Input
              {...common}
              type={
                spec.type === 'number' || spec.type === 'integer'
                  ? 'number'
                  : spec.format === 'password'
                    ? 'password'
                    : 'text'
              }
              step={spec.type === 'integer' ? '1' : 'any'}
              value={
                typeof value[key] === 'string' || typeof value[key] === 'number'
                  ? (value[key] as string | number)
                  : ''
              }
              onChange={(event) =>
                change(
                  key,
                  event.target.value === ''
                    ? undefined
                    : spec.type === 'number' || spec.type === 'integer'
                      ? Number(event.target.value)
                      : event.target.value,
                )
              }
            />
          )
        return (
          <div className="field" key={key}>
            <label htmlFor={id} title={fieldPath}>
              {label}
              {schema.required?.includes(key) && (
                <span className="required-mark" aria-hidden="true">
                  {' '}
                  *
                </span>
              )}
            </label>
            {control}
            {hint && (
              <p className="hint" id={id + '-hint'}>
                {hint}
              </p>
            )}
            {spec.type === 'array' && (
              <p className="hint">{t('schema.arrayHelp')}</p>
            )}
            {errors[fieldPath] && (
              <p role="alert" className="field-error">
                {t(errors[fieldPath])}
              </p>
            )}
          </div>
        )
      })}
    </div>
  )
}
function SecretField({
  label,
  fieldName,
  id,
  value,
  stored,
  onChange,
  error,
  hint,
}: {
  label: string
  fieldName: string
  id: string
  value: unknown
  stored: boolean
  onChange: (value: unknown) => void
  error?: string
  hint?: string
}) {
  const { t } = useTranslation(),
    keeping = stored && value === undefined,
    cleared = value === null
  return (
    <div className="field secret-field">
      <div className="secret-heading">
        <label htmlFor={keeping || cleared ? undefined : id} title={fieldName}>
          {label}
        </label>
        {keeping && <span className="badge badge-good">{t('schema.set')}</span>}
        {cleared && (
          <span className="badge badge-warning">{t('schema.cleared')}</span>
        )}
      </div>
      {!keeping && !cleared && (
        <Input
          id={id}
          aria-label={label}
          type="password"
          autoComplete="new-password"
          value={typeof value === 'string' ? value : ''}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={Boolean(error)}
        />
      )}
      <div className="actions">
        {(keeping || cleared) && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={t('schema.reset') + ' ' + label}
            onClick={() => onChange('')}
          >
            {t('schema.reset')}
          </Button>
        )}
        {stored && !keeping && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            aria-label={t('schema.keep') + ' ' + label}
            onClick={() => onChange(undefined)}
          >
            {t('schema.keep')}
          </Button>
        )}
        {stored && !cleared && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            aria-label={t('schema.clear') + ' ' + label}
            onClick={() => onChange(null)}
          >
            {t('schema.clear')}
          </Button>
        )}
      </div>
      <p className="hint">{hint || t('schema.secretHelp')}</p>
      {error && (
        <p role="alert" className="field-error">
          {t(error)}
        </p>
      )}
    </div>
  )
}
