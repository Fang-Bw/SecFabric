import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertTriangle, Plus, RotateCcw } from "lucide-react";
import { api, queryString } from "../lib/api";
import { useMe } from "../lib/auth";
import type { Items, Page } from "../lib/types";
import {
  changeStatuses,
  type Change,
  type ChangeTarget,
  type PlanTarget,
  type StepRecord,
} from "../lib/governance";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import { DataTable, Pagination } from "../components/data-table";
import {
  Badge,
  PageHeader,
  Field,
  Input,
  Textarea,
  Loading,
  ErrorNotice,
  EmptyState,
  useAction,
} from "../components/shared";
import { APIErrorMessage } from "../components/api-error";
import { ResponseIntent } from "../components/response-intent";
import { durationLabel, durationSeconds } from "../lib/duration";
import { localized } from "../lib/resources";
import { LinkedTickets } from "../dispatch/record-details";
import "../dispatch/style.css";
import { JsonViewer, RiskBadge } from "../components/resource-widgets";

export function ChangeStatus({ status }: { status: string }) {
  const { t } = useTranslation();
  return (
    <span className={"badge change-" + status}>
      {t("governance." + status, { defaultValue: status })}
    </span>
  );
}
function IrreversibleNotice({ reason, effect }: { reason: Record<string, string>; effect?: string }) {
  const { t, i18n } = useTranslation();
  return (
    <div className="notice notice-warning">
      <strong>{t(effect === "collaboration" ? "governance.collaborationIrreversible" : "support.irreversible")}</strong>
      <p>{reason[i18n.language.startsWith("zh") ? "zh" : "en"]}</p>
    </div>
  );
}
export function PlanView({ plan, effect }: { plan: PlanTarget[]; effect?: string }) {
  const { t } = useTranslation();
  return (
    <div className="governance-plans">
      {plan.map((target) => (
        <article className="card governance-target" key={target.deviceId}>
          <div className="section-heading">
            <h3>{target.deviceName}</h3>
            <RiskBadge risk={target.risk} />
            <ChangeStatus status={target.status} />
          </div>
          {target.irreversible && <IrreversibleNotice reason={target.irreversible} effect={effect} />}
          {target.excluded ? (
            <p className="notice notice-warning">
              {t("governance." + target.excluded)}
            </p>
          ) : (
            <>
              <ol className="plan-steps">
                {target.steps?.map((s) => (
                  <li key={s.id}>
                    <code>{s.id}</code>
                    <span>{s.operation}</span>
                  </li>
                ))}
              </ol>
              <details>
                <summary>{t("governance.before")}</summary>
                <JsonViewer value={target.before} />
              </details>
            </>
          )}
          {target.errorCode && (
            <div className="notice notice-error">
              <APIErrorMessage
                error={{ code: target.errorCode, message: target.message }}
              />
            </div>
          )}
        </article>
      ))}
    </div>
  );
}
export function ChangeTable({
  rows,
  hideToolbar = false,
}: {
  rows: Change[];
  hideToolbar?: boolean;
}) {
  const { t, i18n } = useTranslation();
  return (
    <DataTable
      data={rows}
      hideToolbar={hideToolbar}
      emptyTitle={t("governance.noChanges")}
      emptyHelp={t("governance.noChangesHelp")}
      columns={[
        {
          accessorKey: "id",
          header: t("common.details"),
          cell: ({ row }) => (
            <Link className="text-link" to={"/changes/" + row.original.id}>
              #{row.original.id}
            </Link>
          ),
          enableHiding: false,
        },
        {
          accessorKey: "status",
          header: t("governance.status"),
          cell: ({ row }) => <ChangeStatus status={row.original.status} />,
        },
        {
          accessorKey: "risk",
          header: t("governance.risk"),
          cell: ({ row }) => <RiskBadge risk={row.original.risk} />,
        },
        { accessorKey: "capability", header: t("governance.capability") },
        { accessorKey: "requesterName", header: t("governance.requester") },
        {
          accessorKey: "expireAt",
          header: t("governance.expiry"),
          cell: ({ row }) => (
            <span>
              {row.original.expireAt
                ? new Date(row.original.expireAt).toLocaleString(i18n.language)
                : t("common.noData")}
            </span>
          ),
        },
        {
          accessorKey: "drift",
          header: t("governance.drift"),
          cell: ({ row }) =>
            row.original.drift ? (
              <Badge tone="warning">
                <AlertTriangle size={14} />
                {t("governance.drift")}
              </Badge>
            ) : (
              t("common.noData")
            ),
        },
      ]}
    />
  );
}
export function ChangesPage() {
  const { t } = useTranslation(),
    me = useMe(),
    [status, setStatus] = useState(""),
    [risk, setRisk] = useState(""),
    [drift, setDrift] = useState(false),
    [capability, setCapability] = useState(""),
    [requester, setRequester] = useState(""),
    [page, setPage] = useState(1),
    [pageSize, setPageSize] = useState(20);
  const list = useQuery({
    queryKey: [
      "changes",
      status,
      risk,
      drift,
      capability,
      requester,
      page,
      pageSize,
    ],
    queryFn: () =>
      api<Page<Change>>(
        "/changes" +
          queryString({
            status,
            risk,
            drift: drift ? "true" : "",
            capability,
            requester,
            page,
            pageSize,
          }),
      ),
    refetchInterval: 5000,
  });
  return (
    <>
      <PageHeader
        title={t("nav.changes")}
        description={t("governance.changesHelp")}
        actions={
          me.permissions.includes("change:create") && (
            <Button asChild>
              <Link to="/response">
                <Plus size={16} />
                {t("nav.response")}
              </Link>
            </Button>
          )
        }
      />
      <div className="card filter-card governance-filters">
        <Field label={t("governance.status")}>
          <select
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setPage(1);
            }}
          >
            <option value="">{t("resource.all")}</option>
            {changeStatuses.map((v) => (
              <option key={v} value={v}>
                {t("governance." + v)}
              </option>
            ))}
          </select>
        </Field>
        <Field label={t("governance.risk")}>
          <select
            value={risk}
            onChange={(e) => {
              setRisk(e.target.value);
              setPage(1);
            }}
          >
            <option value="">{t("resource.all")}</option>
            <option>L1</option>
            <option>L2</option>
          </select>
        </Field>
        <Field label={t("governance.capability")}>
          <Input
            value={capability}
            onChange={(e) => {
              setCapability(e.target.value);
              setPage(1);
            }}
          />
        </Field>
        <Field label={t("governance.requester")}>
          <Input
            value={requester}
            onChange={(e) => {
              setRequester(e.target.value);
              setPage(1);
            }}
          />
        </Field>
        <label className="checkbox-label">
          <input
            type="checkbox"
            checked={drift}
            onChange={(e) => {
              setDrift(e.target.checked);
              setPage(1);
            }}
          />
          {t("governance.driftOnly")}
        </label>
      </div>
      <ErrorNotice error={list.error} onRetry={() => void list.refetch()} />
      {list.isPending ? (
        <Loading />
      ) : (
        list.data && (
          <>
            <ChangeTable rows={list.data.items} />
            <Pagination
              page={page}
              total={list.data.total}
              pageSize={pageSize}
              setPage={setPage}
              setPageSize={setPageSize}
            />
          </>
        )
      )}
    </>
  );
}
export function ApprovalsPage() {
  const { t } = useTranslation(),
    list = useQuery({
      queryKey: ["approvals"],
      queryFn: () => api<Items<Change>>("/approvals?status=pending"),
      refetchInterval: 5000,
    });
  return (
    <>
      <PageHeader
        title={t("nav.approvals")}
        description={t("governance.approvalsHelp")}
      />
      <ErrorNotice error={list.error} onRetry={() => void list.refetch()} />
      {list.isPending ? (
        <Loading />
      ) : list.data?.items.length ? (
        <ChangeTable rows={list.data.items} />
      ) : (
        <EmptyState
          title={t("governance.noApprovals")}
          description={t("governance.approvalsHelp")}
        />
      )}
    </>
  );
}
function StepTable({ rows }: { rows: StepRecord[] }) {
  const { t } = useTranslation();
  return (
    <div className="table-scroll">
      <table>
        <thead>
          <tr>
            <th>{t("governance.steps")}</th>
            <th>{t("governance.status")}</th>
            <th>{t("governance.duration")}</th>
            <th>{t("governance.resultSummary")}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((s, i) => (
            <tr key={i}>
              <td>
                <code>{s.operation}</code>
                <p className="hint">
                  {s.id ||
                    t("governance." + s.phase, { defaultValue: s.phase })}
                </p>
              </td>
              <td>
                <ChangeStatus status={s.status} />
                {s.errorCode && (
                  <APIErrorMessage error={{ code: s.errorCode }} />
                )}
              </td>
              <td>
                {Math.max(
                  0,
                  new Date(s.finishedAt).getTime() -
                    new Date(s.startedAt).getTime(),
                )}{" "}
                ms
              </td>
              <td>
                <ResultSummary value={s.result} />
                <details className="step-raw">
                  <summary>{t("governance.rawResult")}</summary>
                  <JsonViewer value={s.result} />
                </details>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
function ResultSummary({ value }: { value: unknown }) {
  const { t } = useTranslation();
  if (!value || typeof value !== "object")
    return <span>{t("common.noData")}</span>;
  const result = value as Record<string, unknown>;
  if (Array.isArray(result.items) && result.items.length > 0)
    return (
      <span>{t("governance.itemCount", { count: result.items.length })}</span>
    );
  const data = result.data;
  if (Array.isArray(data))
    return <span>{t("governance.itemCount", { count: data.length })}</span>;
  if (data == null && Array.isArray(result.items))
    return <span>{t("governance.itemCount", { count: 0 })}</span>;
  if (!data || typeof data !== "object")
    return <span>{String(data ?? t("common.noData")).slice(0, 120)}</span>;
  const fields = Object.entries(data)
    .filter(([, field]) => field !== null && field !== "")
    .slice(0, 3)
    .map(
      ([key, field]) =>
        `${key}: ${Array.isArray(field) ? t("governance.itemCount", { count: field.length }) : typeof field === "object" && field !== null ? "…" : String(field).slice(0, 80)}`,
    );
  return (
    <span className="step-result-summary">
      {fields.join(" · ") || t("common.noData")}
    </span>
  );
}
function attention(target: ChangeTarget) {
  if (target.drift) return 2;
  return target.errorCode ||
    ["failed", "precheck_failed", "rollback_failed", "unknown"].includes(
      target.status,
    )
    ? 1
    : 0;
}
function phaseStatus(target: ChangeTarget, phase: string) {
  const steps =
    (phase === "rollback" ? target.rollbackSteps : target.steps)?.filter(
      (s) => s.phase === phase,
    ) ?? [];
  if (!steps.length) return "notRun";
  if (phase === "rollback" && target.status === "rolled_back") {
    return steps.every((step) => step.status === "skipped") ? "skipped" : "succeeded";
  }
  return (
    steps.find((s) => ["failed", "unknown"].includes(s.status))?.status ??
    (steps.every((s) => s.status === "skipped")
      ? "skipped"
      : steps.at(-1)!.status)
  );
}
function skippedConditions(target: ChangeTarget, plan: PlanTarget[]) {
  const saved = plan.find((item) => item.deviceId === target.deviceId);
  return (target.steps ?? [])
    .filter((step) => step.phase === "apply" && step.status === "skipped")
    .map((step) => saved?.steps.find((item) => item.id === step.id && item.operation === step.operation)?.skipIf)
    .filter((condition): condition is string => Boolean(condition));
}
function SkipExplanation({ conditions, blocked }: { conditions: string[]; blocked: boolean }) {
  const { t } = useTranslation();
  const reason = conditions.length === 0
    ? "governance.skippedUnknown"
    : blocked ? "governance.skippedBlocked" : "governance.skippedCondition";
  return (
    <div className="skip-explanation">
      <p>{t(reason)}</p>
      {conditions.map((condition, index) => (
        <details key={index}>
          <summary>{t("governance.skipCondition")}</summary>
          <code>{condition}</code>
        </details>
      ))}
    </div>
  );
}
function DeviceSummary({ targets, change }: { targets: ChangeTarget[]; change: Change }) {
  const { t } = useTranslation();
  const skipped = targets.filter((target) => phaseStatus(target, "apply") === "skipped");
  const block = ["network.block_ip", "network.block_domain"].includes(change.capability);
  const hasConditions = skipped.every((target) => skippedConditions(target, change.plan).length > 0);
  return (
    <section className="card governance-panel">
      <h2>{t("governance.deviceSummary")}</h2>
      {skipped.length > 0 && <p className="notice">{t(block && hasConditions ? "governance.skippedBlockedSummary" : "governance.skippedSummary", { count: skipped.length })}</p>}
      <div className="table-scroll">
        <table aria-label={t("governance.deviceSummary")}>
          <thead>
            <tr>
              {[
                "device",
                "applyPhase",
                "verifyPhase",
                "rollbackPhase",
                "drift",
                "errorCode",
              ].map((key) => (
                <th key={key}>{t("governance." + key)}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {targets.map((target) => (
              <tr
                key={target.id}
                className={attention(target) ? "device-attention" : ""}
              >
                <td>
                  <a className="text-link" href={"#device-" + target.id}>
                    <strong>{target.deviceName}</strong>
                  </a>
                </td>
                {["apply", "verify", "rollback"].map((phase) => (
                  <td key={phase}>
                    <ChangeStatus status={phaseStatus(target, phase)} />
                    {phase === "apply" && phaseStatus(target, phase) === "skipped" && (
                      <SkipExplanation conditions={skippedConditions(target, change.plan)} blocked={block} />
                    )}
                  </td>
                ))}
                <td>
                  {target.drift ? (
                    <Badge tone="warning">
                      <AlertTriangle size={14} />
                      {t("governance.drift")}
                    </Badge>
                  ) : (
                    "—"
                  )}
                </td>
                <td>
                  {target.errorCode ? (
                    <APIErrorMessage error={{ code: target.errorCode }} />
                  ) : (
                    "—"
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
function CreatedTickets({ targets }: { targets: ChangeTarget[] }) {
  const { t } = useTranslation();
  const tickets = targets.filter(
    (target) => typeof target.output?.number === "string" && target.output.number,
  );
  if (!tickets.length) return null;
  return (
    <section className="card governance-panel">
      <h2>{t("governance.createdTickets")}</h2>
      <dl className="detail-grid">
        {tickets.map((target) => (
          <div key={target.id}>
            <dt>{target.deviceName}</dt>
            <dd><strong>{String(target.output!.number)}</strong></dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
const alwaysTerminalChangeStatuses = new Set([
  "failed",
  "rejected",
  "canceled",
  "rolled_back",
  "rollback_failed",
]);

function isTerminalChange(change: Change | undefined): boolean {
  if (!change) return false;
  if (alwaysTerminalChangeStatuses.has(change.status)) return true;
  return (
    (change.status === "succeeded" || change.status === "partially_failed") &&
    !change.expireAt
  );
}

export function ChangePage() {
  const { id } = useParams(),
    { t, i18n } = useTranslation(),
    me = useMe(),
    cache = useQueryClient(),
    navigate = useNavigate(),
    action = useAction(),
    [decision, setDecision] = useState(""),
    [comment, setComment] = useState(""),
    [confirmation, setConfirmation] = useState("");
  const canRead = me.permissions.includes("change:read");
  const data = useQuery<Change | Items<Change>>({
    queryKey: canRead ? ["change", id] : ["approvals"],
    queryFn: () =>
      canRead
        ? api<Change>("/changes/" + id)
        : api<Items<Change>>("/approvals?status=pending"),
    refetchInterval: (query) => {
      if (query.state.status === "error") return false;
      if (!canRead) return 2000;
      const current = query.state.data as Change | undefined;
      if (isTerminalChange(current)) return false;
      return 2000;
    },
  });
  if (data.isPending) return <Loading />;
  if (data.error)
    return (
      <ErrorNotice error={data.error} onRetry={() => void data.refetch()} />
    );
  const c = canRead
    ? (data.data as Change)
    : (data.data as Items<Change>).items.find(
        (change) => String(change.id) === id,
      );
  if (!c)
    return (
      <>
        <PageHeader title={t("tabs.pending")} />
        <EmptyState
          title={t("governance.approvalUnavailable")}
          description={t("governance.approvalUnavailableHelp")}
        >
          <Button asChild variant="outline">
            <Link to="/changes?tab=pending">
              {t("governance.backToPending")}
            </Link>
          </Button>
        </EmptyState>
      </>
    );
  const collaboration = c.effect === "collaboration",
    rollbackCompletedAt = c.timeline
      .filter((event) => event.status === "rolled_back")
      .at(-1)?.at,
    sortedTargets = [...c.targets].sort((a, b) => attention(b) - attention(a)),
    canApprove = me.permissions.includes("change:approve") && c.canApprove,
    canRollback = me.permissions.includes("change:rollback") && !c.plan.some((target) => !target.excluded && target.irreversible),
    isRollback = ["rollback", "retry-rollback"].includes(decision),
    needsID = isRollback && c.risk === "L2";
  const open = (value: string) => {
    setDecision(value);
    setComment("");
    setConfirmation("");
    action.clear();
  };
  const decisionLabel =
    decision === "retry-rollback" ? "retryRollback" : decision;
  return (
    <>
      <PageHeader
        title={t("governance.changeTitle", { id: c.id })}
        description={c.capabilityTitle ? `${localized(c.capabilityTitle, i18n.language, c.capability)} (${c.capability})` : c.capability}
        actions={
          <>
            <RiskBadge risk={c.risk} />
            <ChangeStatus status={c.status} />
            {canRollback &&
              ["succeeded", "partially_failed"].includes(c.status) && (
                <Button variant="outline" onClick={() => open("rollback")}>
                  <RotateCcw size={16} />
                  {t("governance.rollback")}
                </Button>
              )}
            {canRollback && c.status === "rollback_failed" && (
              <Button
                variant="destructive"
                onClick={() => open("retry-rollback")}
              >
                {t("governance.retryRollback")}
              </Button>
            )}
          </>
        }
      />
      {c.plan.filter((target) => !target.excluded && target.irreversible).map((target) => <IrreversibleNotice key={target.deviceId} reason={target.irreversible!} effect={c.effect} />)}
      {c.status === "pending_approval" && (
        <section className="card governance-panel">
          <ResponseIntent plan={c} />
        </section>
      )}
      {c.drift && (
        <p className="notice notice-error">
          <AlertTriangle size={19} />
          {t("governance.driftHelp")}
        </p>
      )}
      {c.capability === "ticket.create" && <CreatedTickets targets={sortedTargets} />}
      {c.targets.length > 0 && <DeviceSummary targets={sortedTargets} change={c} />}
      {me.permissions.includes("dispatch:read") && <LinkedTickets changeId={c.id} collaboration={collaboration} />}
      <section className="card governance-panel">
        <div className="governance-summary">
          <div>
            <span className="muted">{t("governance.requester")}</span>
            <strong>{c.requesterName}</strong>
          </div>
          <div>
            <span className="muted">{t("governance.reason")}</span>
            <strong>{c.reason}</strong>
          </div>
          {!collaboration && <div>
            <span className="muted">{t("governance.expiry")}</span>
            <strong>
              {c.expireAt
                ? new Date(c.expireAt).toLocaleString(i18n.language)
                : t("common.noData")}
              {c.status === "rolled_back" &&
                c.expireAt &&
                rollbackCompletedAt &&
                new Date(rollbackCompletedAt).getTime() <
                  new Date(c.expireAt).getTime() && (
                  <span className="badge">
                    {t("governance.rolledBackEarly")}
                  </span>
                )}
            </strong>
          </div>}
        </div>
        {collaboration && c.status !== "pending_approval" && (
          <p className="hint">{t("governance.collaborationSafeguards")}</p>
        )}
        <h3>{t("governance.parameters")}</h3>
        <dl className="detail-grid">
          {Object.entries(c.input).filter(([key]) => key !== "reason" && (!collaboration || key !== "ttl")).map(([key, value]) => (
            <div key={key}>
              <dt>{key === "ttl" ? t("governance.ttl") : key}</dt>
              <dd>
                {key === "ttl" && typeof value === "string" ? (
                  <span title={value}>
                    {durationLabel(durationSeconds(value), t)}
                  </span>
                ) : typeof value === "object" ? (
                  JSON.stringify(value)
                ) : (
                  String(value)
                )}
              </dd>
            </div>
          ))}
        </dl>
        <details>
          <summary>{t("resource.raw")}</summary>
          <JsonViewer value={Object.fromEntries(Object.entries(c.input).filter(([key]) => key !== "reason"))} />
        </details>
        <div className="actions">
          {c.status === "pending_approval" && canApprove && (
            <>
              <Button onClick={() => open("approve")}>
                {t("governance.approve")}
              </Button>
              <Button variant="destructive" onClick={() => open("reject")}>
                {t("governance.reject")}
              </Button>
            </>
          )}
          {c.status === "pending_approval" &&
            c.requesterUserId === me.user.id &&
            !c.canApprove &&
            !c.approvals.some((v) => v.approverId === me.user.id) && (
              <p className="hint">{t("governance.selfDenied")}</p>
            )}
          {c.status === "pending_approval" &&
            (me.permissions.includes("change:approve") ||
              c.requesterUserId === me.user.id) && (
              <Button variant="outline" onClick={() => open("cancel")}>
                {t("governance.cancel")}
              </Button>
            )}
        </div>
      </section>
      {!!c.rollbacks?.length && (
        <section className="card governance-panel">
          <h2>{t("governance.rollbackHistory")}</h2>
          {c.rollbacks.map((record, index) => (
            <article key={index} className="rollback-record">
              <span>
                {t("governance.rollbackActor")}:{" "}
                <strong>
                  {record.actorKind === "system"
                    ? t("governance.systemActor")
                    : record.actorName}
                </strong>
              </span>
              <time dateTime={record.at}>
                {new Date(record.at).toLocaleString(i18n.language)}
              </time>
              <span>
                {t("governance.rollbackReason")}:{" "}
                <strong>
                  {record.actorKind === "system" &&
                  record.reason === "automatic_recovery"
                    ? t("governance.automaticRecovery")
                    : record.reason}
                </strong>
              </span>
            </article>
          ))}
        </section>
      )}
      <section className="card governance-panel">
        <h2>{t("governance.timeline")}</h2>
        <ol className="change-timeline">
          {c.timeline.map((event, i) => (
            <li key={i}>
              <ChangeStatus status={event.status} />
              <time>{new Date(event.at).toLocaleString(i18n.language)}</time>
            </li>
          ))}
        </ol>
      </section>
      <details className="card governance-panel">
        <summary>{t("governance.plan")}</summary>
        <PlanView plan={c.plan} effect={c.effect} />
      </details>
      {sortedTargets.map((target) => (
        <details
          className={
            "card governance-panel device-detail" +
            (attention(target) ? " device-attention" : "")
          }
          key={target.id}
          id={"device-" + target.id}
          open={attention(target) > 0}
        >
          <summary>
            <strong>{target.deviceName}</strong>
            <ChangeStatus status={target.status} />
            {target.drift && (
              <Badge tone="warning">{t("governance.drift")}</Badge>
            )}
          </summary>
          {target.errorCode && (
            <div className="notice notice-error">
              <APIErrorMessage error={{ code: target.errorCode }} />
            </div>
          )}
          <div className="governance-snapshots">
            <details>
              <summary>{t("governance.before")}</summary>
              <JsonViewer value={target.before} />
            </details>
            <details>
              <summary>{t("governance.after")}</summary>
              <JsonViewer value={target.after} />
            </details>
          </div>
          <StepTable rows={target.steps ?? []} />
          {target.rollbackSteps?.length > 0 && (
            <>
              <h3>{t("governance.rollbackSteps")}</h3>
              <StepTable rows={target.rollbackSteps} />
            </>
          )}
        </details>
      ))}
      {c.approvals.length > 0 && (
        <section className="card governance-panel">
          <h2>{t("nav.approvals")}</h2>
          {c.approvals.map((a) => (
            <p key={a.approverId}>
              <Badge>{t("governance." + a.decision)}</Badge> {a.approverName || t("dispatch.unknownApprover")} ·{" "}
              {a.comment}
            </p>
          ))}
        </section>
      )}
      <Dialog
        open={Boolean(decision)}
        onOpenChange={(value) => {
          if (!value) setDecision("");
        }}
        title={t("governance." + decisionLabel)}
      >
        <ErrorNotice error={action.error} />
        {isRollback && <p className="muted">{t("governance.rollbackHelp")}</p>}
        <Field
          label={t(
            isRollback ? "governance.rollbackReason" : "governance.comment",
          )}
        >
          <Textarea
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
        </Field>
        {needsID && (
          <Field label={t("governance.confirmID", { id: c.id })}>
            <Input
              value={confirmation}
              onChange={(e) => setConfirmation(e.target.value)}
            />
          </Field>
        )}
        <div className="dialog-actions">
          <Button variant="outline" onClick={() => setDecision("")}>
            {t("common.cancel")}
          </Button>
          <Button
            variant={decision === "approve" ? "default" : "destructive"}
            disabled={
              action.pending ||
              (isRollback
                ? comment.trim().length < 4
                : comment.trim() === "") ||
              (needsID && confirmation !== String(c.id))
            }
            onClick={() =>
              void action.run(async () => {
                await api(
                  "/changes/" + c.id + "/" + decision,
                  "POST",
                  isRollback ? { reason: comment } : { comment },
                );
                setDecision("");
                if (!canRead)
                  navigate("/changes?tab=pending", { replace: true });
                await cache.invalidateQueries({ queryKey: ["change", id] });
                await cache.invalidateQueries({ queryKey: ["changes"] });
                await cache.invalidateQueries({ queryKey: ["approvals"] });
              })
            }
          >
            {t("common.confirm")}
          </Button>
        </div>
      </Dialog>
    </>
  );
}
