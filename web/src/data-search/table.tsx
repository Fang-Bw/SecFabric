import { Fragment, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import * as Dropdown from "@radix-ui/react-dropdown-menu";
import {
  ChevronRight,
  ChevronDown,
  Monitor,
  Terminal,
  ArrowDown,
  ArrowUp,
  Send,
} from "lucide-react";
import {
  useReactTable,
  getCoreRowModel,
  flexRender,
  type ColumnDef,
} from "@tanstack/react-table";
import { localized, type Capability, type JsonObject } from "../lib/resources";
import { Button } from "../components/ui/button";
import { EmptyState } from "../components/shared";
import { Dialog } from "../components/ui/dialog";
import { EventDispatch } from "../dispatch/preview";
import "../dispatch/style.css";
import { JsonViewer } from "../components/resource-widgets";
import {
  investigate,
  responseChoices,
  rowTargets,
  type Investigation,
} from "./model";
import type { DataField, DataKind, SearchSpec } from "./types";

export function InvestigationMenu({
  row,
  kinds,
  fields,
  capabilities,
  permissions,
  reason,
  onInvestigate,
  children,
}: {
  row: JsonObject;
  kinds?: DataKind[];
  fields: DataField[];
  capabilities: Capability[];
  permissions: string[];
  reason: string;
  onInvestigate: (action: Investigation) => void;
  children?: React.ReactNode;
}) {
  const { t, i18n } = useTranslation(),
    navigate = useNavigate();
  const actions = investigate(row, kinds),
    responses = rowTargets(row, fields)
      .flatMap((target) =>
        responseChoices(
          capabilities,
          target.type,
          target.value,
          permissions.includes("change:create"),
        ).map((choice) => ({ ...choice, target })),
      )
      .filter(
        (choice, index, list) =>
          list.findIndex(
            (item) =>
              item.capability.id === choice.capability.id &&
              item.target.value === choice.target.value,
          ) === index,
      );
  return (
    <Dropdown.Root>
      <Dropdown.Trigger asChild>
        {children ?? (
          <Button size="sm" variant="ghost">
            {t("data.investigate")}
            <ChevronDown size={12} />
          </Button>
        )}
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content
          className="dropdown-content ds-investigation-menu"
          sideOffset={4}
          collisionPadding={8}
          align="end"
        >
          {actions.map((action, i) => (
            <Dropdown.Item
              key={i}
              className="dropdown-item"
              onSelect={() => onInvestigate(action)}
            >
              {action.kind
                ? t("data.link." + action.key, { value: action.value })
                : t("data.filterBy", {
                    field: localized(
                      fields.find((f) => f.key === action.field)?.title,
                      i18n.language,
                      action.field,
                    ),
                    value: action.value,
                  })}
            </Dropdown.Item>
          ))}
          {responses.length > 0 && (
            <>
              <Dropdown.Separator className="ds-menu-separator" />
              <Dropdown.Label className="ds-menu-label">
                {t("data.respond")}
              </Dropdown.Label>
              {responses.map((choice, i) => (
                <Dropdown.Item
                  key={i}
                  className="dropdown-item"
                  onSelect={() =>
                    navigate(
                      "/response?capability=" +
                        encodeURIComponent(choice.capability.id),
                      {
                        state: {
                          dataSearch: {
                            capability: choice.capability.id,
                            input: choice.input,
                            reason,
                          },
                        },
                      },
                    )
                  }
                >
                  {localized(
                    choice.capability.title,
                    i18n.language,
                    choice.capability.id,
                  )}{" "}
                  · {choice.target.value}
                </Dropdown.Item>
              ))}
              <p className="hint ds-menu-help">{t("data.responseHelp")}</p>
            </>
          )}
          {!actions.length && !responses.length && (
            <Dropdown.Item disabled className="dropdown-item">
              {t("common.none")}
            </Dropdown.Item>
          )}
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  );
}
function displayValue(
  field: DataField | undefined,
  value: unknown,
  language: string,
) {
  if (value === null || value === undefined) return "—";
  if (field?.type === "TIME") {
    const date = new Date(String(value));
    return Number.isFinite(date.getTime())
      ? date.toLocaleString(language)
      : String(value);
  }
  if (field?.enum)
    return localized(
      field.enum.find((item) => item.value === value)?.title,
      language,
      String(value),
    );
  return typeof value === "object" ? JSON.stringify(value) : String(value);
}
function isEmptyFieldValue(v: unknown): boolean {
  return (
    v === undefined ||
    v === null ||
    v === "" ||
    (Array.isArray(v) && v.length === 0)
  );
}
function RowDetail({
  row,
  fields,
  permissions,
  onDispatch,
  onDetails,
}: {
  row: JsonObject;
  fields: DataField[];
  permissions: string[];
  onDispatch?: () => void;
  onDetails?: () => void;
}) {
  const { t, i18n } = useTranslation(),
    [nonEmptyOnly, setNonEmptyOnly] = useState(true);
  const groups = [
    ["common", "standard"],
    ["core", "core"],
    ["other", "other"],
    ["extension", "extensions"],
  ];
  return (
    <div className="ds-row-detail">
      <div className="ds-toolbar">
        {onDetails && (
          <Button variant="outline" onClick={onDetails}>
            {t("common.details")}
          </Button>
        )}
        {onDispatch && (
          <Button variant="outline" onClick={onDispatch}>
            {t("dispatch.action")}
          </Button>
        )}
        <label className="checkbox-label">
          <input
            type="checkbox"
            checked={nonEmptyOnly}
            onChange={(e) => setNonEmptyOnly(e.target.checked)}
          />
          {t("data.nonEmptyOnly")}
        </label>
      </div>
      {groups.map(([tier, label]) => {
        const list = fields.filter(
          (f) =>
            f.key !== "raw" &&
            (tier === "extension"
              ? f.key.startsWith("x-")
              : !f.key.startsWith("x-") && f.tier === tier) &&
            (!nonEmptyOnly || !isEmptyFieldValue(row[f.key])),
        );
        if (!list.length) return null;
        return (
          <section key={tier}>
            <h3>{t("data." + label)}</h3>
            <dl>
              {list.map((f) => (
                <div key={f.key}>
                  <dt>
                    {localized(f.title, i18n.language)} <code>{f.key}</code>
                  </dt>
                  <dd>{displayValue(f, row[f.key], i18n.language)}</dd>
                </div>
              ))}
            </dl>
          </section>
        );
      })}
      <p>
        {t("data.sourceDevice")}:{" "}
        {permissions.includes("device:read") ? (
          <Link to={"/devices/" + row.source_device_id}>
            {String(row.source_device ?? row.source_device_id ?? "—")}
          </Link>
        ) : (
          String(row.source_device ?? "—")
        )}
      </p>
      <details>
        <summary>{t("data.raw")}</summary>
        <JsonViewer value={row.raw ?? {}} label={t("data.raw")} />
      </details>
    </div>
  );
}
export function ResultsTable({
  kind = "event",
  kinds,
  rows,
  fields,
  columns,
  sort,
  onSort,
  capabilities,
  permissions,
  reason,
  onInvestigate,
}: {
  kind?: string;
  kinds?: DataKind[];
  rows: JsonObject[];
  fields: DataField[];
  columns: string[];
  sort: SearchSpec["sort"];
  onSort: (field: string) => void;
  capabilities: Capability[];
  permissions: string[];
  reason: string;
  onInvestigate: (action: Investigation) => void;
}) {
  const { t, i18n } = useTranslation(),
    [expanded, setExpanded] = useState<Record<number, boolean>>({}),
    [dispatching, setDispatching] = useState<JsonObject>(),
    [detail, setDetail] = useState<JsonObject>();
  const canDispatch = permissions.includes("dispatch:execute") && permissions.includes("change:create");
  const dispatch = (row: JsonObject) => setDispatching(Object.fromEntries(fields.filter(f => f.key !== "raw" && !f.key.startsWith("x-") && !f.key.startsWith("secret") && row[f.key] !== undefined).map(f => [f.key, row[f.key]])));
  const menu = (row: JsonObject, children?: React.ReactNode) => (
    <InvestigationMenu
      row={row}
      kinds={kinds}
      fields={fields}
      capabilities={capabilities}
      permissions={permissions}
      reason={reason}
      onInvestigate={onInvestigate}
    >
      {children}
    </InvestigationMenu>
  );
  const definitions: ColumnDef<JsonObject>[] = [
    {
      id: "expand",
      header: () => null,
      cell: ({ row }) => (
        <Button
          size="icon"
          variant="ghost"
          aria-expanded={!!expanded[row.index]}
          aria-label={t(
            expanded[row.index] ? "data.collapseRow" : "data.expandRow",
            { row: row.index + 1 },
          )}
          onClick={() =>
            setExpanded({ ...expanded, [row.index]: !expanded[row.index] })
          }
        >
          {expanded[row.index] ? (
            <ChevronDown size={14} />
          ) : (
            <ChevronRight size={14} />
          )}
        </Button>
      ),
    },
    ...columns.map((key) => {
      const field = fields.find((f) => f.key === key);
      return {
        id: key,
        accessorFn: (row: JsonObject) => row[key],
        header: () => (
          <button
            className="ds-sort"
            title={localized(field?.title, i18n.language, key)}
            onClick={() => onSort(key)}
            disabled={["JSON", "ARRAY"].includes(field?.type ?? "")}
          >
            <span>{localized(field?.title, i18n.language, key)}</span>
            {sort?.[0]?.field === key &&
              (sort[0].desc ? <ArrowDown size={12} /> : <ArrowUp size={12} />)}
          </button>
        ),
        cell: ({ row }: { row: { original: JsonObject } }) => {
          const value = row.original[key],
            text = displayValue(field, value, i18n.language);
          if (
            field?.type === "TIME" &&
            typeof value === "string" &&
            Number.isFinite(Date.parse(value))
          ) {
            const at = new Date(value);
            return (
              <time className="ds-time" dateTime={value} title={value}>
                <span>{at.toLocaleDateString(i18n.language)}</span>
                <span>
                  {at.toLocaleTimeString(i18n.language, { hour12: false })}
                </span>
              </time>
            );
          }
          if (field?.type === "IP" && value) {
            const os = String(row.original.os_type ?? "").toLowerCase();
            return menu(
              row.original,
              <button className="ds-ip" title={String(value)}>
                {key === "host_ip" && os === "linux" && <Terminal size={13} />}
                {key === "host_ip" && os === "windows" && <Monitor size={13} />}
                <span>{text}</span>
              </button>,
            );
          }
          return (
            <span
              className="ds-cell"
              title={
                typeof value === "object"
                  ? JSON.stringify(value)
                  : String(value ?? "")
              }
            >
              {text}
            </span>
          );
        },
      };
    }),
    {
      id: "actions",
      header: () => t("common.actions"),
      cell: ({ row }) => <div className="actions">{menu(row.original)}{canDispatch && <Button size="icon" variant="ghost" title={t("dispatch.action")} aria-label={t("dispatch.action")} onClick={() => dispatch(row.original)}><Send size={14} /></Button>}</div>,
    },
  ];
  const table = useReactTable({
    data: rows,
    columns: definitions,
    getCoreRowModel: getCoreRowModel(),
    manualSorting: true,
    manualPagination: true,
  });
  if (!rows.length)
    return (
      <EmptyState
        title={t("data.noResults")}
        description={t("data.noResultsHelp")}
      />
    );
  const widths = columns.map((key) =>
    columnWidth(
      key,
      fields.find((field) => field.key === key),
    ),
  );
  return (
    <div
      className="ds-scroll"
      tabIndex={0}
      role="region"
      aria-label={t("data.events")}
    >
      <table
        className="ds-table"
        style={{
          minWidth: Math.max(
            820,
            140 + widths.reduce<number>((sum, width) => sum + (width ?? 80), 0),
          ),
        }}
      >
        <colgroup>
          <col style={{ width: 36 }} />
          {columns.map((key, index) => (
            <col key={key} style={{ width: widths[index] }} />
          ))}
          <col style={{ width: 104 }} />
        </colgroup>
        <thead>
          {table.getHeaderGroups().map((group) => (
            <tr key={group.id}>
              {group.headers.map((header) => (
                <th
                  scope="col"
                  className={
                    header.id === "actions"
                      ? "ds-actions"
                      : header.id === "expand"
                        ? "ds-expand"
                        : ""
                  }
                  key={header.id}
                  aria-sort={
                    header.id === sort?.[0]?.field
                      ? sort[0].desc
                        ? "descending"
                        : "ascending"
                      : undefined
                  }
                >
                  {flexRender(
                    header.column.columnDef.header,
                    header.getContext(),
                  )}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.map((row) => (
            <Fragment key={row.id}>
              <tr>
                {row.getVisibleCells().map((cell) => (
                  <td
                    key={cell.id}
                    className={
                      cell.column.id === "actions"
                        ? "ds-actions"
                        : cell.column.id === "expand"
                          ? "ds-expand"
                          : ""
                    }
                  >
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
              {expanded[row.index] && (
                <tr>
                  <td colSpan={columns.length + 2}>
                    <RowDetail
                      row={row.original}
                      fields={fields}
                      permissions={permissions}
                      onDetails={() => setDetail(row.original)}
                      onDispatch={canDispatch ? () => dispatch(row.original) : undefined}
                    />
                  </td>
                </tr>
              )}
            </Fragment>
          ))}
        </tbody>
      </table>
      {detail && <Dialog open drawer title={t("common.details")} onOpenChange={open => { if (!open) setDetail(undefined); }}><RowDetail row={detail} fields={fields} permissions={permissions} onDispatch={canDispatch ? () => { dispatch(detail); setDetail(undefined); } : undefined} /></Dialog>}
      {dispatching && <EventDispatch kind={kind} event={dispatching} initialReason={reason} permissions={permissions} onClose={() => setDispatching(undefined)} />}
    </div>
  );
}

function columnWidth(key: string, field?: DataField) {
  // Reserve the full IPv4 value, padding and optional host icon. Long text
  // columns share the remaining space; the table minimum prevents shrinking.
  if (field?.type === "IP") return key === "host_ip" ? 136 : 116;
  if (field?.type === "TIME") return 88;
  const widths: Record<string, number> = {
    severity: 44,
    source_device: 88,
    host_name: 90,
    pname: 60,
    ppname: 64,
    euser: 60,
    data_type: 56,
    confidence: 64,
    reputation: 80,
    intel_source: 88,
  };
  return widths[key];
}
