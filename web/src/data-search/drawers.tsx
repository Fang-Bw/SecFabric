import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../lib/api";
import { localized } from "../lib/resources";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import {
  ErrorNotice,
  EmptyState,
  Field,
  Input,
  Loading,
  useAction,
} from "../components/shared";
import { downloadExport } from "./api";
import { BasisNotice, SessionError } from "./results";
import type {
  Basis,
  DataKind,
  DataField,
  HistoryEntry,
  SavedQuery,
  SearchSpec,
} from "./types";

export function SaveQuery({
  spec,
  name,
  query,
  onClose,
  onSaved,
}: {
  spec: SearchSpec;
  name: string;
  query?: SavedQuery;
  onClose: () => void;
  onSaved: () => void;
}) {
  const { t } = useTranslation(),
    [title, setTitle] = useState(query?.name ?? name),
    [shared, setShared] = useState(query?.shared ?? false),
    action = useAction(),
    cache = useQueryClient();
  return (
    <Dialog
      open
      title={t("data.save")}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void action.run(async () => {
            await api(
              query ? "/data/queries/" + query.id : "/data/queries",
              query ? "PATCH" : "POST",
              { name: title, shared, spec },
            );
            await cache.invalidateQueries({ queryKey: ["data-queries"] });
            onSaved();
            onClose();
          });
        }}
      >
        <Field label={t("data.name")}>
          <Input
            required
            maxLength={200}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
        </Field>
        <label className="checkbox-label">
          <input
            type="checkbox"
            checked={shared}
            onChange={(e) => setShared(e.target.checked)}
          />
          {t("data.shared")}
        </label>
        <p className="hint">{t(shared ? "data.shared" : "data.personal")}</p>
        <ErrorNotice error={action.error} />
        <div className="dialog-actions">
          <Button variant="outline" type="button" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button type="submit" disabled={action.pending || !title.trim()}>
            {t("common.save")}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
export function QueryLibrary({
  mode,
  userId,
  onRestore,
  onClose,
  nameFor,
}: {
  mode: "saved" | "history";
  userId: number;
  onRestore: (spec: SearchSpec, name?: string) => void;
  onClose: () => void;
  nameFor: (spec: SearchSpec) => string;
}) {
  const { t, i18n } = useTranslation(),
    action = useAction(),
    cache = useQueryClient(),
    [editing, setEditing] = useState<SavedQuery>(),
    query = useQuery({
      queryKey: [mode === "saved" ? "data-queries" : "data-history"],
      queryFn: () =>
        api<{ items: (SavedQuery | HistoryEntry)[] }>(
          "/data/" + (mode === "saved" ? "queries" : "history"),
        ),
    });
  return (
    <Dialog
      open
      drawer
      title={t("data." + mode)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <ErrorNotice error={action.error} />
      {query.isPending && <Loading />}
      {query.error && (
        <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
      )}
      <div className="ds-library">
        {query.data?.items.map((item) => {
          const saved = "ownerId" in item ? item : undefined;
          return (
            <article key={item.id}>
              <h3>{saved?.name ?? nameFor(item.spec)}</h3>
              <p className="hint">
                {new Date(item.createdAt).toLocaleString(i18n.language)}
              </p>
              {saved && (
                <p className="hint">
                  {t(
                    saved.ownerId !== userId
                      ? "data.readonly"
                      : saved.shared
                        ? "data.shared"
                        : "data.personal",
                  )}
                </p>
              )}
              <div className="ds-toolbar">
                <Button
                  size="sm"
                  onClick={() => {
                    onRestore(item.spec, saved?.name);
                    onClose();
                  }}
                >
                  {t("data.restore")}
                </Button>
                {saved?.ownerId === userId && (
                  <>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => setEditing(saved)}
                    >
                      {t("common.edit")}
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      disabled={action.pending}
                      onClick={() =>
                        void action.run(async () => {
                          await api("/data/queries/" + saved.id, "DELETE");
                          await cache.invalidateQueries({
                            queryKey: ["data-queries"],
                          });
                        })
                      }
                    >
                      {t("common.delete")}
                    </Button>
                  </>
                )}
              </div>
            </article>
          );
        })}
      </div>
      {query.data && !query.data.items.length && (
        <EmptyState description={t("data.emptyHelp")} />
      )}
      {editing && (
        <SaveQuery
          query={editing}
          spec={editing.spec}
          name={editing.name}
          onClose={() => setEditing(undefined)}
          onSaved={() => {}}
        />
      )}
    </Dialog>
  );
}
export function Reference({
  kind,
  kinds = [kind],
  mode,
  onClose,
}: {
  kind: DataKind;
  kinds?: DataKind[];
  mode: "fieldsHelp" | "syntaxHelp";
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation(),
    [search, setSearch] = useState("");
  const fields = kind.fields.filter((f) =>
    (f.key + " " + localized(f.title, i18n.language))
      .toLowerCase()
      .includes(search.toLowerCase()),
  );
  const operators = Object.entries(
    Object.fromEntries(
      kinds.flatMap((k) => k.fields).map((f) => [f.type, f.operators]),
    ),
  );
  return (
    <Dialog
      open
      drawer
      title={t("data." + mode)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      {mode === "syntaxHelp" ? (
        <>
          <p>{t("data.syntax")}</p>
          <pre className="ds-json">
            {
              'host_ip=10.20.0.10\npname="a b"\nseverity>=3\npname IN (curl, wget)\nhost_ip=10.0.0.0/8\npname=ngin*\npname!=curl'
            }
          </pre>
          <p className="notice notice-warning">{t("data.syntaxSPL")}</p>
          {operators.map(([type, ops]) => (
            <section className="ds-reference" key={type}>
              <h3>{type}</h3>
              {type !== "JSON" && (
                <pre className="ds-json">
                  {
                    (
                      {
                        STRING: 'pname="curl"',
                        NUMBER: "severity>=3",
                        INT: "rule_seq>=10",
                        IP: "host_ip=10.0.0.0/8",
                        TIME: 'event_time>="2026-10-06T08:00:00Z"',
                        BOOL: "exploitable=true",
                        ARRAY: '{"field":"tags","op":"array_has","value":"c2"}',
                      } as Record<string, string>
                    )[type]
                  }
                </pre>
              )}
              {type === "ARRAY" && (
                <p className="hint">{t("data.nonTextHint")}</p>
              )}
              {!ops.length && <p className="muted">{t("common.none")}</p>}
              {ops.map((op) => (
                <span className="ds-tag" key={op}>
                  {op} · {t("data.op." + op)}
                </span>
              ))}
            </section>
          ))}
        </>
      ) : (
        <>
          <h3>{localized(kind.title, i18n.language)}</h3>
          <Input
            placeholder={t("data.fieldSearch")}
            aria-label={t("data.fieldSearch")}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          {fields.map((field) => (
            <section className="ds-reference" key={field.key}>
              <h3>
                <code>{field.key}</code> ·{" "}
                {localized(field.title, i18n.language)}
              </h3>
              <p>
                {t("data.type")}: {field.type} · {field.tier}
              </p>
              <p>
                {t("data.operators")}:{" "}
                {field.operators
                  .map((op) => `${op} (${t("data.op." + op)})`)
                  .join(", ") || "—"}
              </p>
              {field.enum && (
                <p>
                  {t("data.enum")}:{" "}
                  {field.enum
                    .map(
                      (e) =>
                        `${String(e.value)} (${localized(e.title, i18n.language)})`,
                    )
                    .join(", ")}
                </p>
              )}
              <p>{localized(field.description, i18n.language, "—")}</p>
            </section>
          ))}
        </>
      )}
    </Dialog>
  );
}
export function ExportDialog({
  id,
  columns,
  fields,
  basis,
  onClose,
  onRetry,
}: {
  id: string;
  columns: string[];
  fields: DataField[];
  basis: Basis;
  onClose: () => void;
  onRetry: () => void;
}) {
  const { t, i18n } = useTranslation(),
    action = useAction(),
    [notice, setNotice] = useState("");
  async function download(format: "csv" | "json") {
    const result = await downloadExport(id, format, columns),
      url = URL.createObjectURL(result.blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = result.filename;
    anchor.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    setNotice(
      t(result.rows === undefined ? "data.exportComplete" : "data.exportDone", {
        count: result.rows,
        state: t(result.truncated ? "data.truncated" : "data.notTruncated"),
      }),
    );
  }
  return (
    <Dialog
      open
      title={t("data.export")}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <p>{t("data.exportHelp")}</p>
      <p className="hint">{t("data.exportLimit", { count: basis.matched })}</p>
      <BasisNotice basis={basis} />
      <p className="hint">
        {columns.map((key, index) => (
          <span key={key}>
            {index > 0 && ", "}
            <span title={key}>
              {localized(
                fields.find((field) => field.key === key)?.title,
                i18n.language,
                key,
              )}
            </span>
          </span>
        ))}
      </p>
      <SessionError error={action.error} onRetry={onRetry} />
      {notice && (
        <p role="status" className="notice notice-success">
          {notice}
        </p>
      )}
      <div className="dialog-actions">
        {(["csv", "json"] as const).map((format) => (
          <Button
            key={format}
            disabled={action.pending}
            onClick={() => void action.run(() => download(format))}
          >
            {format.toUpperCase()}
          </Button>
        ))}
      </div>
    </Dialog>
  );
}
