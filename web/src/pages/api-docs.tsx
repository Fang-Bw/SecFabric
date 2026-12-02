import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import {
  BookOpen,
  Check,
  ChevronDown,
  Copy,
  ExternalLink,
  ShieldCheck,
  KeyRound,
} from 'lucide-react'
import { Button } from '../components/ui/button'
import {
  Badge,
  EmptyState,
  ErrorNotice,
  Input,
  Loading,
  PageHeader,
} from '../components/shared'

type JSONValue =
  | null
  | boolean
  | number
  | string
  | JSONValue[]
  | { [key: string]: JSONValue }
type Schema = { [key: string]: JSONValue }
type Media = {
  schema?: Schema
  example?: JSONValue
  examples?: Record<string, { value?: JSONValue }>
}
type Parameter = {
  name: string
  in: string
  required?: boolean
  schema?: Schema
  example?: JSONValue
}
type Operation = {
  operationId?: string
  summary?: string
  security?: unknown[]
  parameters?: Parameter[]
  requestBody?: { content?: Record<string, Media> }
  responses?: Record<
    string,
    { description?: string; content?: Record<string, Media> }
  >
}
type OpenAPI = {
  openapi: string
  info: { title: string; version: string }
  security?: unknown[]
  paths: Record<string, Record<string, Operation>>
  components?: { schemas?: Record<string, Schema> }
}
type Endpoint = {
  path: string
  method: string
  operation: Operation
  key: string
}
const methods = ['get', 'post', 'put', 'patch', 'delete', 'head', 'options']

async function loadDocument(): Promise<OpenAPI> {
  const response = await fetch('/oapi/v1/openapi.json', { credentials: 'omit' })
  if (!response.ok) throw new Error('OpenAPI unavailable')
  const document = (await response.json()) as OpenAPI
  if (
    !document.openapi?.startsWith('3.') ||
    !document.info ||
    !document.paths ||
    typeof document.paths !== 'object'
  )
    throw new Error('Invalid OpenAPI document')
  return document
}
function endpoints(document: OpenAPI): Endpoint[] {
  return Object.entries(document.paths).flatMap(([path, item]) =>
    methods
      .filter((method) => item[method])
      .map((method) => ({
        path,
        method: method.toUpperCase(),
        operation: item[method],
        key: method.toUpperCase() + ' ' + path,
      })),
  )
}
function authorized(document: OpenAPI, operation: Operation) {
  return (operation.security ?? document.security ?? []).length > 0
}
function resolveSchema(
  value: JSONValue,
  document: OpenAPI,
  visited: string[] = [],
): JSONValue {
  if (!value || typeof value !== 'object') return value
  if (Array.isArray(value))
    return value.map((item) => resolveSchema(item, document, visited))
  const reference = value.$ref
  if (
    typeof reference === 'string' &&
    reference.startsWith('#/components/schemas/') &&
    !visited.includes(reference)
  ) {
    const found =
      document.components?.schemas?.[
        reference.slice('#/components/schemas/'.length)
      ]
    if (found) return resolveSchema(found, document, [...visited, reference])
  }
  return Object.fromEntries(
    Object.entries(value).map(([key, item]) => [
      key,
      resolveSchema(item, document, visited),
    ]),
  )
}
function hasInputNormalization(schema: Schema) {
  return (
    Array.isArray(schema.oneOf) &&
    schema.oneOf.some(
      (branch) =>
        branch !== null &&
        typeof branch === 'object' &&
        !Array.isArray(branch) &&
        Object.hasOwn(branch, 'x-sf-input-normalization'),
    )
  )
}
function schemaExample(schema?: Schema): JSONValue {
  if (!schema) return {}
  if (schema.example !== undefined) return schema.example
  if (schema.default !== undefined) return schema.default
  if (schema.const !== undefined) return schema.const
  if (Array.isArray(schema.enum) && schema.enum.length) return schema.enum[0]
  if (schema.type === 'integer' || schema.type === 'number')
    return schema.minimum ?? 1
  if (schema.type === 'boolean') return false
  if (schema.type === 'array') return []
  if (schema.type === 'string') return 'example'
  return {}
}
function mediaExample(media: Media, document: OpenAPI): JSONValue {
  return (
    media.example ??
    Object.values(media.examples ?? {})[0]?.value ??
    schemaExample(resolveSchema(media.schema ?? {}, document) as Schema)
  )
}
function quoteShell(value: string) {
  return "'" + value.replaceAll("'", "'\\''") + "'"
}
function curlExample(document: OpenAPI, endpoint: Endpoint): string {
  const parameters = endpoint.operation.parameters ?? []
  const path = endpoint.path.replace(/\{([^}]+)\}/g, (_match, name: string) => {
    const parameter = parameters.find(
      (item) => item.in === 'path' && item.name === name,
    )
    return encodeURIComponent(
      String(
        parameter?.example ??
          parameter?.schema?.example ??
          parameter?.schema?.default ??
          (name === 'id' ? 1 : name === 'op' ? 'system.info' : 'example'),
      ),
    )
  })
  const query = new URLSearchParams()
  for (const parameter of parameters.filter((item) => item.in === 'query')) {
    const value =
      parameter.example ??
      parameter.schema?.example ??
      parameter.schema?.default ??
      (parameter.required ? schemaExample(parameter.schema) : undefined)
    if (value !== undefined) query.set(parameter.name, String(value))
  }
  const url =
    window.location.origin + path + (query.size ? '?' + query.toString() : '')
  const lines = ['curl --request ' + endpoint.method + ' ' + quoteShell(url)]
  if (authorized(document, endpoint.operation))
    lines.push('  --header "Authorization: Bearer ${SF_API_TOKEN}"')
  for (const parameter of parameters.filter(
    (item) => item.in === 'header' && item.required,
  ))
    lines.push(
      '  --header ' +
        quoteShell(
          parameter.name +
            ': ' +
            String(parameter.example ?? schemaExample(parameter.schema)),
        ),
    )
  const body = endpoint.operation.requestBody?.content?.['application/json']
  if (body)
    lines.push(
      "  --header 'Content-Type: application/json'",
      '  --data ' +
        quoteShell(JSON.stringify(mediaExample(body, document), null, 2)),
    )
  return lines.join(' \\\n')
}

export function APIDocsPage() {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [selected, setSelected] = useState('')
  const query = useQuery({
    queryKey: ['oapi-document'],
    queryFn: loadDocument,
    staleTime: 60_000,
  })
  const list = query.data ? endpoints(query.data) : []
  const matches = list.filter((endpoint) =>
    (
      endpoint.key +
      ' ' +
      t('oapi.' + endpoint.operation.operationId, {
        defaultValue: endpoint.operation.summary ?? '',
      })
    )
      .toLowerCase()
      .includes(search.trim().toLowerCase()),
  )
  return (
    <div className="api-docs">
      <PageHeader
        title={t('nav.api')}
        description={t('oapi.subtitle')}
        actions={
          <a
            className="button button-outline"
            href="/oapi/v1/openapi.json"
            target="_blank"
            rel="noreferrer"
          >
            <ExternalLink size={15} />
            {t('oapi.document')}
          </a>
        }
      />
      {query.isPending && <Loading />}
      {query.error && (
        <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
      )}
      {query.data && (
        <>
          <div className="api-introduction">
            {[
              { id: 'auth', icon: KeyRound },
              { id: 'contract', icon: BookOpen },
              { id: 'governance', icon: ShieldCheck },
            ].map(({ id, icon: Icon }) => (
              <section className="card" key={id}>
                <Icon size={19} />
                <h2>{t('oapi.' + id + 'Title')}</h2>
                <p>{t('oapi.' + id + 'Help')}</p>
              </section>
            ))}
          </div>
          <div className="api-toolbar">
            <div>
              <Badge>OpenAPI {query.data.openapi}</Badge>
              <span className="muted">
                {t('oapi.count', { count: matches.length })}
              </span>
            </div>
            <Input
              aria-label={t('oapi.search')}
              placeholder={t('oapi.searchHint')}
              value={search}
              onChange={(event) => setSearch(event.target.value)}
            />
          </div>
          {!matches.length && (
            <div className="card">
              <EmptyState
                title={t(search ? 'oapi.noMatches' : 'oapi.empty')}
                description={t(
                  search ? 'oapi.noMatchesHelp' : 'oapi.emptyHelp',
                )}
              >
                <Button
                  variant="outline"
                  onClick={() =>
                    search ? setSearch('') : void query.refetch()
                  }
                >
                  {t(search ? 'oapi.clearSearch' : 'common.retry')}
                </Button>
              </EmptyState>
            </div>
          )}
          <div className="api-endpoints">
            {matches.map((endpoint) => (
              <EndpointCard
                key={endpoint.key}
                document={query.data}
                endpoint={endpoint}
                expanded={selected === endpoint.key}
                onToggle={() =>
                  setSelected(selected === endpoint.key ? '' : endpoint.key)
                }
              />
            ))}
          </div>
        </>
      )}
    </div>
  )
}
function EndpointCard({
  document,
  endpoint,
  expanded,
  onToggle,
}: {
  document: OpenAPI
  endpoint: Endpoint
  expanded: boolean
  onToggle: () => void
}) {
  const { t } = useTranslation()
  const id = useId()
  return (
    <article className={'card api-endpoint' + (expanded ? ' is-expanded' : '')}>
      <button
        type="button"
        className="api-endpoint-heading"
        aria-label={endpoint.key}
        aria-expanded={expanded}
        aria-controls={id}
        onClick={onToggle}
      >
        <span
          className={'api-method api-method-' + endpoint.method.toLowerCase()}
        >
          {endpoint.method}
        </span>
        <span className="api-endpoint-name">
          <code>{endpoint.path}</code>
          <span>
            {t('oapi.' + endpoint.operation.operationId, {
              defaultValue:
                endpoint.operation.summary ??
                endpoint.operation.operationId ??
                '',
            })}
          </span>
        </span>
        <Badge>
          {t(
            authorized(document, endpoint.operation)
              ? 'oapi.token'
              : 'oapi.public',
          )}
        </Badge>
        <ChevronDown size={17} className="api-chevron" />
      </button>
      {expanded && (
        <section
          className="api-endpoint-body"
          id={id}
          role="region"
          aria-label={endpoint.key}
        >
          <EndpointDetail document={document} endpoint={endpoint} />
        </section>
      )}
    </article>
  )
}
function SchemaSection({
  title,
  schema,
  document,
}: {
  title: string
  schema: Schema
  document: OpenAPI
}) {
  const [open, setOpen] = useState(false)
  const id = useId()
  return (
    <div className="api-schema">
      <button
        type="button"
        className="api-schema-toggle"
        aria-expanded={open}
        aria-controls={id}
        onClick={() => setOpen(!open)}
      >
        <ChevronDown size={15} className={open ? 'is-open' : ''} />
        {title}
      </button>
      {open && (
        <pre id={id} role="region" aria-label={title} tabIndex={0}>
          {JSON.stringify(resolveSchema(schema, document), null, 2)}
        </pre>
      )}
    </div>
  )
}
function EndpointDetail({
  document,
  endpoint,
}: {
  document: OpenAPI
  endpoint: Endpoint
}) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState(false)
  const [copyError, setCopyError] = useState(false)
  const body = endpoint.operation.requestBody?.content?.['application/json']
  const parameters = endpoint.operation.parameters ?? []
  const curl = curlExample(document, endpoint)
  async function copy() {
    setCopyError(false)
    try {
      await navigator.clipboard.writeText(curl)
      setCopied(true)
    } catch {
      setCopyError(true)
    }
  }
  return (
    <>
      <div className="api-detail-grid">
        <div className="api-contract">
          {!!parameters.length && (
            <section>
              <h3>{t('oapi.parameters')}</h3>
              <div className="api-parameters">
                {parameters.map((parameter) => (
                  <div key={parameter.in + ':' + parameter.name}>
                    <code>{parameter.name}</code>
                    <span>
                      {t('oapi.' + parameter.in, {
                        defaultValue: parameter.in,
                      })}{' '}
                      · {String(parameter.schema?.type ?? 'string')}
                    </span>
                    <Badge tone={parameter.required ? 'warning' : 'neutral'}>
                      {t(
                        parameter.required ? 'oapi.required' : 'oapi.optional',
                      )}
                    </Badge>
                  </div>
                ))}
              </div>
            </section>
          )}
          {body?.schema && (
            <section>
              <h3>{t('oapi.request')}</h3>
              {hasInputNormalization(body.schema) && (
                <p className="hint">{t('oapi.inputNormalization')}</p>
              )}
              <SchemaSection
                title={t('oapi.requestSchema')}
                schema={body.schema}
                document={document}
              />
            </section>
          )}
          <section>
            <h3>{t('oapi.response')}</h3>
            <div className="api-responses">
              {Object.entries(endpoint.operation.responses ?? {}).map(
                ([status, response]) => (
                  <div key={status}>
                    {response.content?.['application/json']?.schema ? (
                      <SchemaSection
                        title={t('oapi.responseSchema', { status })}
                        schema={response.content['application/json'].schema!}
                        document={document}
                      />
                    ) : (
                      <Badge>{status}</Badge>
                    )}
                  </div>
                ),
              )}
            </div>
          </section>
        </div>
        <section className="api-curl">
          <div className="api-curl-heading">
            <h3>{t('oapi.curl')}</h3>
            <Button size="sm" variant="outline" onClick={() => void copy()}>
              {copied ? <Check size={14} /> : <Copy size={14} />}
              {t(copied ? 'common.copied' : 'oapi.copy')}
            </Button>
          </div>
          <pre tabIndex={0}>{curl}</pre>
          <p className="hint">
            {t(
              authorized(document, endpoint.operation)
                ? 'oapi.curlHelp'
                : 'oapi.publicHelp',
            )}
          </p>
          {copyError && (
            <p role="alert" className="field-error">
              {t('oapi.copyFailed')}
            </p>
          )}
        </section>
      </div>
    </>
  )
}
