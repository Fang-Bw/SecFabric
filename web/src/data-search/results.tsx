import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import {
  AlertCircle,
  ChevronRight,
  ArrowUp,
  ArrowDown,
} from "lucide-react";
import { api } from "../lib/api";
import { localized } from "../lib/resources";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import {
  ErrorNotice,
  Loading,
  EmptyState,
  Field,
  Input,
} from "../components/shared";
import { isExpired, sessionPath } from "./api";
import { moveColumn } from "./model";
import type {
  Basis,
  DataField,
  Distribution,
  FilterNode,
  Timeline,
} from "./types";

export function BasisNotice({ basis }: { basis: Basis }) {
  const { t } = useTranslation();
  return (
    <div className="ds-basis">
      <span>
        {t("data.basis", { matched: basis.matched, fetched: basis.fetched })}
      </span>
      {basis.truncated && (
        <span className="ds-truncated">{t("data.truncateHelp")}</span>
      )}
    </div>
  );
}
export function SessionError({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry: () => void;
}) {
  const { t } = useTranslation();
  if (!isExpired(error)) return <ErrorNotice error={error} onRetry={onRetry} />;
  return (
    <div className="notice notice-warning" role="alert">
      <AlertCircle size={18} />
      <div>
        <p>{t("data.expired")}</p>
        <Button variant="outline" onClick={onRetry}>
          {t("data.rerun")}
        </Button>
      </div>
    </div>
  );
}
export { SourceBar, SourceDetail } from "./source-results";
function spanMilliseconds(span: string) {
  const units: Record<string, number> = { h: 3600000, m: 60000, s: 1000 };
  return (
    Array.from(span.matchAll(/([\d.]+)(h|m|s)/g)).reduce(
      (sum, m) => sum + Number(m[1]) * units[m[2]],
      0,
    ) || 60000
  );
}
export function Histogram({
  timeline,
  onSelect,
}: {
  timeline: Timeline;
  onSelect: (time: { earliest: string; latest: string }) => void;
}) {
  const { t, i18n } = useTranslation(),
    [start, setStart] = useState(0),
    [end, setEnd] = useState(Math.max(0, timeline.buckets.length - 1)),
    [drag, setDrag] = useState<[number, number]>(),
    origin = useRef<number | undefined>(undefined);
  const buckets = timeline.buckets,
    max = Math.max(1, ...buckets.map((b) => b.count));
  const apply = (a: number, b: number) => {
    if (!buckets.length) return;
    const first = Math.min(a, b),
      last = Math.max(a, b),
      span = spanMilliseconds(timeline.span);
    onSelect({
      earliest: new Date(buckets[first].time).toISOString(),
      latest: new Date(Date.parse(buckets[last].time) + span).toISOString(),
    });
  };
  function indexAt(event: React.PointerEvent<HTMLDivElement>) {
    const rect = event.currentTarget.getBoundingClientRect();
    return Math.min(
      buckets.length - 1,
      Math.max(
        0,
        Math.floor(((event.clientX - rect.left) / rect.width) * buckets.length),
      ),
    );
  }
  return (
    <section className="ds-histogram">
      <div className="ds-section-heading">
        <h2>{t("data.histogram")}</h2>
        <BasisNotice basis={timeline.basis} />
      </div>
      <p className="hint">{t("data.brush")}</p>
      <div
        className="ds-bars"
        aria-label={t("data.histogram")}
        onPointerDown={(e) => {
          if (!buckets.length) return;
          origin.current = indexAt(e);
          setDrag([origin.current, origin.current]);
          e.currentTarget.setPointerCapture(e.pointerId);
        }}
        onPointerMove={(e) => {
          if (origin.current !== undefined)
            setDrag([origin.current, indexAt(e)]);
        }}
        onPointerUp={(e) => {
          if (origin.current !== undefined) {
            const last = indexAt(e);
            setStart(Math.min(origin.current, last));
            setEnd(Math.max(origin.current, last));
            apply(origin.current, last);
            origin.current = undefined;
            setDrag(undefined);
          }
        }}
        onPointerCancel={() => {
          origin.current = undefined;
          setDrag(undefined);
        }}
      >
        {buckets.map((bucket, i) => (
          <div
            className={`ds-bar ${drag && i >= Math.min(...drag) && i <= Math.max(...drag) ? "ds-bar-selected" : ""}`}
            key={bucket.time}
            title={`${new Date(bucket.time).toLocaleString(i18n.language)} · ${bucket.count}`}
            style={{ height: `${Math.max(2, (bucket.count / max) * 100)}%` }}
          />
        ))}
      </div>
      <div className="ds-axis">
        <span>
          {buckets[0] &&
            new Date(buckets[0].time).toLocaleString(i18n.language)}
        </span>
        <span>
          {buckets.at(-1) &&
            new Date(buckets.at(-1)!.time).toLocaleString(i18n.language)}
        </span>
      </div>
      <details className="ds-keyboard-range">
        <summary>{t("data.custom")}</summary>
        <div className="ds-toolbar">
          {[
            ["from", start, setStart],
            ["to", end, setEnd],
          ].map(([label, value, update]) => (
            <Field label={t("data." + label)} key={String(label)}>
              <select
                value={value as number}
                onChange={(e) =>
                  (update as (n: number) => void)(Number(e.target.value))
                }
              >
                {buckets.map((b, i) => (
                  <option value={i} key={b.time}>
                    {new Date(b.time).toLocaleString(i18n.language)}
                  </option>
                ))}
              </select>
            </Field>
          ))}
          <Button onClick={() => apply(start, end)} disabled={!buckets.length}>
            {t("data.applyTime")}
          </Button>
        </div>
      </details>
    </section>
  );
}
export function Facet({
  id,
  field,
  onFilter,
  onClose,
  onExpired,
}: {
  id: string;
  field: DataField;
  onFilter: (node: FilterNode) => void;
  onClose: () => void;
  onExpired: () => void;
}) {
  const { t, i18n } = useTranslation(),
    query = useQuery({
      queryKey: ["data-top", id, field.key],
      queryFn: () =>
        api<Distribution>(
          `${sessionPath(id)}/fields/${encodeURIComponent(field.key)}/top?limit=10`,
        ),
      retry: false,
    });
  return (
    <Dialog
      open
      title={t("data.fieldTop", {
        name: localized(field.title, i18n.language, field.key),
      })}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      {query.isPending && <Loading />}
      {query.error && (
        <SessionError
          error={query.error}
          onRetry={
            isExpired(query.error) ? onExpired : () => void query.refetch()
          }
        />
      )}
      {query.data && (
        <>
          <BasisNotice basis={query.data.basis} />
          <p className="hint">
            {t(
              field.type === "ARRAY" ? "data.arrayBasis" : "data.percentBasis",
            )}
          </p>
          {!query.data.items.length && (
            <EmptyState
              title={t("data.noResults")}
              description={t("data.noResultsHelp")}
            />
          )}
          <ul className="ds-facets">
            {query.data.items.map((item, index) => {
              const label = localized(
                field.enum?.find((e) => e.value === item.value)?.title,
                i18n.language,
                String(item.value),
              );
              return (
                <li key={index}>
                  <div className="ds-facet-value">
                    <strong title={label}>{label}</strong>
                    <span>
                      {item.count} · <span>{item.percent.toFixed(1)}%</span>
                    </span>
                  </div>
                  <div className="ds-percent">
                    <span
                      style={{ width: `${Math.min(100, item.percent)}%` }}
                    />
                  </div>
                  <div className="ds-facet-actions">
                    {(field.operators.includes("eq") ||
                      field.type === "ARRAY") && (
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={`${t("data.include")} ${label}`}
                        onClick={() =>
                          onFilter({
                            field: field.key,
                            op: field.type === "ARRAY" ? "array_has" : "eq",
                            value: item.value,
                          })
                        }
                      >
                        {t("data.include")}
                      </Button>
                    )}
                    {field.operators.includes("ne") && (
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={`${t("data.exclude")} ${label}`}
                        onClick={() =>
                          onFilter({
                            field: field.key,
                            op: "ne",
                            value: item.value,
                          })
                        }
                      >
                        {t("data.exclude")}
                      </Button>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        </>
      )}
    </Dialog>
  );
}
export function FieldPanel({
  fields,
  columns,
  onColumns,
  onFacet,
  hasResult,
  timeField = "event_time",
}: {
  fields: DataField[];
  columns: string[];
  onColumns: (columns: string[]) => void;
  onFacet: (field: DataField) => void;
  hasResult: boolean;
  timeField?: string;
}) {
  const { t, i18n } = useTranslation(),
    [search, setSearch] = useState(""),
    [tier, setTier] = useState("common"),
    dragged = useRef("");
  const matches = (f: DataField) =>
    (f.key + " " + localized(f.title, i18n.language))
      .toLowerCase()
      .includes(search.toLowerCase());
  const available = fields.filter(
    (f) =>
      !columns.includes(f.key) &&
      matches(f) &&
      (tier === "all" || ["common", "core"].includes(f.tier)),
  );
  const groups: Record<string, DataField[]> = {};
  for (const f of available) {
    const group = f.key.startsWith("x-") ? f.key.split(".")[0] : f.tier;
    (groups[group] ??= []).push(f);
  }
  function item(f: DataField, selected: boolean) {
    const label = `${f.key} (${localized(f.title, i18n.language)})`,
      index = columns.indexOf(f.key);
    return (
      <div
        key={f.key}
        className="ds-field-row"
        draggable={selected}
        onDragStart={() => {
          dragged.current = f.key;
        }}
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          if (selected) onColumns(moveColumn(columns, dragged.current, f.key));
        }}
      >
        <label title={label}>
          <input
            type="checkbox"
            checked={selected}
            disabled={f.key === timeField}
            onChange={() =>
              onColumns(
                selected
                  ? columns.filter((c) => c !== f.key)
                  : [...columns, f.key],
              )
            }
          />
          <span>
            <code>{f.key}</code>
            <small>{localized(f.title, i18n.language)}</small>
          </span>
        </label>
        <div className="ds-field-buttons">
          {selected && (
            <>
              <Button
                size="icon"
                variant="ghost"
                disabled={index === 0}
                aria-label={t("data.moveUp", { name: f.key })}
                onClick={() =>
                  onColumns(moveColumn(columns, f.key, columns[index - 1]))
                }
              >
                <ArrowUp size={11} />
              </Button>
              <Button
                size="icon"
                variant="ghost"
                disabled={index === columns.length - 1}
                aria-label={t("data.moveDown", { name: f.key })}
                onClick={() =>
                  onColumns(moveColumn(columns, f.key, columns[index + 1]))
                }
              >
                <ArrowDown size={11} />
              </Button>
            </>
          )}
          {f.facet && (
            <Button
              size="icon"
              variant="ghost"
              disabled={!hasResult}
              aria-label={t("data.fieldTop", {
                name: localized(f.title, i18n.language),
              })}
              onClick={() => onFacet(f)}
            >
              <ChevronRight size={14} />
            </Button>
          )}
        </div>
      </div>
    );
  }
  return (
    <div className="ds-field-panel">
      <Input
        aria-label={t("data.fieldSearch")}
        placeholder={t("data.fieldSearch")}
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      <h3>
        {t("data.selectedFields")} <span>{columns.length}</span>
      </h3>
      {columns
        .map((key) => fields.find((f) => f.key === key))
        .filter((f): f is DataField => !!f && matches(f))
        .map((f) => item(f, true))}
      <h3>{t("data.availableFields")}</h3>
      <select
        aria-label={t("data.availableFields")}
        value={tier}
        onChange={(e) => setTier(e.target.value)}
      >
        <option value="common">{t("data.common")}</option>
        <option value="all">{t("data.all")}</option>
      </select>
      {Object.entries(groups).map(([name, list]) => (
        <section key={name}>
          <h4>
            {name.startsWith("x-")
              ? name
              : t(
                  "data." +
                    ({ common: "standard", core: "core", other: "other" }[
                      name
                    ] ?? "extensions"),
                )}
          </h4>
          {list.map((f) => item(f, false))}
        </section>
      ))}
    </div>
  );
}
export function GroupCounts({
  id,
  by,
  onRetry,
}: {
  id: string;
  by: string[];
  onRetry: () => void;
}) {
  const { t } = useTranslation(),
    query = useQuery({
      queryKey: ["data-groups", id, by],
      queryFn: () =>
        api<Distribution>(
          `${sessionPath(id)}/groups?by=${encodeURIComponent(by.join(","))}&limit=50`,
        ),
      retry: false,
    });
  if (query.isPending) return <Loading />;
  if (query.error)
    return (
      <SessionError
        error={query.error}
        onRetry={isExpired(query.error) ? onRetry : () => void query.refetch()}
      />
    );
  return (
    <section className="ds-group-results">
      <h3>{t("data.groups")}</h3>
      <BasisNotice basis={query.data.basis} />
      <div className="ds-scroll">
        <table>
          <thead>
            <tr>
              {by.map((f) => (
                <th key={f}>{f}</th>
              ))}
              <th>{t("data.matched", { count: query.data.basis.matched })}</th>
            </tr>
          </thead>
          <tbody>
            {query.data.items.map((item, i) => (
              <tr key={i}>
                {by.map((f) => (
                  <td key={f}>
                    {String((item.value as Record<string, unknown>)[f] ?? "—")}
                  </td>
                ))}
                <td>{item.count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
