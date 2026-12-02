import { api, ApiError } from "../lib/api";
import { clearSearchSessions } from "../lib/data-search-sessions";
import { allDevices, allPackages, type PackageDetail } from "../lib/resources";
import type { Basis, SourceCatalog } from "./types";
export async function sourceCatalog(): Promise<SourceCatalog[]> {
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
      window.location.assign("/login");
    }
    throw new ApiError(
      error.code ?? "SF_UNAVAILABLE",
      error.message ?? "",
      error.requestId ?? "",
    );
  }
  const blob = await response.blob();
  let basis: Basis = JSON.parse(
    response.headers.get("X-Data-Basis") ??
      '{"fetched":0,"matched":0,"truncated":false}',
  );
  let truncated = response.headers.get("X-Export-Truncated") === "true",
    rows: number | undefined;
  if (format === "json") {
    const body = JSON.parse(await blob.text());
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
