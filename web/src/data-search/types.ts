import type { Device, JsonObject } from "../lib/resources";
export interface FilterNode {
  field?: string;
  op?: string;
  value?: unknown;
  logic?: "and" | "or";
  children?: FilterNode[];
}
export interface FilterChip {
  node: FilterNode;
  enabled: boolean;
}
export interface DataField {
  key: string;
  title: Record<string, string>;
  description?: Record<string, string>;
  type: string;
  tier: string;
  enum?: { value: unknown; title: Record<string, string> }[];
  facet: boolean;
  default_column: boolean;
  data_types?: string[];
  operators: string[];
}
export interface DataCategory {
  key: string;
  title: Record<string, string>;
  description?: Record<string, string>;
}
export interface DataKind {
  key: string;
  time_semantics?: "state" | "event";
  title: Record<string, string>;
  reserved: boolean;
  categories?: DataCategory[];
  data_types: {
    key: string;
    category?: string;
    title: Record<string, string>;
    default_columns?: string[];
  }[];
  fields: DataField[];
  default_columns?: string[];
}
export interface Dataset {
  kindTitle?: Record<string, string>;
  dataTypeTitles?: Record<string, Record<string, string>>;
  id: string;
  kind: string;
  dataTypes: string[];
  pushdown: Record<string, string[]>;
  requiredFilters?: { allOf?: string[]; anyOf?: string[] };
  maxRows: number;
  maxTimeSpan?: string;
  requireTimePushdown?: boolean;
  timePushdown: boolean;
}
export interface SourceCatalog {
  device: Device;
  vendor?: string;
  datasets: Dataset[];
}
export interface SearchSpec {
  mode?: string;
  kind: string;
  categories?: string[];
  dataTypes?: string[];
  selector?: {
    deviceIds?: number[];
    labels?: Record<string, string>;
    excludeLabels?: Record<string, string>;
    deviceTypes?: string[];
  };
  time?: { earliest: string; latest: string; tz?: string };
  filter?: FilterNode | FilterNode[];
  q?: string;
  sort?: { field: string; desc: boolean }[];
  limit?: number;
}
export interface QueryTab {
  id: string;
  name?: string;
  spec: SearchSpec;
  filters: FilterChip[];
  columns: string[];
  groups: string[];
}
export interface Basis {
  fetched: number;
  matched: number;
  truncated: boolean;
}
export interface Source {
  deviceId: number;
  deviceName: string;
  dataset: string;
  status: string;
  pushed: FilterNode[];
  local: FilterNode;
  timePushed: boolean;
  fetched: number;
  matched: number;
  truncated: boolean;
  latencyMs: number;
  errorCode?: string;
  requiredConfig?: string[];
  requiredFilters?: { allOf?: string[]; anyOf?: string[] };
  mappingErrors: number;
  errors: string[];
}
export interface SearchResult {
  id: string;
  status: string;
  partial: boolean;
  matchedDevices?: number;
  sources: Source[];
  rows: JsonObject[];
  basis: Basis;
  latencyMs: number;
  time: { from: string; to: string };
}
export interface Events {
  rows: JsonObject[];
  page: number;
  pageSize: number;
  total: number;
  basis: Basis;
}
export interface Timeline {
  span: string;
  buckets: { time: string; count: number }[];
  basis: Basis;
}
export interface Distribution {
  items: { value: unknown; count: number; percent: number }[];
  basis: Basis;
}
export interface Parsed {
  filter: FilterNode;
  q: string;
  representable: boolean;
  diagnostics: { position: number; message: string }[];
}
export interface SavedQuery {
  id: number;
  ownerId: number;
  name: string;
  shared: boolean;
  spec: SearchSpec;
  createdAt: string;
}
export interface HistoryEntry {
  id: number;
  spec: SearchSpec;
  createdAt: string;
}
