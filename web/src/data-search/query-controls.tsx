import { useState } from "react";
import { useTranslation } from "react-i18next";
import { localized } from "../lib/resources";
import { DeviceSelectionDialog } from "../components/device-selection-dialog";
import { Dialog } from "../components/ui/dialog";
import { Button } from "../components/ui/button";
import { Field, Input } from "../components/shared";
import { StateTime } from "./state-time";
import { activeFilter, compatibleFilters, defaultSortForKind } from "./model";
import type {
  DataField,
  DataKind,
  QueryTab,
  SearchSpec,
  SourceCatalog,
} from "./types";
export const presets = ["-15m", "-1h", "-4h", "-24h", "-7d", "-30d"];
export function timeName(
  spec: SearchSpec,
  t: (key: string) => string,
  language?: string,
  semantics?: string,
) {
  if (semantics === "state") return t("data.currentState");
  const time = spec.time ?? { earliest: "-1h", latest: "now" };
  const display = (value: string) => {
    const date = new Date(value);
    return Number.isFinite(date.getTime())
      ? date.toLocaleString(language, {
          year: "numeric",
          month: "2-digit",
          day: "2-digit",
          hour: "2-digit",
          minute: "2-digit",
        })
      : value;
  };
  return time.latest === "now" && presets.includes(time.earliest)
    ? t("data." + time.earliest)
    : `${display(time.earliest)} → ${display(time.latest)}`;
}
export function queryName(
  spec: SearchSpec,
  kinds: DataKind[],
  language: string,
  t: (key: string) => string,
) {
  const kind = kinds.find((k) => k.key === spec.kind),
    subtype = kind?.data_types.find((d) => d.key === spec.dataTypes?.[0]);
  return `${localized(subtype?.title ?? kind?.title, language, spec.kind)} (${timeName(spec, t, language, kind?.time_semantics)})`;
}
function localTime(value: string) {
  const date = new Date(value);
  if (!Number.isFinite(date.getTime())) return "";
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
}
export function QuerySelectors({
  tab,
  kinds,
  sources,
  limited,
  matchedDevices,
  onChange,
}: {
  tab: QueryTab;
  kinds: DataKind[];
  sources: SourceCatalog[];
  limited: boolean;
  matchedDevices?: number;
  onChange: (tab: QueryTab) => void;
}) {
  const { t, i18n } = useTranslation(),
    [devicesOpen, setDevicesOpen] = useState(false),
    [custom, setCustom] = useState(false),
    [from, setFrom] = useState(localTime(tab.spec.time?.earliest ?? "")),
    [to, setTo] = useState(localTime(tab.spec.time?.latest ?? "")),
    [invalid, setInvalid] = useState(false);
  const kind = kinds.find((k) => k.key === tab.spec.kind),
    devices = Array.from(
      new Map(sources.map((s) => [s.device.id, s.device])).values(),
    ),
    domains = Array.from(
      new Set(
        sources
          .map((s) => s.device.labels?.["xdr.data_domain"])
          .filter((v): v is string => Boolean(v)),
      ),
    ),
    selectedCategory = tab.spec.categories?.[0] ?? "",
    visibleSubtypes = (kind?.data_types ?? []).filter(
      (d) => !selectedCategory || !d.category || d.category === selectedCategory,
    );
  const update = (spec: Partial<SearchSpec>) =>
    onChange({ ...tab, spec: { ...tab.spec, ...spec } });
  function preserveSelector(
    nextKind?: DataKind,
  ): NonNullable<SearchSpec["selector"]> {
    const prev = tab.spec.selector ?? { deviceIds: [] };
    if (!nextKind || !sources.length) {
      return { ...prev, deviceIds: prev.deviceIds ?? [] };
    }
    const validIds = new Set(devices.map((d) => d.id));
    return {
      ...prev,
      deviceIds: (prev.deviceIds ?? []).filter((id) => validIds.has(id)),
    };
  }
  function changeKind(kindKey: string) {
    const nextKind = kinds.find((k) => k.key === kindKey),
      keptFilters = compatibleFilters(tab.filters, nextKind);
    onChange({
      ...tab,
      spec: {
        ...tab.spec,
        kind: kindKey,
        categories: undefined,
        dataTypes: [],
        filter: activeFilter(keptFilters),
        selector: preserveSelector(nextKind),
        sort: defaultSortForKind(nextKind),
      },
      filters: keptFilters,
      columns: [],
      groups: [],
    });
  }
  const excludingInternal =
    tab.spec.selector?.excludeLabels?.["sf.role"] === "xdr-internal";
  const selectedDomain = tab.spec.selector?.labels?.["xdr.data_domain"] ?? "";
  return (
    <>
      <div className="ds-query-selectors">
        <Field label={t("data.kind")}>
          <select
            value={tab.spec.kind}
            onChange={(e) => changeKind(e.target.value)}
          >
            {kinds
              .filter((k) => !k.reserved)
              .map((k) => (
                <option value={k.key} key={k.key}>
                  {localized(k.title, i18n.language)}
                </option>
              ))}
          </select>
        </Field>
        {!!kind?.categories?.length && (
          <Field label={t("data.category")}>
            <select
              value={selectedCategory}
              onChange={(e) => {
                const cat = e.target.value;
                update({
                  categories: cat ? [cat] : undefined,
                  dataTypes: [],
                });
              }}
            >
              <option value="">{t("data.allCategories")}</option>
              {kind.categories.map((c) => (
                <option value={c.key} key={c.key}>
                  {localized(c.title, i18n.language, c.key)}
                </option>
              ))}
            </select>
          </Field>
        )}
        <Field label={t("data.subtype")}>
          <select
            disabled={!visibleSubtypes.length}
            value={tab.spec.dataTypes?.[0] ?? ""}
            onChange={(e) =>
              update({
                dataTypes: e.target.value ? [e.target.value] : [],
              })
            }
          >
            <option value="">{t("data.allTypes")}</option>
            {visibleSubtypes.map((d) => (
              <option value={d.key} key={d.key}>
                {localized(d.title, i18n.language)}
              </option>
            ))}
          </select>
        </Field>
        <div className="field">
          <span>{t("data.devices")}</span>
          <Button
            variant="outline"
            disabled={limited}
            onClick={() => setDevicesOpen(true)}
          >
            {tab.spec.selector?.deviceIds?.length || t("common.unrestricted")} ·{" "}
            {devices.length}
          </Button>
        </div>
        {kind?.time_semantics === "state" ? <StateTime tab={tab} fields={kind?.fields} onChange={onChange} /> : <>
        <Field label={t("data.time")}>
          <select
            value={
              tab.spec.time?.latest === "now" &&
              presets.includes(tab.spec.time.earliest)
                ? tab.spec.time.earliest
                : "custom"
            }
            onChange={(e) => {
              if (e.target.value === "custom") {
                setCustom(true);
                return;
              }
              update({
                time: {
                  earliest: e.target.value,
                  latest: "now",
                  tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
                },
              });
            }}
          >
            {presets.map((p) => (
              <option value={p} key={p}>
                {t("data." + p)}
              </option>
            ))}
            <option value="custom">{t("data.custom")}</option>
          </select>
        </Field>
        <Button size="sm" variant="ghost" onClick={() => setCustom(true)}>
          {t("data.custom")}
        </Button>
        </>}
      </div>
      {(domains.length > 0 ||
        excludingInternal ||
        selectedDomain ||
        matchedDevices !== undefined) && (
        <div className="ds-toolbar ds-xdr-filters">
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={excludingInternal}
              onChange={(e) => {
                const nextExclude = { ...(tab.spec.selector?.excludeLabels ?? {}) };
                if (e.target.checked) nextExclude["sf.role"] = "xdr-internal";
                else delete nextExclude["sf.role"];
                update({
                  selector: {
                    ...(tab.spec.selector ?? { deviceIds: [] }),
                    excludeLabels: Object.keys(nextExclude).length
                      ? nextExclude
                      : undefined,
                  },
                });
              }}
            />
            {t("data.excludeInternal")}
          </label>
          {(domains.length > 0 || selectedDomain) && (
            <label className="ds-domain-filter">
              <span>{t("data.xdrDomain")}</span>
              <select
                aria-label={t("data.xdrDomain")}
                value={selectedDomain}
                onChange={(e) => {
                  const nextLabels = { ...(tab.spec.selector?.labels ?? {}) };
                  if (e.target.value)
                    nextLabels["xdr.data_domain"] = e.target.value;
                  else delete nextLabels["xdr.data_domain"];
                  update({
                    selector: {
                      ...(tab.spec.selector ?? { deviceIds: [] }),
                      labels: Object.keys(nextLabels).length
                        ? nextLabels
                        : undefined,
                    },
                  });
                }}
              >
                <option value="">{t("data.allDomains")}</option>
                {Array.from(new Set([...domains, ...(selectedDomain ? [selectedDomain] : [])])).map(
                  (d) => (
                    <option key={d} value={d}>
                      {d}
                    </option>
                  ),
                )}
              </select>
            </label>
          )}
          {matchedDevices !== undefined && (
            <span className="hint">
              {t("data.matchedDevices", { count: matchedDevices })}
            </span>
          )}
        </div>
      )}
      {limited && <p className="hint">{t("data.metadataLimited")}</p>}
      {devicesOpen && (
        <DeviceSelectionDialog
          title={t("data.devices")}
          devices={devices}
          value={tab.spec.selector?.deviceIds ?? []}
          onChange={(deviceIds) =>
            update({
              selector: { ...(tab.spec.selector ?? {}), deviceIds },
            })
          }
          onClose={() => setDevicesOpen(false)}
        />
      )}
      {custom && kind?.time_semantics !== "state" && (
        <Dialog
          open
          title={t("data.custom")}
          onOpenChange={(open) => {
            if (!open) setCustom(false);
          }}
        >
          <div className="ds-range">
            <Field label={t("data.from")}>
              <Input
                type="datetime-local"
                value={from}
                onChange={(e) => setFrom(e.target.value)}
              />
            </Field>
            <Field label={t("data.to")}>
              <Input
                type="datetime-local"
                value={to}
                onChange={(e) => setTo(e.target.value)}
              />
            </Field>
          </div>
          {invalid && (
            <p role="alert" className="field-error">
              {t("data.invalidTime")}
            </p>
          )}
          <div className="dialog-actions">
            <Button variant="outline" onClick={() => setCustom(false)}>
              {t("common.cancel")}
            </Button>
            <Button
              onClick={() => {
                if (!from || !to || Date.parse(from) >= Date.parse(to)) {
                  setInvalid(true);
                  return;
                }
                update({
                  time: {
                    earliest: new Date(from).toISOString(),
                    latest: new Date(to).toISOString(),
                    tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
                  },
                });
                setCustom(false);
                setInvalid(false);
              }}
            >
              {t("common.confirm")}
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}
export function Processing({
  fields,
  tab,
  onChange,
  onClose,
  onColumns,
}: {
  fields: DataField[];
  tab: QueryTab;
  onChange: (tab: QueryTab) => void;
  onClose: () => void;
  onColumns: () => void;
}) {
  const { t, i18n } = useTranslation(),
    defaultField =
      fields.find((f) => f.type === "TIME")?.key ??
      fields.find((f) => !["JSON", "ARRAY"].includes(f.type))?.key ??
      "event_time",
    sort =
      tab.spec.sort?.[0] &&
      (!fields.length || fields.some((f) => f.key === tab.spec.sort?.[0]?.field))
        ? tab.spec.sort[0]
        : { field: defaultField, desc: true };
  return (
    <Dialog
      open
      title={t("data.processing")}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <Field label={t("data.sort")}>
        <select
          value={sort.field}
          onChange={(e) =>
            onChange({
              ...tab,
              spec: { ...tab.spec, sort: [{ ...sort, field: e.target.value }] },
            })
          }
        >
          {fields
            .filter((f) => !["JSON", "ARRAY"].includes(f.type))
            .map((f) => (
              <option key={f.key} value={f.key}>
                {localized(f.title, i18n.language)}
              </option>
            ))}
        </select>
      </Field>
      <select
        aria-label={t("data.sort") + " " + t("common.actions")}
        value={sort.desc ? "desc" : "asc"}
        onChange={(e) =>
          onChange({
            ...tab,
            spec: {
              ...tab.spec,
              sort: [{ ...sort, desc: e.target.value === "desc" }],
            },
          })
        }
      >
        <option value="desc">{t("data.desc")}</option>
        <option value="asc">{t("data.asc")}</option>
      </select>
      <h3>{t("data.groups")}</h3>
      <p className="hint">{t("data.groupLimit")}</p>
      <div className="ds-group-fields">
        {fields
          .filter((f) => f.type !== "JSON")
          .map((f) => (
            <label key={f.key} className="checkbox-label">
              <input
                type="checkbox"
                checked={tab.groups.includes(f.key)}
                disabled={!tab.groups.includes(f.key) && tab.groups.length >= 3}
                onChange={(e) =>
                  onChange({
                    ...tab,
                    groups: e.target.checked
                      ? [...tab.groups, f.key]
                      : tab.groups.filter((k) => k !== f.key),
                  })
                }
              />
              {localized(f.title, i18n.language)}
            </label>
          ))}
      </div>
      <Button
        variant="outline"
        onClick={() => {
          onClose();
          onColumns();
        }}
      >
        {t("common.columns")}
      </Button>
      <div className="ds-unavailable">
        {["stats", "timechart", "eval"].map((action) => (
          <span key={action}>
            <Button disabled variant="ghost">
              {action}
            </Button>
            <span className="hint">{t("data.collectedOnly")}</span>
          </span>
        ))}
      </div>
      <div className="dialog-actions">
        <Button onClick={onClose}>{t("common.confirm")}</Button>
      </div>
    </Dialog>
  );
}
