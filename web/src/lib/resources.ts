import type { Page } from './types'
import { api } from './api'
export type JsonObject = Record<string, unknown>
export type Localized = string | Record<string, string>
export interface JsonSchema {
  type?: string | string[]
  title?: Localized
  description?: Localized
  format?: string
  properties?: Record<string, JsonSchema>
  required?: string[]
  anyOf?: JsonSchema[]
  items?: JsonSchema
  enum?: (string | number | boolean)[]
  default?: unknown
  minimum?: number
  maximum?: number
  minLength?: number
  maxLength?: number
  pattern?: string
  minItems?: number
  maxItems?: number
  'x-sf-target'?: string
  'x-sf-title'?: Record<string, string>
  'x-sf-description'?: Record<string, string>
  'x-sf-order'?: string[]
  'x-sf-secret'?: boolean
  'x-sf-input'?: string
}
export interface PackageSummary {
  id: number
  name: string
  version: string
  displayName: Record<string, string>
  vendor: string
  product: string
  deviceTypes: string[]
  license: string
  redistributable: boolean
  source: JsonObject
  digest: string
  status: 'active' | 'disabled'
  importedAt: string
}
export interface Operation {
  id: string
  title: Record<string, string>
  kind: 'readonly' | 'mutation'
  risk: string
  input: JsonSchema
  output: JsonSchema
  sourceRef: string
}
export interface Binding {
  capability: string
  steps: JsonObject[]
  output: unknown
  verify?: unknown
  rollback?: unknown
}
export interface TestReport {
  generated?: number
  manual?: number
  success: boolean
  cases: { name: string; status: string; message?: string; tags?: string[] }[]
}
export interface PackageDetail extends PackageSummary {
  support?: PackageSupport
  unclassifiedCount: number
  datasets?: import('../data-search/types').Dataset[]
  manifest: JsonObject
  operations: Operation[]
  bindings: Binding[]
  credentials: JsonSchema
  authType: string
  tests: TestReport
  readme: string
  conversionReport: string
}
export interface PackageSupport {
  deviceVersions?: string[]
  capabilities: { id: string; title: Record<string,string>; kind: string; risk: string; reversible: boolean; verified: boolean; irreversible?: Record<string,string>; deviceVersions?: string[]; verification?: string }[]
  datasets: {id:string;kind:string;deviceVersions?:string[]}[]
  verification: string
  verificationNote?: Record<string,string>
  limitations?: Record<string,string>
  deviceStatus: boolean
  unboundOperations: string[]
}
export interface Device {
  support?: PackageSupport
  id: number
  name: string
  packageName: string
  packageVersion: string
  labels: Record<string, string>
  config: JsonObject
  secrets: JsonObject
  enabled: boolean
  healthStatus: string
  healthMessage: string
  productVersion: string
  lastCheckedAt: string | null
  createdAt: string
  updatedAt: string
}
export interface ResourceError {
  code: string
  message: string
  details: JsonObject
}
export interface ProbeResult {
  success: boolean
  latencyMs: number
  productVersion: string
  error?: ResourceError
  redacted: boolean
  insecureTLS: boolean
}
export interface Capability {
  id: string
  kind: string
  effect?: string
  risk: string
  title: Record<string, string>
  input: JsonSchema
  output: JsonSchema
  sourcePackages?: { id: number; name: string; version: string }[]
  packageCount: number
  deviceCount: number
  packages: string[]
  devices: string[]
}
export interface DeviceResult {
  deviceId: number
  deviceName: string
  status: 'ok' | 'error' | 'timeout' | 'unsupported'
  latencyMs: number
  data?: JsonObject
  error?: ResourceError
  truncated: boolean
  redacted: boolean
  insecureTLS: boolean
}
export interface QueryResponse {
  capability: string
  summary: {
    matched: number
    ok: number
    failed: number
    timeout: number
    unsupported: number
  }
  partial: boolean
  truncated: boolean
  results: DeviceResult[]
  latencyMs: number
}
export interface ResourceDiff {
  added: string[]
  removed: string[]
  changed: string[]
}
export interface PackageSwitch {
  dryRun: boolean
  operations: ResourceDiff
  capabilities: ResourceDiff
  device?: Device
}
export function localized(
  value: Localized | undefined,
  language: string,
  fallback = '',
) {
  return typeof value === 'string'
    ? value
    : (value?.[language === 'en' ? 'en' : 'zh'] ??
        value?.en ??
        value?.zh ??
        fallback)
}
export async function allDevices(): Promise<Device[]> {
  const items: Device[] = []
  for (let page = 1; ; page++) {
    const batch = await api<Page<Device>>(`/devices?page=${page}&pageSize=200`)
    items.push(...batch.items)
    if (items.length >= batch.total || batch.items.length === 0) return items
  }
}
export async function allPackages(): Promise<PackageSummary[]> {
  const items: PackageSummary[] = []
  for (let page = 1; ; page++) {
    const batch = await api<Page<PackageSummary>>(
      `/packages?page=${page}&pageSize=200`,
    )
    items.push(...batch.items)
    if (items.length >= batch.total || batch.items.length === 0) return items
  }
}
export function credentialParts(
  schema: JsonSchema,
  value: JsonObject,
): { config: JsonObject; secrets: JsonObject } {
  const config: JsonObject = {},
    secrets: JsonObject = {}
  Object.entries(value).forEach(([key, item]) => {
    const spec = schema.properties?.[key]
    if (spec?.['x-sf-secret']) secrets[key] = item
    else if (spec?.type === 'object' && item && typeof item === 'object') {
      const nested = credentialParts(spec, item as JsonObject)
      config[key] = nested.config
      if (Object.keys(nested.secrets).length) secrets[key] = nested.secrets
    } else config[key] = item
  })
  return { config, secrets }
}
export function schemaDefaults(schema: JsonSchema): JsonObject {
  const values: JsonObject = {}
  Object.entries(schema.properties ?? {}).forEach(([key, s]) => {
    if (s['x-sf-secret']) return
    if (s.default !== undefined) values[key] = s.default
    else if (s.type === 'object') values[key] = schemaDefaults(s)
  })
  return values
}

export function schemaKeys(schema: JsonSchema): string[] {
  const properties = schema.properties ?? {}
  return Array.from(
    new Set([...(schema['x-sf-order'] ?? []), ...Object.keys(properties)]),
  ).filter((key) => Object.hasOwn(properties, key))
}
export function schemaTitle(
  schema: JsonSchema | undefined,
  language: string,
  fallback: string,
): string {
  return localized(schema?.['x-sf-title'] ?? schema?.title, language, fallback)
}
