import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Plus, Shield, Send } from "lucide-react";
import { api } from "../lib/api";
import type { Items } from "../lib/types";
import {
  webhookEvents,
  type Guardrails,
  type ProtectedTarget,
  type Webhook,
  type Delivery,
} from "../lib/governance";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import { DataTable } from "../components/data-table";
import {
  PageHeader,
  Field,
  Input,
  Textarea,
  Loading,
  ErrorNotice,
  ConfirmDialog,
  FormActions,
  useAction,
} from "../components/shared";
import { ChangeStatus } from "./changes";

export function ProtectedPage() {
  const { t } = useTranslation(),
    cache = useQueryClient(),
    state = useAction(),
    [edit, setEdit] = useState<Partial<ProtectedTarget>>(),
    [bulk, setBulk] = useState(false),
    [text, setText] = useState(""),
    [remove, setRemove] = useState<ProtectedTarget>();
  const list = useQuery({
    queryKey: ["protected"],
    queryFn: () => api<Items<ProtectedTarget>>("/protected-targets"),
  });
  const refresh = () => cache.invalidateQueries({ queryKey: ["protected"] });
  return (
    <>
      <PageHeader
        title={t("nav.protected")}
        description={t("governance.protectedHelp")}
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => {
                setBulk(true);
                setEdit({ reason: "" });
                state.clear();
              }}
            >
              {t("governance.import")}
            </Button>
            <Button
              onClick={() => {
                setBulk(false);
                setEdit({ kind: "ip", value: "", reason: "" });
                state.clear();
              }}
            >
              <Plus size={16} />
              {t("governance.newProtection")}
            </Button>
          </>
        }
      />
      <DataTable
        data={list.data?.items ?? []}
        loading={list.isPending}
        error={list.error}
        retry={() => void list.refetch()}
        emptyHelp={t("governance.protectedHelp")}
        columns={[
          {
            accessorKey: "kind",
            header: t("governance.kind"),
            cell: ({ row }) => t("governance." + row.original.kind),
          },
          { accessorKey: "value", header: t("governance.value") },
          {
            accessorKey: "reason",
            header: t("governance.protectionDescription"),
          },
          {
            id: "actions",
            header: t("common.actions"),
            cell: ({ row }) => (
              <div className="actions">
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setBulk(false);
                    setEdit(row.original);
                    state.clear();
                  }}
                >
                  {t("common.edit")}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setRemove(row.original)}
                >
                  {t("common.delete")}
                </Button>
              </div>
            ),
          },
        ]}
      />
      <Dialog
        open={Boolean(edit)}
        onOpenChange={(v) => {
          if (!v) setEdit(undefined);
        }}
        title={t(bulk ? "governance.import" : "governance.newProtection")}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void state.run(async () => {
              if (bulk)
                await api("/protected-targets/import", "POST", {
                  text,
                  reason: edit?.reason,
                });
              else
                await api(
                  "/protected-targets" + (edit?.id ? "/" + edit.id : ""),
                  edit?.id ? "PATCH" : "POST",
                  edit,
                );
              setEdit(undefined);
              setText("");
              await refresh();
            });
          }}
        >
          <ErrorNotice error={state.error} />
          {bulk ? (
            <Field label={t("governance.importHelp")}>
              <Textarea
                required
                value={text}
                onChange={(e) => setText(e.target.value)}
                rows={7}
              />
            </Field>
          ) : (
            <>
              <Field label={t("governance.kind")}>
                <select
                  value={edit?.kind ?? "ip"}
                  onChange={(e) => setEdit({ ...edit, kind: e.target.value })}
                >
                  {["ip", "cidr", "domain"].map((k) => (
                    <option key={k} value={k}>
                      {t("governance." + k)}
                    </option>
                  ))}
                </select>
              </Field>
              <Field label={t("governance.value")}>
                <Input
                  required
                  value={edit?.value ?? ""}
                  onChange={(e) => setEdit({ ...edit, value: e.target.value })}
                />
              </Field>
            </>
          )}
          <Field label={t("governance.protectionDescription")}>
            <Textarea
              required
              minLength={4}
              value={edit?.reason ?? ""}
              onChange={(e) => setEdit({ ...edit, reason: e.target.value })}
            />
          </Field>
          <FormActions
            pending={state.pending}
            cancel={() => setEdit(undefined)}
          />
        </form>
      </Dialog>
      {remove && (
        <ConfirmDialog
          action={t("common.delete")}
          name={remove.value}
          onClose={() => setRemove(undefined)}
          onConfirm={async () => {
            await api("/protected-targets/" + remove.id, "DELETE");
            setRemove(undefined);
            await refresh();
          }}
        />
      )}
    </>
  );
}
export function GuardrailsPage() {
  const { t } = useTranslation(),
    data = useQuery({
      queryKey: ["guardrails"],
      queryFn: () => api<Guardrails>("/settings/guardrails"),
    });
  return (
    <>
      <PageHeader
        title={t("nav.guardrails")}
        description={t("governance.guardrailsHelp")}
      />
      {data.isPending ? (
        <Loading />
      ) : data.error ? (
        <ErrorNotice error={data.error} onRetry={() => void data.refetch()} />
      ) : (
        <GuardrailForm initial={data.data} />
      )}
    </>
  );
}
function GuardrailForm({ initial }: { initial: Guardrails }) {
  const { t } = useTranslation(),
    cache = useQueryClient(),
    state = useAction(),
    [values, setValues] = useState(initial),
    [saved, setSaved] = useState(false);
  const fields = [
    "maxTTLHours",
    "rateLimit",
    "rateWindowSeconds",
    "dispatchRateLimit",
    "dispatchRateWindowSeconds",
    "batchThreshold",
    "approvalsRequired",
    "concurrency",
  ] as const;
  return (
    <form
      className="card governance-panel"
      onSubmit={(e) => {
        e.preventDefault();
        setSaved(false);
        void state.run(async () => {
          await api("/settings/guardrails", "PUT", values);
          setSaved(true);
          await cache.invalidateQueries({ queryKey: ["guardrails"] });
        });
      }}
    >
      <ErrorNotice error={state.error} />
      {saved && <p className="notice notice-success">{t("common.saved")}</p>}
      <div className="section-heading">
        <Shield size={22} />
        <h2>{t("nav.guardrails")}</h2>
      </div>
      <div className="form-grid">
        {fields.map((key) => (
          <Field key={key} label={t("governance." + key)}>
            <Input
              required
              type="number"
              min={1}
              max={key.endsWith("RateLimit") || key === "rateLimit" ? 10000 : key.endsWith("WindowSeconds") ? 86400 : undefined}
              value={values[key]}
              onChange={(e) =>
                setValues({ ...values, [key]: Number(e.target.value) })
              }
            />
          </Field>
        ))}
      </div>
      <p className="muted">{t("governance.dispatchRateHelp")}</p>
      <h3>{t("governance.prefixLimits")}</h3>
      <p className="muted">{t("governance.prefixLimitsHelp")}</p>
      <div className="form-grid">
        {(
          [
            "escalatePrefixV4",
            "rejectPrefixV4",
            "escalatePrefixV6",
            "rejectPrefixV6",
          ] as const
        ).map((key) => (
          <Field key={key} label={t("governance." + key)}>
            <Input
              required
              type="number"
              min={
                key.startsWith("escalate")
                  ? values.guards[
                      key.endsWith("V4") ? "rejectPrefixV4" : "rejectPrefixV6"
                    ]
                  : 0
              }
              max={key.endsWith("V4") ? 32 : 128}
              value={values.guards[key]}
              onChange={(e) =>
                setValues({
                  ...values,
                  guards: { ...values.guards, [key]: Number(e.target.value) },
                })
              }
            />
          </Field>
        ))}
      </div>
      <label className="checkbox-label">
        <input
          type="checkbox"
          checked={values.allowSelfApproval}
          onChange={(e) =>
            setValues({ ...values, allowSelfApproval: e.target.checked })
          }
        />
        {t("governance.allowSelfApproval")}
      </label>
      <p className="notice notice-warning">
        {t("governance.selfApprovalWarning")}
      </p>
      <div className="dialog-actions">
        <Button disabled={state.pending}>{t("common.save")}</Button>
      </div>
    </form>
  );
}
export function WebhooksPage() {
  const { t } = useTranslation(),
    cache = useQueryClient(),
    state = useAction(),
    [edit, setEdit] = useState<Partial<Webhook> & { secret?: string }>(),
    [remove, setRemove] = useState<Webhook>(),
    [history, setHistory] = useState<Webhook>(),
    [queued, setQueued] = useState(false);
  const list = useQuery({
    queryKey: ["webhooks"],
    queryFn: () => api<Items<Webhook>>("/webhooks"),
  });
  const refresh = () => cache.invalidateQueries({ queryKey: ["webhooks"] });
  return (
    <>
      <PageHeader
        title={t("nav.webhooks")}
        description={t("governance.webhooksHelp")}
        actions={
          <Button
            onClick={() => {
              setEdit({
                name: "",
                url: "",
                events: webhookEvents,
                secret: "",
                enabled: true,
              });
              state.clear();
            }}
          >
            <Plus size={16} />
            {t("governance.newWebhook")}
          </Button>
        }
      />
      <ErrorNotice error={edit ? null : state.error} />
      {queued && (
        <p className="notice notice-success">{t("governance.testQueued")}</p>
      )}
      <DataTable
        data={list.data?.items ?? []}
        loading={list.isPending}
        error={list.error}
        retry={() => void list.refetch()}
        emptyHelp={t("governance.webhooksHelp")}
        columns={[
          { accessorKey: "name", header: t("governance.name") },
          {
            accessorKey: "url",
            header: t("governance.url"),
            cell: ({ row }) => (
              <span className="break-all">{row.original.url}</span>
            ),
          },
          {
            accessorKey: "enabled",
            header: t("governance.enabled"),
            cell: ({ row }) => (
              <input
                type="checkbox"
                aria-label={t("governance.enabled")}
                checked={row.original.enabled}
                disabled
              />
            ),
          },
          {
            id: "actions",
            header: t("common.actions"),
            cell: ({ row }) => (
              <div className="actions">
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setEdit({ ...row.original, secret: "" });
                    state.clear();
                  }}
                >
                  {t("common.edit")}
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={state.pending || !row.original.enabled}
                  onClick={() =>
                    void state.run(async () => {
                      await api(
                        "/webhooks/" + row.original.id + "/test",
                        "POST",
                      );
                      await cache.invalidateQueries({
                        queryKey: ["deliveries", row.original.id],
                      });
                      setQueued(true);
                    })
                  }
                >
                  <Send size={14} />
                  {t("governance.test")}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setHistory(row.original)}
                >
                  {t("governance.deliveries")}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setRemove(row.original)}
                >
                  {t("common.delete")}
                </Button>
              </div>
            ),
          },
        ]}
      />
      <Dialog
        open={Boolean(edit)}
        onOpenChange={(v) => {
          if (!v) setEdit(undefined);
        }}
        title={t("governance.newWebhook")}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void state.run(async () => {
              await api(
                "/webhooks" + (edit?.id ? "/" + edit.id : ""),
                edit?.id ? "PATCH" : "POST",
                edit,
              );
              const savedId = edit?.id;
              setEdit(undefined);
              await refresh();
              if (savedId) {
                await cache.invalidateQueries({
                  queryKey: ["deliveries", savedId],
                });
              }
            });
          }}
        >
          <ErrorNotice error={state.error} />
          <Field label={t("governance.name")}>
            <Input
              required
              value={edit?.name ?? ""}
              onChange={(e) => setEdit({ ...edit, name: e.target.value })}
            />
          </Field>
          <Field label={t("governance.url")}>
            <Input
              required
              type="url"
              value={edit?.url ?? ""}
              onChange={(e) => setEdit({ ...edit, url: e.target.value })}
            />
          </Field>
          <Field
            label={t("governance.secret")}
            hint={t("governance.secretHelp")}
          >
            <Input
              type="password"
              autoComplete="new-password"
              required={!edit?.id}
              value={edit?.secret ?? ""}
              onChange={(e) => setEdit({ ...edit, secret: e.target.value })}
            />
          </Field>
          <fieldset className="governance-events">
            <legend>{t("governance.events")}</legend>
            {webhookEvents.map((event) => (
              <label className="checkbox-label" key={event}>
                <input
                  type="checkbox"
                  checked={edit?.events?.includes(event) ?? false}
                  onChange={(e) =>
                    setEdit({
                      ...edit,
                      events: e.target.checked
                        ? [...(edit?.events ?? []), event]
                        : (edit?.events ?? []).filter((v) => v !== event),
                    })
                  }
                />
                {t("governance." + event.replace("change.", ""))}
              </label>
            ))}
          </fieldset>
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={edit?.enabled ?? true}
              onChange={(e) => setEdit({ ...edit, enabled: e.target.checked })}
            />
            {t("governance.enabled")}
          </label>
          <FormActions
            pending={state.pending}
            cancel={() => setEdit(undefined)}
          />
        </form>
      </Dialog>
      {remove && (
        <ConfirmDialog
          action={t("common.delete")}
          name={remove.name}
          onClose={() => setRemove(undefined)}
          onConfirm={async () => {
            await api("/webhooks/" + remove.id, "DELETE");
            setRemove(undefined);
            await refresh();
          }}
        />
      )}
      {history && (
        <Dialog
          open
          onOpenChange={(v) => {
            if (!v) setHistory(undefined);
          }}
          title={t("governance.deliveries")}
        >
          <DeliveryList id={history.id} enabled={history.enabled} />
        </Dialog>
      )}
    </>
  );
}
function DeliveryList({ id, enabled }: { id: number; enabled: boolean }) {
  const { t } = useTranslation(),
    data = useQuery({
      queryKey: ["deliveries", id],
      queryFn: () => api<Items<Delivery>>("/webhooks/" + id + "/deliveries"),
      staleTime: 0,
      refetchInterval: (query) => {
        if (query.state.status === "error" || !enabled) return false;
        const items = query.state.data?.items;
        if (!items) return 2000;
        return items.some(
          (row) => row.status === "pending" || row.status === "delivering",
        )
          ? 2000
          : 10_000;
      },
    });
  return (
    <DataTable
      data={data.data?.items ?? []}
      loading={data.isPending}
      error={data.error}
      retry={() => void data.refetch()}
      columns={[
        { accessorKey: "event", header: t("governance.events") },
        {
          accessorKey: "status",
          header: t("governance.status"),
          cell: ({ row }) => <ChangeStatus status={row.original.status} />,
        },
        { accessorKey: "statusCode", header: t("governance.httpStatus") },
        { accessorKey: "attempts", header: t("governance.attempts") },
        { accessorKey: "lastError", header: t("governance.lastError") },
      ]}
    />
  );
}
