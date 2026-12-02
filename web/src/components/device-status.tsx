import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError } from "../lib/api";
import type { Device, PackageDetail, QueryResponse } from "../lib/resources";
import { Button } from "./ui/button";
import { EmptyState, ErrorNotice, Loading } from "./shared";
import { DetailGrid } from "./resource-widgets";

interface Status {
  cpu?: number; memory?: number; disk?: number; sessions?: number;
  uptime?: number; version?: string;
  license?: { status?: string; expiresAt?: string | null };
  ha?: { mode?: string; status?: string; peer?: string };
  interfaces?: { name: string; status?: string; ip?: string; rxBytes?: number; txBytes?: number }[];
}
export function DeviceStatus({ device, pkg, canQuery, canReadPackage }: {
  device: Device; pkg?: PackageDetail; canQuery: boolean; canReadPackage: boolean;
}) {
  const { t } = useTranslation();
  const supported = pkg?.bindings?.some((binding) => binding.capability === "device.status.read");
  const query = useQuery({
    queryKey: ["device-status", device.id, device.packageName, device.packageVersion],
    enabled: Boolean(supported && canQuery && canReadPackage && device.enabled),
    retry: false,
    refetchOnWindowFocus: false,
    queryFn: async () => {
      const result = await api<QueryResponse>("/query/capability", "POST", {
        capability: "device.status.read", selector: { deviceIds: [device.id] }, input: {},
      });
      const row = result.results.find((item) => item.deviceId === device.id);
      if (row?.status !== "ok" || !row.data) throw new ApiError(row?.error?.code ?? "SF_UPSTREAM_PROTOCOL", "", "");
      return row.data as Status;
    },
  });
  if (!canQuery || !canReadPackage) return <EmptyState description={t("status.permission")} />;
  if (!supported) return <EmptyState description={t("status.unsupported")} />;
  if (!device.enabled) return <EmptyState description={t("status.disabled")} />;
  const data = query.data;
  const number = (value: number | undefined, suffix = "") => typeof value === "number" ? value.toLocaleString() + suffix : t("common.none");
  return <section className="section device-status" aria-label={t("status.title")}>
    <div className="section-heading">
      <p className="muted">{t("status.help")}</p>
      <Button variant="outline" disabled={query.isFetching} onClick={() => void query.refetch()}>{t("status.refresh")}</Button>
    </div>
    <ErrorNotice error={query.error} />
    {query.isPending && <Loading />}
    {data && <>
      <dl className="device-status-grid">
        {(["cpu", "memory", "disk", "sessions"] as const).map((key) => <div className="card" key={key}>
          <dt>{t("status." + key)}</dt><dd>{number(data[key],key === "sessions" ? "" : "%")}</dd>
        </div>)}
      </dl>
      <DetailGrid items={[
        [t("status.version"), data.version ?? t("common.none")],
        [t("status.uptime"), typeof data.uptime === "number" ? t("status.seconds", { count: data.uptime }) : t("common.none")],
        [t("status.haMode"), data.ha?.mode ?? t("common.none")],
        [t("status.haStatus"), data.ha?.status ?? t("common.none")],
        [t("status.license"), data.license?.status ?? t("common.none")],
        [t("status.expiresAt"), data.license?.expiresAt ?? t("common.none")],
      ]} />
      {!!data.interfaces?.length && <div className="table-scroll"><table>
        <caption>{t("status.interfaces")}</caption>
        <thead><tr>{["interface", "state", "ip", "rxBytes", "txBytes"].map((key) => <th key={key}>{t("status." + key)}</th>)}</tr></thead>
        <tbody>{data.interfaces.map((item) => <tr key={item.name}>
          <td>{item.name}</td><td>{item.status ?? "—"}</td><td>{item.ip ?? "—"}</td><td>{number(item.rxBytes)}</td><td>{number(item.txBytes)}</td>
        </tr>)}</tbody>
      </table></div>}
    </>}
  </section>;
}
