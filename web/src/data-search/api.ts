import { api, ApiError } from "../lib/api";
import { clearSearchSessions } from "../lib/data-search-sessions";
import { allDevices, allPackages, type Device, type PackageDetail } from "../lib/resources";
import type { Basis, Dataset, SourceCatalog } from "./types";

interface DataSourceEntry {
  deviceId: number;
  deviceName: string;
  packageName: string;
  packageVersion: string;
  vendor?: string;
  deviceLabels?: Record<string, string>;
  healthStatus: string;
  datasetId: string;
  kind: string;
  dataTypes: string[];
  timePushdown: boolean;
  pushdown: Record<string, string[]>;
  requiredFilters?: { allOf?: string[]; anyOf?: string[] };
  maxRows: number;
  maxTimeSpan?: string;
  requireTimePushdown?: boolean;
}

// 优先调用单次聚合接口 GET /api/v1/data/sources（仅需 data:search 权限，彻底消除 N+1 包详情请求与 403/404 噪音），
// 仅在旧单元测 mock 未返回 .sources 数组且允许读取设备/包目录时回退到旧合并逻辑。
export async function sourceCatalog(allowLegacyFallback = true): Promise<SourceCatalog[]> {
  try {
    const res = await api<{ sources?: DataSourceEntry[] }>("/data/sources");
    if (Array.isArray(res?.sources)) {
      const grouped = new Map<number, SourceCatalog>();
      for (const entry of res.sources) {
        let bucket = grouped.get(entry.deviceId);
        if (!bucket) {
          bucket = {
            vendor: entry.vendor,
            device: {
              id: entry.deviceId,
              name: entry.deviceName,
              packageName: entry.packageName,
              packageVersion: entry.packageVersion,
              labels: entry.deviceLabels ?? {},
              enabled: true,
              healthStatus: entry.healthStatus,
              healthMessage: "",
              productVersion: "",
              config: {},
              secrets: {},
              createdAt: "",
              updatedAt: "",
            } as Device,
            datasets: [],
          };
          grouped.set(entry.deviceId, bucket);
        }
        const ds: Dataset = {
          id: entry.datasetId,
          kind: entry.kind,
          dataTypes: entry.dataTypes ?? [],
          pushdown: entry.pushdown ?? {},
          requiredFilters: entry.requiredFilters,
          maxRows: entry.maxRows,
          maxTimeSpan: entry.maxTimeSpan,
          requireTimePushdown: entry.requireTimePushdown,
          timePushdown: entry.timePushdown,
        };
        bucket.datasets.push(ds);
      }
      return [...grouped.values()];
    }
  } catch (err) {
    if (!allowLegacyFallback) {
      throw err;
    }
  }
  if (!allowLegacyFallback) {
    return [];
  }
  const [devices, packages] = await Promise.all([allDevices(), allPackages()]);
  const active = packages.filter(
    (p) =>
      p.status === "active" &&
      devices.some(
        (d) => d.packageName === p.name && d.packageVersion === p.version,
      ),
  );
  const details = await Promise.all(
    active.map((p) => api<PackageDetail>("/packages/" + p.id)),
  );
  return devices
    .filter((d) => d.enabled)
    .map((device) => {
      const pkg = details.find(
        (p) =>
          p.name === device.packageName && p.version === device.packageVersion,
      );
      return { device, datasets: pkg?.datasets ?? [] };
    })
    .filter((source) => source.datasets.length > 0);
}
export async function downloadExport(
  id: string,
  format: "csv" | "json",
  columns: string[],
) {
  const query = new URLSearchParams({ format, columns: columns.join(",") });
  const response = await fetch(
    `/api/v1/data/searches/${encodeURIComponent(id)}/export?${query}`,
    { credentials: "include" },
  );
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    if (response.status === 401) {
      clearSearchSessions();
      const target = window.location.pathname + window.location.search;
      window.location.assign(
        target && target !== "/" && window.location.pathname !== "/login"
          ? "/login?redirect=" + encodeURIComponent(target)
          : "/login",
      );
    }
    throw new ApiError(
      error.code ?? "SF_UNAVAILABLE",
      error.message ?? "",
      error.requestId ?? "",
    );
  }
  const jsonText = format === "json" ? await response.clone().text() : undefined;
  const blob = await response.blob();
  let basis: Basis = JSON.parse(
    response.headers.get("X-Data-Basis") ??
      '{"fetched":0,"matched":0,"truncated":false}',
  );
  let truncated = response.headers.get("X-Export-Truncated") === "true",
    rows: number | undefined;
  if (format === "json") {
    const body = JSON.parse(jsonText!);
    basis = body.basis;
    truncated = body.exportTruncated;
    rows = body.rows.length;
  }
  const disposition = response.headers.get("Content-Disposition") ?? "";
  const encoded = disposition.match(/filename\*=UTF-8''([^;]+)/i)?.[1];
  let filename =
    disposition.match(/filename="([^"]+)"/i)?.[1] ??
    disposition.match(/filename=([^;]+)/i)?.[1];
  try {
    if (encoded) filename = decodeURIComponent(encoded);
  } catch {
    /* Use the ordinary filename if extended encoding is invalid. */
  }
  filename = filename?.trim().split(/[\\/]/).pop();
  return {
    blob,
    basis,
    truncated,
    rows,
    filename: filename || `secfabric-data.${format}`,
  };
}
export const sessionPath = (id: string) =>
  "/data/searches/" + encodeURIComponent(id);
export const isExpired = (error: unknown) =>
  error instanceof ApiError && error.code === "SF_NOT_FOUND";
