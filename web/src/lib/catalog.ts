import { api } from "./api";
import { localized } from "./resources";
import type { Page } from "./types";
export interface CatalogEntry {
  group: { id: string; title: Record<string, string>; order: number };
  vendorRank: number;
  status?: "available" | "deferred";
  installable?: boolean;
  deferredReason?: Record<string, string>;
  sourceRefs?: string[];
	deviceVersions?: string[];
  verificationNote?: Record<string,string>;
  limitations?: Record<string,string>;
  support?: import("./resources").PackageSupport;
  id: string;
  name: string;
  version: string;
  productVersions: string;
  displayName: Record<string, string>;
  category: string;
  vendor: { id: string; title: Record<string, string> };
  product: { id: string; title: Record<string, string> };
  tier: string;
  sources: string[];
  verification: string;
  mock?: string;
  tags: string[];
  tagTitles?: Record<string, Record<string, string>>;
  classification?: { coverage: number; confirmedCoverage: number; totalReadonly: number; classified: number; confirmed: number; suggested: number; classes: Record<string, number> };
  operationCount: number;
  capabilityCount: number;
  datasetCount: number;
  capabilities: string[];
  datasets: (import("../data-search/types").Dataset & { fieldSource?: string; deviceVersions?: string[] })[];
  authType: string;
  pagination: string[];
  path: string;
  readme?: string;
  installedVersions: {
    id: number;
    name?: string;
    version: string;
    status: string;
  }[];
  installed: boolean;
  canUpgrade: boolean;
}
export const categories = [
  "firewall",
  "loadbalancer",
  "waf",
  "ids-ips",
  "ndr",
  "apt-sandbox",
  "hids",
  "edr",
  "vuln",
  "asset",
  "intel",
  "honeypot",
  "siem",
  "identity",
  "cloud",
  "gateway",
  "cmdb",
  "notify",
  "itsm",
  "demo",
];
export const verificationLevels = [
  "device",
  "vendor-docs",
  "octobus-parity",
  "octobus-request",
  "octobus-impl",
  "flocks",
  "first-party",
  "none",
];

export function productVersion(value: string | undefined): string {
  if (!value || value === "*" || /unspecified|unversioned|reference|fe5f59b|public api/i.test(value)) return "";
  const version = value.replace(/^=/, "").replace(/^V(?=\d)/, "v").replace(/ D(\d{4})(\d{2})(\d{2})$/, " ($1-$2-$3)").replace(/^API (\d)/, "API v$1");
  return /^\d/.test(version) ? "v" + version : version;
}
export function catalogTitle(entry: CatalogEntry, language: string): string {
  return [
    localized(entry.product.title, language, entry.product.id),
    productVersion(entry.productVersions),
  ].filter(Boolean).join(" ");
}
export async function allCatalog(): Promise<CatalogEntry[]> {
  const items: CatalogEntry[] = [];
  for (let page = 1; ; page++) {
    const batch = await api<Page<CatalogEntry>>(`/catalog?page=${page}&pageSize=200`);
    items.push(...batch.items);
    if (items.length >= batch.total || batch.items.length === 0) return items;
  }
}
