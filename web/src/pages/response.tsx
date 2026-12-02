import { useState } from "react";
import { useNavigate, useSearchParams, useLocation } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import { ShieldCheck, ArrowRight, Check, Info } from "lucide-react";
import { api, ApiError } from "../lib/api";
import { useMe } from "../lib/auth";
import type { Items } from "../lib/types";
import type { Change } from "../lib/governance";
import {
  localized,
  schemaDefaults,
  type Capability,
  type Device,
  type JsonObject,
} from "../lib/resources";
import { Button } from "../components/ui/button";
import {
  PageHeader,
  Field,
  Input,
  Textarea,
  Loading,
  ErrorNotice,
  EmptyState,
  useAction,
} from "../components/shared";
import { LabelSelector, RiskBadge } from "../components/resource-widgets";
import { SchemaFields, validateSchema } from "../components/schema-form";
import { PlanView } from "./changes";
import { DeviceSelector } from "../components/device-selector";
import { ResponseIntent } from "../components/response-intent";

export function ResponsePage() {
  const { t, i18n } = useTranslation(),
    navigate = useNavigate(),
    me = useMe(),
    action = useAction(),
    [searchParams] = useSearchParams(),
    location = useLocation();
  const candidate = location.state?.dataSearch;
  const prefill =
    candidate &&
    candidate.capability ===
      (searchParams.get("capability") ?? "network.block_ip") &&
    typeof candidate.input === "object" &&
    !Array.isArray(candidate.input)
      ? candidate
      : undefined;
  const [step, setStep] = useState(0),
    [cap, setCap] = useState(
      searchParams.get("capability") ?? "network.block_ip",
    ),
    [labels, setLabels] = useState<Record<string, string>>({}),
    [ids, setIDs] = useState<number[]>([]),
    [selectionAttempted, setSelectionAttempted] = useState(false),
    [input, setInput] = useState<JsonObject>(prefill?.input ?? {}),
    [reason, setReason] = useState(
      typeof prefill?.reason === "string" ? prefill.reason : "",
    ),
    [ttl, setTTL] = useState("24h"),
    [allowInternal, setInternal] = useState(false),
    [errors, setErrors] = useState<Record<string, string>>({}),
    [plan, setPlan] = useState<Change>();
  const capabilities = useQuery({
      queryKey: ["change-capabilities"],
      queryFn: () => api<Items<Capability>>("/changes/capabilities"),
    }),
    devices = useQuery({
      queryKey: ["change-devices"],
      queryFn: () => api<Items<Device>>("/changes/devices"),
    });
  if (capabilities.isPending || devices.isPending) return <Loading />;
  if (capabilities.error || devices.error)
    return (
      <ErrorNotice
        error={capabilities.error ?? devices.error}
        onRetry={() => {
          void capabilities.refetch();
          void devices.refetch();
        }}
      />
    );
  const definitions = capabilities.data.items.filter(
      (c) => c.kind === "mutation",
    ),
    definition = definitions.find((c) => c.id === cap) ?? definitions[0];
  if (!definition)
    return (
      <>
        <PageHeader title={t("governance.responseTitle")} />
        <EmptyState
          title={t("governance.noCapabilities")}
          description={t("governance.noCapabilitiesHelp")}
        />
      </>
    );
  const matches = devices.data.items.filter((d) =>
    Object.entries(labels).every(([k, v]) => d.labels[k] === v),
  );
  const selected = ids.filter((id) =>
    devices.data.items.some(
      (d) =>
        d.id === id &&
        d.enabled &&
        d.healthStatus !== "down" &&
        definition.devices?.includes(d.name),
    ),
  );
  const parameterSchema = {
    ...definition.input,
    properties: Object.fromEntries(
      Object.entries(definition.input.properties ?? {}).filter(
        ([k]) => !["reason", "ttl"].includes(k),
      ),
    ),
    required: definition.input.required?.filter(
      (k) => !["reason", "ttl"].includes(k),
    ),
  };
  const irreversible = devices.data.items.some((d) => selected.includes(d.id) &&
    d.support?.capabilities.some((c) => c.id === definition.id && c.irreversible && Object.keys(c.irreversible).length > 0));
  const collaboration = definition.effect === "collaboration";
  const hasTTL = Boolean(definition.input.properties?.ttl) && !irreversible && !collaboration;
  const body = () => ({
    capability: definition.id,
    selector: { deviceIds: ids },
    input: Object.fromEntries(Object.entries(input).filter(([key]) => key !== "ttl")),
    reason,
    ttl: hasTTL ? ttl : undefined,
    allowInternal: collaboration ? undefined : allowInternal,
  });
  const preview = () => {
    if (!selected.length) {
      setStep(1);
      return;
    }
    const next = validateSchema(parameterSchema, input);
    if (reason.trim().length < 4) next.reason = "errors.SF_GUARD_REASON";
    setErrors(next);
    if (Object.keys(next).length) return;
    void action.run(async () => {
      try {
        const result = await api<Change>("/changes", "POST", {
          ...body(),
          dryRun: true,
        });
        setPlan(result);
        setStep(3);
      } catch (e) {
        if (e instanceof ApiError && e.code === "SF_SCOPE_DENIED") setStep(1);
        throw e;
      }
    });
  };
  const stages = ["capability", "targets", "parameters", "plan"];
  return (
    <>
      <PageHeader
        title={t("governance.responseTitle")}
        description={t("governance.responseHelp")}
      />
      <ol className="governance-stages">
        {stages.map((name, i) => (
          <li
            key={name}
            className={step === i ? "current" : step > i ? "complete" : ""}
            onClick={() => {
              if (i < step) setStep(i);
            }}
          >
            <span>{step > i ? <Check size={13} /> : i + 1}</span>
            {t("governance." + name)}
          </li>
        ))}
      </ol>
      <ErrorNotice error={action.error} />
      <section className="card governance-panel">
        {step === 0 && (
          <div className="governance-step-narrow">
            <div className="section-heading governance-capability-heading">
              <ShieldCheck size={20} />
              <h2>{t("governance.capability")}</h2>
            </div>
            <Field label={t("governance.capability")}>
              <select
                aria-label={t("governance.capability")}
                value={definition.id}
                onChange={(e) => {
                  setCap(e.target.value);
                  setIDs([]);
                  setInput(
                    schemaDefaults(
                      definitions.find((c) => c.id === e.target.value)?.input ??
                        {},
                    ),
                  );
                  setPlan(undefined);
                }}
              >
                {definitions.map((c) => (
                  <option key={c.id} value={c.id}>
                    {localized(c.title, i18n.language, c.id)} · {c.risk}
                  </option>
                ))}
              </select>
            </Field>
            <div className="governance-capability-meta">
              <RiskBadge risk={definition.risk} />
              <code>{definition.id}</code>
            </div>
            <div className="notice notice-info governance-support-banner">
              <Info size={16} />
              <span>
                {t("support.deviceCount", {
                  supported: definition.deviceCount,
                  total: devices.data.items.length,
                })}
              </span>
            </div>
          </div>
        )}
        {step === 1 && (
          <>
            <h2>{t("governance.targets")}</h2>
            <p className="muted">{t("governance.scopeHelp")}</p>
            <LabelSelector
              value={labels}
              onChange={(next) => {
                setLabels(next);
                setIDs([]);
              }}
              matched={matches.length}
            />
            <DeviceSelector
              devices={matches}
              capability={definition}
              value={selected}
              onChange={(ids) => {
                setIDs(ids);
                setSelectionAttempted(false);
              }}
              mutation
            />
            {selectionAttempted && selected.length === 0 && (
              <p role="alert" className="field-error">{t("selection.required")}</p>
            )}
          </>
        )}
        {step === 2 && (
          <>
            <h2>{t("governance.parameters")}</h2>
            <SchemaFields
              schema={parameterSchema}
              value={input}
              onChange={setInput}
              errors={errors}
            />
            <div className="form-grid">
              {hasTTL && (
                <Field label={t("governance.ttl")}>
                  <Input
                    list="response-ttl"
                    value={ttl}
                    onChange={(e) => setTTL(e.target.value)}
                  />
                  <datalist id="response-ttl">
                    {["1h", "24h", "168h", "720h"].map((v) => (
                      <option key={v} value={v} />
                    ))}
                  </datalist>
                </Field>
              )}
              <Field
                label={t("governance.reason")}
                error={errors.reason}
                hint={t("governance.reasonHelp")}
              >
                <Textarea
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                />
              </Field>
            </div>
            {!collaboration && me.permissions.includes("change:internal_target") && (
              <label className="checkbox-label">
                <input
                  type="checkbox"
                  checked={allowInternal}
                  onChange={(e) => setInternal(e.target.checked)}
                />
                {t("governance.internal")}
              </label>
            )}
            {!collaboration && <p className="hint">{t("governance.privateHelp")}</p>}
          </>
        )}
        {step === 3 && plan && (
          <>
            <div className="notice notice-success">
              <ShieldCheck size={18} />
              {t("governance.guardsPassed")}
            </div>
            <ResponseIntent plan={plan} definition={definition} />
            <h3>{t("governance.steps")}</h3>
            <PlanView plan={plan.plan.filter((target) => !target.excluded)} effect={definition.effect} />
          </>
        )}
        <div className="dialog-actions">
          {step > 0 && (
            <Button
              variant="outline"
              disabled={action.pending}
              onClick={() => {
                setStep(step - 1);
                setPlan(undefined);
                action.clear();
              }}
            >
              {t("common.stepPrevious")}
            </Button>
          )}
          {step < 2 && (
            <Button
              onClick={() => {
                if (step === 1 && selected.length === 0) {
                  setSelectionAttempted(true);
                  return;
                }
                setSelectionAttempted(false);
                setStep(step + 1);
              }}
            >
              {t("common.stepNext")}
              <ArrowRight size={16} />
            </Button>
          )}
          {step === 2 && (
            <Button disabled={action.pending} onClick={preview}>
              {t("common.stepNext")}
            </Button>
          )}
          {step === 3 && plan && (
            <Button
              variant={plan.risk === "L2" ? "destructive" : "default"}
              disabled={action.pending}
              onClick={() =>
                void action.run(async () => {
                  if (!ids.length) {
                    setStep(1);
                    setPlan(undefined);
                    return;
                  }
                  const created = await api<Change>("/changes", "POST", {
                    ...body(),
                    dryRun: false,
                  });
                  navigate("/changes/" + created.id);
                })
              }
            >
              {t(
                plan.risk === "L2"
                  ? "governance.submitApproval"
                  : "governance.executeNow",
              )}
            </Button>
          )}
        </div>
      </section>
    </>
  );
}
