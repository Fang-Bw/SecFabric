import { randomUUID } from "../lib/uuid";
import type { Capability, JsonObject, JsonSchema } from "../lib/resources";
import type {
  Basis,
  DataField,
  DataKind,
  FilterChip,
  FilterNode,
  QueryTab,
  SearchSpec,
  SourceCatalog,
} from "./types";

export function valueMode(op: string) {
  if (
    [
      "exists",
      "not_exists",
      "is_empty",
      "is_not_empty",
      "is_local",
      "is_public",
    ].includes(op)
  )
    return "none";
  if (["between", "not_between", "ip_range"].includes(op)) return "range";
  if (
    [
      "in",
      "not_in",
      "contains",
      "not_contains",
      "cidr",
      "array_has_any",
      "array_has_all",
    ].includes(op)
  )
    return "list";
  return "single";
}
function validIP(value: string) {
  if (!value.includes(":"))
    return (
      /^(\d{1,3}\.){3}\d{1,3}$/.test(value) &&
      value.split(".").every((n) => Number(n) <= 255)
    );
  try {
    return new URL(`http://[${value}]/`).hostname.length > 0;
  } catch {
    return false;
  }
}
export function leafValue(field: DataField, op: string, values: string[]) {
  const mode = valueMode(op);
  if (mode === "none") return undefined;
  const parsed = values.map((v) => {
    if (field.type === "INT") {
      if (!/^[+-]?\d+$/.test(v.trim()) || !Number.isSafeInteger(Number(v)))
        throw new Error("value");
      return Number(v);
    }
    if (field.type === "NUMBER") {
      if (!v.trim() || !Number.isFinite(Number(v))) throw new Error("value");
      return Number(v);
    }
    if (field.type === "BOOL") {
      if (!["true", "false"].includes(v)) throw new Error("value");
      return v === "true";
    }
    if (field.type === "IP" && op !== "cidr" && !validIP(v))
      throw new Error("ip");
    if (field.type === "TIME") {
      if (!Number.isFinite(Date.parse(v))) throw new Error("time");
      return new Date(v).toISOString();
    }
    return v;
  });
  if (
    op === "cidr" &&
    values.some((v) => {
      const [ip, prefix, ...extra] = v.split("/");
      return (
        extra.length > 0 ||
        !validIP(ip) ||
        !/^\d+$/.test(prefix ?? "") ||
        Number(prefix) > (ip.includes(":") ? 128 : 32)
      );
    })
  )
    throw new Error("cidr");
  if (
    (mode === "range" && parsed.length !== 2) ||
    (mode === "list" && (!parsed.length || values.some((v) => !v.trim())))
  )
    throw new Error("value");
  return mode === "single" ? parsed[0] : parsed;
}
export function activeFilter(chips: FilterChip[]): FilterNode {
  const children = chips.filter((c) => c.enabled).map((c) => c.node);
  if (!children.length) return {};
  return children.length === 1 ? children[0] : { logic: "and", children };
}
const textOps = [
  "eq",
  "ne",
  "gt",
  "gte",
  "lt",
  "lte",
  "in",
  "cidr",
  "startswith",
];
export function splitTextFilters(chips: FilterChip[]) {
  const canText = (c: FilterChip) => {
    if (!c.enabled || c.node.logic) return false;
    if (c.node.op === "cidr")
      return Array.isArray(c.node.value) && c.node.value.length === 1;
    if (c.node.op === "startswith")
      return (
        typeof c.node.value === "string" &&
        c.node.value.length > 0 &&
        !/[ \t\n"|(),=<>!]/.test(c.node.value)
      );
    return (
      textOps.includes(c.node.op ?? "") ||
      (c.node.field === "*" && c.node.op === "contains")
    );
  };
  return {
    text: chips.filter(canText).map((c) => c.node),
    chips: chips.filter((c) => !canText(c)),
  };
}
export function filterChips(
  node: FilterNode | FilterNode[] | undefined,
): FilterChip[] {
  if (!node) return [];
  if (Array.isArray(node)) return node.map((node) => ({ node, enabled: true }));
  if (node.logic === "and")
    return (node.children ?? []).map((node) => ({ node, enabled: true }));
  return Object.keys(node).length ? [{ node, enabled: true }] : [];
}
export function byteOffset(text: string, bytes: number) {
  let offset = 0,
    used = 0;
  for (const character of text) {
    const size = new TextEncoder().encode(character).length;
    if (used + size > bytes) break;
    used += size;
    offset += character.length;
  }
  return offset;
}
export function pushdownCoverage(node: FilterNode, sources: SourceCatalog[]) {
  const datasets = sources.flatMap((source) => source.datasets);
  return {
    pushed: datasets.filter(
      (s) =>
        !node.logic &&
        (s.pushdown[node.field ?? ""] ?? []).includes(node.op ?? ""),
    ).length,
    total: datasets.length,
  };
}
export const resultCount = (basis: Basis) =>
  `${basis.matched}${basis.truncated ? "+" : ""}`;
export function primaryTimeField(kind?: DataKind): string | undefined {
  if (!kind || !kind.fields.length) {
    return kind?.key === "intel" ? "last_seen" : "event_time";
  }
  const candidates = [
    "event_time",
    "last_time",
    "process_time",
    "update_time",
    "first_time",
    "last_seen",
  ];
  for (const name of candidates) {
    if (kind.fields.some((f) => f.key === name && f.type === "TIME")) {
      return name;
    }
  }
  return kind.fields.find((f) => f.type === "TIME")?.key;
}

export function defaultSortForKind(
  kind?: DataKind,
): { field: string; desc: boolean }[] {
  const field = primaryTimeField(kind);
  return field ? [{ field, desc: true }] : [];
}

function nodeCompatibleWithKind(node: FilterNode, fields: Map<string, DataField>): boolean {
  if (node.logic) {
    return (node.children ?? []).every((child) => nodeCompatibleWithKind(child, fields));
  }
  if (!node.field || !node.op) return false;
  if (node.field === "*") return node.op === "contains";
  const field = fields.get(node.field);
  return !!field && field.operators.includes(node.op);
}

// 切换数据种类时保留在新种类字段字典中同样合法的锚点过滤条件（如 XDR 跨表共用的 agent_ip / host_name / source_id），
// 自动剔除原种类独有字段，避免按单机下钻资产/风险/基线时每次切换种类都丢失过滤条件触发 SF_FILTER_REQUIRED。
export function compatibleFilters(
  chips: FilterChip[],
  nextKind?: DataKind,
): FilterChip[] {
  if (!nextKind?.fields.length) return [];
  const fields = new Map(nextKind.fields.map((f) => [f.key, f]));
  return chips.filter((chip) => nodeCompatibleWithKind(chip.node, fields));
}

export function normalizeTabForKinds(tab: QueryTab, kinds: DataKind[]): QueryTab {
  const available = kinds.filter((k) => !k.reserved);
  if (!available.length) return tab;
  const matched = available.find((k) => k.key === tab.spec.kind);
  if (matched) {
    if (
      matched.fields.length > 0 &&
      tab.spec.sort?.length &&
      tab.spec.sort.some(
        (s) =>
          !matched.fields.some(
            (f) => f.key === s.field && !["JSON", "ARRAY"].includes(f.type),
          ),
      )
    ) {
      return {
        ...tab,
        spec: { ...tab.spec, sort: defaultSortForKind(matched) },
      };
    }
    return tab;
  }
  const fallback =
    available.find((k) => k.key === "event") ??
    available.find((k) => k.key === "manage_object") ??
    available[0];
  return {
    ...tab,
    spec: {
      ...tab.spec,
      kind: fallback.key,
      dataTypes: [],
      filter: {},
      selector: { deviceIds: [] },
      sort: defaultSortForKind(fallback),
    },
    filters: [],
    columns: [],
    groups: [],
  };
}

export function createTab(spec: Partial<SearchSpec> = {}): QueryTab {
  return {
    id: randomUUID(),
    spec: {
      mode: "api",
      kind: "event",
      dataTypes: ["process_start"],
      selector: { deviceIds: [] },
      time: {
        earliest: "-1h",
        latest: "now",
        tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
      },
      sort: [{ field: "event_time", desc: true }],
      ...spec,
    },
    filters: filterChips(spec.filter),
    columns: [],
    groups: [],
  };
}
export function tabSpec(tab: QueryTab): SearchSpec {
  const filter = activeFilter(tab.filters);
  const hasFilter = Object.keys(filter).length > 0;
  return {
    ...tab.spec,
    q: !hasFilter && tab.spec.q ? tab.spec.q : undefined,
    filter: !hasFilter && tab.spec.q ? undefined : filter,
    limit: 50,
  };
}
export function parseDeepLinkSearch(search: string): {
  spec?: Partial<SearchSpec>;
  autorun: boolean;
} {
  const params = new URLSearchParams(search);
  const keys = [
    "kind",
    "categories",
    "dataTypes",
    "q",
    "deviceIds",
    "xdr_domain",
    "excludeInternal",
    "from",
    "to",
    "autorun",
  ];
  if (!keys.some((k) => params.has(k))) {
    return { autorun: false };
  }
  const spec: Partial<SearchSpec> = {};
  const kind = params.get("kind")?.trim();
  if (kind) spec.kind = kind;
  const cats = params.get("categories");
  if (cats) {
    spec.categories = cats
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
  }
  const dataTypes = params.get("dataTypes");
  if (dataTypes) {
    spec.dataTypes = dataTypes
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
  } else if (kind && kind !== "event") {
    spec.dataTypes = [];
  }
  const q = params.get("q")?.trim();
  if (q) spec.q = q;
  const selector: NonNullable<SearchSpec["selector"]> = {};
  const deviceIdsRaw = params.get("deviceIds");
  if (deviceIdsRaw) {
    const ids = deviceIdsRaw
      .split(",")
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isInteger(n) && n > 0);
    if (ids.length) selector.deviceIds = ids;
  }
  const xdrDomain = params.get("xdr_domain")?.trim();
  if (xdrDomain) selector.labels = { "xdr.data_domain": xdrDomain };
  const excludeInternal = params.get("excludeInternal");
  if (excludeInternal === "1" || excludeInternal === "true") {
    selector.excludeLabels = { "sf.role": "xdr-internal" };
  }
  if (Object.keys(selector).length) spec.selector = selector;
  const from = params.get("from")?.trim();
  const to = params.get("to")?.trim();
  if (from && to) {
    spec.time = {
      earliest: from,
      latest: to,
      tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
    };
  }
  return { spec, autorun: params.get("autorun") === "1" };
}
const storageKey = (id: number) => `secfabric-data-search:${id}`;
export function saveTabs(
  storage: Pick<Storage, "setItem">,
  user: number,
  tabs: QueryTab[],
  active: string,
) {
  storage.setItem(
    storageKey(user),
    JSON.stringify({ version: 1, tabs, active }),
  );
}
function storedNode(node: FilterNode, depth = 0): boolean {
  if (!node || typeof node !== "object" || depth > 5) return false;
  if (node.logic)
    return (
      ["and", "or"].includes(node.logic) &&
      Array.isArray(node.children) &&
      node.children.every((child) => storedNode(child, depth + 1))
    );
  return typeof node.field === "string" && typeof node.op === "string";
}
function storedTab(tab: QueryTab): boolean {
  if (!tab || typeof tab.id !== "string" || typeof tab.spec?.kind !== "string")
    return false;
  if (
    !Array.isArray(tab.filters) ||
    !tab.filters.every(
      (chip) =>
        chip && typeof chip.enabled === "boolean" && storedNode(chip.node),
    )
  )
    return false;
  if (
    ![tab.columns, tab.groups].every(
      (values) =>
        Array.isArray(values) &&
        values.every((value) => typeof value === "string"),
    )
  )
    return false;
  const { time, selector, sort, dataTypes } = tab.spec;
  if (
    time &&
    (typeof time.earliest !== "string" || typeof time.latest !== "string")
  )
    return false;
  if (
    selector?.deviceIds &&
    (!Array.isArray(selector.deviceIds) ||
      !selector.deviceIds.every(Number.isInteger))
  )
    return false;
  if (
    dataTypes &&
    (!Array.isArray(dataTypes) ||
      !dataTypes.every((value) => typeof value === "string"))
  )
    return false;
  return (
    !sort ||
    (Array.isArray(sort) &&
      sort.every(
        (item) =>
          item &&
          typeof item.field === "string" &&
          typeof item.desc === "boolean",
      ))
  );
}
export function loadTabs(
  storage: Pick<Storage, "getItem">,
  user: number,
): { tabs: QueryTab[]; active: string } {
  try {
    const data = JSON.parse(storage.getItem(storageKey(user)) ?? "null");
    if (
      data?.version === 1 &&
      Array.isArray(data.tabs) &&
      data.tabs.length &&
      data.tabs.every(storedTab)
    )
      return {
        tabs: data.tabs,
        active: data.tabs.some((t: QueryTab) => t.id === data.active)
          ? data.active
          : data.tabs[0].id,
      };
  } catch {
    /* A corrupt or unavailable store must not prevent searching. */
  }
  const tab = createTab();
  return { tabs: [tab], active: tab.id };
}
export function moveColumn(columns: string[], from: string, to: string) {
  if (from === to || !columns.includes(from) || !columns.includes(to))
    return columns;
  const next = columns.filter((c) => c !== from);
  next.splice(columns.indexOf(to), 0, from);
  return next;
}
export interface Investigation {
  key: string;
  field: string;
  value: string;
  kind?: string;
  dataType?: string;
  filter: FilterNode;
}
export function investigate(
  row: JsonObject,
  availableKinds?: DataKind[],
): Investigation[] {
  const actions: Investigation[] = [];
  for (const field of [
    "host_ip",
    "agent_ip",
    "host_name",
    "vul_host_name",
    "pname",
    "euser",
    "login_user",
    "src_ip",
    "dst_ip",
    "attack_ip",
  ]) {
    if (typeof row[field] === "string" && row[field]) {
      actions.push({
        key: "filter",
        field,
        value: String(row[field]),
        filter: { field, op: "eq", value: row[field] },
      });
    }
  }
  const kindSet = availableKinds?.length
    ? new Set(availableKinds.map((k) => k.key))
    : undefined;
  const useXDR =
    kindSet?.has("manage_object") ||
    kindSet?.has("detect") ||
    kindSet?.has("vul") ||
    (!row.host_ip && Boolean(row.agent_ip || row.vul_host_name));
  const useLegacyBuiltins =
    !kindSet ||
    kindSet.has("alert") ||
    kindSet.has("vulnerability") ||
    kindSet.has("risk");

  if (!useXDR && useLegacyBuiltins && row.host_ip) {
    for (const [kind, dataType] of [
      ["asset", "host"],
      ["asset", "software"],
      ["vulnerability", ""],
      ["risk", ""],
      ["baseline", ""],
      ["alert", ""],
      ["event", "login"],
      ["event", "network_connection"],
    ])
      actions.push({
        key: kind + (dataType ? "." + dataType : ""),
        field: "host_ip",
        value: String(row.host_ip),
        kind,
        dataType,
        filter: { field: "host_ip", op: "eq", value: row.host_ip },
      });
  } else if (useXDR) {
    const ipAnchor =
      (typeof row.agent_ip === "string" && row.agent_ip) ||
      (typeof row.host_ip === "string" && row.host_ip) ||
      (typeof row.victim === "string" && row.victim) ||
      "";
    const hostAnchor =
      (typeof row.host_name === "string" && row.host_name) ||
      (typeof row.vul_host_name === "string" && row.vul_host_name) ||
      "";
    if (ipAnchor) {
      const xdrTargets: [string, string, string][] = [
        ["manage_object", "", "agent_ip"],
        ["asset", "", "agent_ip"],
        ["vul", "", "agent_ip"],
        ["baseline", "", "agent_ip"],
        ["detect", "", "agent_ip"],
        ["event", "login", "host_ip"],
        ["event", "network_connection", "host_ip"],
      ];
      for (const [kind, dataType, targetField] of xdrTargets) {
        if (kindSet && !kindSet.has(kind)) continue;
        actions.push({
          key: kind + (dataType ? "." + dataType : ""),
          field: targetField,
          value: ipAnchor,
          kind,
          dataType,
          filter: { field: targetField, op: "eq", value: ipAnchor },
        });
      }
    } else if (hostAnchor) {
      const hostTargets: [string, string][] = [
        ["manage_object", "host_name"],
        ["asset", "host_name"],
        ["vul", "vul_host_name"],
        ["event", "host_name"],
      ];
      for (const [kind, targetField] of hostTargets) {
        if (kindSet && !kindSet.has(kind)) continue;
        actions.push({
          key: kind,
          field: targetField,
          value: hostAnchor,
          kind,
          filter: { field: targetField, op: "eq", value: hostAnchor },
        });
      }
    }
  }
  const iocs: Record<string, string> = {
    dst_ip: "ip",
    src_ip: "ip",
    attack_ip: "ip",
    host_ip: "ip",
    agent_ip: "ip",
    domain: "domain",
    file_md5: "hash",
    file_sha256: "hash",
  };
  const iocType = row.ioc_type ?? row.data_type;
  if (typeof iocType === "string") iocs.ioc_value = iocType;
  const seen = new Set<string>();
  if (!kindSet || kindSet.has("intel")) {
    for (const [field, type] of Object.entries(iocs)) {
      const value = row[field];
      if (typeof value !== "string" || !value || seen.has(type + value))
        continue;
      seen.add(type + value);
      actions.push({
        key: "intel",
        field,
        value,
        kind: "intel",
        dataType: type,
        filter: { field: "ioc_value", op: "eq", value },
      });
    }
  }
  return actions;
}
function targetInput(schema: JsonSchema, type: string, value: string): unknown {
  const target = schema["x-sf-target"];
  if (target === type || (type === "ip" && target === "ip-or-cidr"))
    return schema.type === "array" ? [value] : value;
  if (schema.type === "array" && schema.items) {
    const child = targetInput(schema.items, type, value);
    return child === undefined ? undefined : [child];
  }
  const properties: JsonObject = {};
  for (const [key, child] of Object.entries(schema.properties ?? {})) {
    if (["__proto__", "constructor", "prototype"].includes(key)) continue;
    const input = targetInput(child, type, value);
    if (input !== undefined) properties[key] = input;
  }
  return Object.keys(properties).length ? properties : undefined;
}
export function responseChoices(
  capabilities: Capability[],
  type: string,
  value: string,
  allowed: boolean,
) {
  if (!allowed) return [];
  return capabilities
    .filter((c) => c.kind === "mutation" && c.deviceCount > 0)
    .flatMap((capability) => {
      const input = targetInput(capability.input, type, value) as
        JsonObject | undefined;
      return input ? [{ capability, input }] : [];
    });
}
export function rowTargets(row: JsonObject, fields: DataField[]) {
  return fields.flatMap((field) => {
    const value = row[field.key];
    if (typeof value !== "string" || !value) return [];
    let type =
      field.type === "IP"
        ? "ip"
        : field.key === "domain"
          ? "domain"
          : field.key === "account_id" && row.data_type === "account"
            ? "opaque"
            : field.key === "host_name"
            ? "host"
            : "";
    if (
      field.key === "ioc_value" &&
      ["ip", "domain"].includes(String(row.ioc_type ?? row.data_type))
    )
      type = String(row.ioc_type ?? row.data_type);
    return type ? [{ field: field.key, type, value }] : [];
  });
}
