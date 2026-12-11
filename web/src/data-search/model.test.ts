import { describe, expect, it } from "vitest";
import {
  activeFilter,
  compatibleFilters,
  splitTextFilters,
  valueMode,
  leafValue,
  byteOffset,
  pushdownCoverage,
  resultCount,
  createTab,
  loadTabs,
  normalizeTabForKinds,
  saveTabs,
  investigate,
  responseChoices,
  moveColumn,
  rowTargets,
} from "./model";
import type { DataField, FilterNode, QueryTab, SourceCatalog } from "./types";
import type { Capability } from "../lib/resources";

const field = (type: string): DataField => ({
  key: "f",
  title: { en: "Field" },
  type,
  tier: "core",
  operators: [],
  facet: true,
  default_column: false,
});
const leaf: FilterNode = { field: "host_ip", op: "eq", value: "10.20.0.10" };

describe("R10 filter and session contracts", () => {
  it("uses single, list, range, enum and no-value controls; preserves numeric and boolean types", () => {
    expect(valueMode("exists")).toBe("none");
    expect(valueMode("in")).toBe("list");
    expect(valueMode("contains")).toBe("list");
    expect(valueMode("between")).toBe("range");
    expect(valueMode("eq")).toBe("single");
    expect(leafValue(field("NUMBER"), "between", ["1", "5"])).toEqual([1, 5]);
    expect(leafValue(field("BOOL"), "eq", ["false"])).toBe(false);
    expect(leafValue(field("IP"), "cidr", ["2001:db8::/32"])).toEqual([
      "2001:db8::/32",
    ]);
    expect(() => leafValue(field("IP"), "cidr", ["10.1.1.1/99"])).toThrow();
    expect(() => leafValue(field("NUMBER"), "eq", [""])).toThrow();
  });
  it("separates text leaves from OR, nested and unsupported chips without dropping disabled conditions", () => {
    const group: FilterNode = {
      logic: "or",
      children: [leaf, { field: "pname", op: "regexp", value: "curl.*" }],
    };
    const split = splitTextFilters([
      { node: leaf, enabled: true },
      { node: group, enabled: true },
      { node: { field: "pname", op: "exists" }, enabled: false },
    ]);
    expect(split.text).toEqual([leaf]);
    expect(split.chips).toHaveLength(2);
    expect(activeFilter(split.chips)).toEqual(group);
  });
  it("converts UTF-8 bytes to DOM offsets for Chinese and surrogate pairs", () => {
    expect(byteOffset("中文 😀 x", 11)).toBe(5);
    expect(byteOffset("中文 😀 x", 12)).toBe(6);
    expect(byteOffset("中文 x", 7)).toBe(3);
  });
  it("labels mixed source pushdown and always treats groups as local", () => {
    const sources = [
      { device: { id: 1 }, datasets: [{ pushdown: { host_ip: ["eq"] } }] },
      { device: { id: 2 }, datasets: [{ pushdown: {} }] },
    ] as SourceCatalog[];
    expect(pushdownCoverage(leaf, sources)).toEqual({ pushed: 1, total: 2 });
    expect(
      pushdownCoverage({ logic: "or", children: [leaf] }, sources).pushed,
    ).toBe(0);
    expect(resultCount({ fetched: 5000, matched: 23, truncated: true })).toBe(
      "23+",
    );
  });
  it("persists only user-scoped query state and survives damaged storage", () => {
    const tab = createTab();
    tab.columns = ["event_time", "pname"];
    tab.spec.sort = [{ field: "pname", desc: false }];
    const store = new Map<string, string>();
    const storage = {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => {
        store.set(k, v);
      },
    };
    saveTabs(storage, 7, [tab], tab.id);
    expect(loadTabs(storage, 7).tabs[0]).toEqual(tab);
    expect(loadTabs(storage, 8).tabs[0].id).not.toBe(tab.id);
    store.set("secfabric-data-search:7", "not json");
    expect(loadTabs(storage, 7).tabs).toHaveLength(1);
    expect(
      moveColumn(["event_time", "pname", "host_ip"], "host_ip", "pname"),
    ).toEqual(["event_time", "host_ip", "pname"]);
  });
  it("generates host, process, user and IOC investigations only when values exist", () => {
    const items = investigate({
      host_ip: "10.20.0.10",
      pname: "curl",
      euser: "root",
      dst_ip: "203.0.113.66",
      domain: "c2.attack.example",
      file_md5: "abc",
    });
    expect(items.filter((x) => x.kind).map((x) => x.kind)).toEqual(
      expect.arrayContaining([
        "asset",
        "alert",
        "vulnerability",
        "risk",
        "baseline",
        "intel",
      ]),
    );
    expect(
      items.find((x) => x.kind === "intel" && x.dataType === "ip")?.filter
        .value,
    ).toBe("203.0.113.66");
    expect(investigate({})).toEqual([]);
  });
  it("selects write capabilities by D16 annotations, supports nested arrays and requires permission", () => {
    const definitions: Pick<
      Capability,
      "id" | "kind" | "deviceCount" | "input"
    >[] = [
      {
        id: "block",
        kind: "mutation",
        deviceCount: 1,
        input: {
          properties: {
            addresses: {
              type: "array",
              items: { type: "string" },
              "x-sf-target": "ip-or-cidr",
            },
          },
        },
      },
      {
        id: "domain",
        kind: "mutation",
        deviceCount: 1,
        input: {
          properties: { domain: { type: "string", "x-sf-target": "domain" } },
        },
      },
      {
        id: "read",
        kind: "readonly",
        deviceCount: 1,
        input: { properties: { ip: { type: "string", "x-sf-target": "ip" } } },
      },
      {
        id: "nested",
        kind: "mutation",
        deviceCount: 1,
        input: {
          properties: {
            targets: {
              type: "array",
              items: {
                type: "object",
                properties: { ip: { type: "string", "x-sf-target": "ip" } },
              },
            },
          },
        },
      },
    ];
    const caps: Capability[] = definitions.map((c) => ({
      ...c,
      risk: "L1",
      title: { en: c.id },
      output: {},
      packageCount: 1,
      packages: [],
      devices: ["fw"],
    }));
    expect(responseChoices(caps, "ip", "203.0.113.66", false)).toEqual([]);
    const choices = responseChoices(caps, "ip", "203.0.113.66", true);
    expect(choices.map((x) => x.capability.id)).toEqual(["block", "nested"]);
    expect(choices[0].input).toEqual({ addresses: ["203.0.113.66"] });
    expect(choices[1].input).toEqual({ targets: [{ ip: "203.0.113.66" }] });
  });
  it("normalizes restored leaves and preserves nontext filters", () => {
    const tab: QueryTab = createTab({ kind: "event", filter: leaf });
    expect(activeFilter(tab.filters)).toEqual(leaf);
    expect(tab.spec.mode).toBe("api");
  });
});
it("R10 never drops multiple CIDR values or whitespace prefixes when editing search text", () => {
  const chips = [
    {
      node: {
        field: "host_ip",
        op: "cidr",
        value: ["10.0.0.0/8", "172.16.0.0/12"],
      },
      enabled: true,
    },
    { node: { field: "pname", op: "startswith", value: "a b" }, enabled: true },
  ];
  expect(splitTextFilters(chips).text).toEqual([]);
  expect(splitTextFilters(chips).chips).toEqual(chips);
});

it("R12c account responses use stable device IDs, not ambiguous display names", () => {
  expect(rowTargets({account_id:"fake-id",account_name: "fake-user", data_type: "account"}, [
    {...field("STRING"),key:"account_name"}, {...field("STRING"),key:"account_id"},
  ])).toEqual([{field:"account_id",type:"opaque",value:"fake-id"}]);
});

it("R10 intelligence IOC targets use the dictionary data_type", () => {
  expect(
    rowTargets({ ioc_value: "203.0.113.66", data_type: "ip" }, [
      { ...field("STRING"), key: "ioc_value" },
    ]),
  ).toEqual([{ field: "ioc_value", type: "ip", value: "203.0.113.66" }]);
});
it("R10 rejects structurally damaged saved tab state", () => {
  const state = {
    version: 1,
    active: "old",
    tabs: [
      {
        id: "old",
        spec: { kind: "event" },
        filters: [null],
        columns: [42],
        groups: [],
      },
    ],
  };
  const restored = loadTabs({ getItem: () => JSON.stringify(state) }, 1);
  expect(restored.active).not.toBe("old");
});

it("R20 integer configuration filters retain numbers and reject fractions", () => {
  expect(leafValue(field("INT"), "eq", ["10"])).toBe(10);
  expect(leafValue(field("INT"), "between", ["2", "10"])).toEqual([2, 10]);
  for (const value of ["", "1.5", "NaN", "Infinity", "invalid", "9007199254740992", "9007199254740990.5"]) {
    expect(() => leafValue(field("INT"), "eq", [value])).toThrow();
  }
});

it("generates a valid UUIDv4 when crypto.randomUUID is unavailable on plain HTTP IP origins", () => {
  // 模拟非安全上下文（http://内网IP）：crypto.randomUUID 不可用，仅保留 getRandomValues。
  const desc = Object.getOwnPropertyDescriptor(globalThis.crypto, "randomUUID");
  Object.defineProperty(globalThis.crypto, "randomUUID", { value: undefined, configurable: true });
  try {
    const tab = createTab();
    expect(tab.id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  } finally {
    if (desc) Object.defineProperty(globalThis.crypto, "randomUUID", desc);
    else delete (globalThis.crypto as { randomUUID?: unknown }).randomUUID;
  }
});

it("normalizes default event tab to manage_object and process_time under XDR metadata mode", () => {
  const tab = createTab();
  const normalized = normalizeTabForKinds(tab, [
    {
      key: "manage_object",
      time_semantics: "state",
      title: { zh: "管理对象", en: "Manage object" },
      reserved: false,
      data_types: [{ key: "manage_object_host", title: { zh: "主机", en: "Host" } }],
      fields: [
        {
          key: "process_time",
          title: { zh: "处理时间", en: "Process time" },
          type: "TIME",
          tier: "common",
          facet: false,
          default_column: true,
          operators: ["between"],
        },
      ],
    },
  ]);
  expect(normalized.spec.kind).toBe("manage_object");
  expect(normalized.spec.dataTypes).toEqual([]);
  expect(normalized.spec.sort).toEqual([{ field: "process_time", desc: true }]);
});

it("retains compatible anchor filters across kind switches while dropping kind-specific fields", () => {
  const vulKind = {
    key: "vul",
    time_semantics: "state" as const,
    title: { zh: "风险", en: "Risk" },
    reserved: false,
    data_types: [{ key: "vul_patch", title: { zh: "补丁风险", en: "Patch risk" } }],
    fields: [
      { key: "agent_ip", title: { zh: "主机IP", en: "Host IP" }, type: "IP", tier: "common", facet: true, default_column: true, operators: ["eq", "in"] },
      { key: "vul_name", title: { zh: "风险名称", en: "Risk name" }, type: "STRING", tier: "core", facet: true, default_column: true, operators: ["eq", "contains"] },
    ],
  };
  const chips = [
    { node: { field: "agent_ip", op: "eq", value: "192.0.2.11" }, enabled: true },
    { node: { field: "pkg_name", op: "contains", value: "openssl" }, enabled: true },
  ];
  expect(compatibleFilters(chips, vulKind)).toEqual([
    { node: { field: "agent_ip", op: "eq", value: "192.0.2.11" }, enabled: true },
  ]);
});

