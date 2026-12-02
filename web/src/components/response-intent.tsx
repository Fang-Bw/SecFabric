import { useTranslation } from "react-i18next";
import { durationLabel, durationSeconds } from "../lib/duration";
import type { Change } from "../lib/governance";
import { localized, type Capability } from "../lib/resources";
import { RiskBadge } from "./resource-widgets";

export function ResponseIntent({
  plan,
  definition,
}: {
  plan: Change;
  definition?: Capability;
}) {
  const { t, i18n } = useTranslation();
  const collaboration = (plan.effect ?? definition?.effect) === "collaboration";
  const seconds = plan.ttl
    ? durationSeconds(plan.ttl)
    : plan.expireAt
      ? Math.max(
          1,
          Math.ceil(
            (new Date(plan.expireAt).getTime() -
              new Date(plan.createdAt).getTime()) /
              1000,
          ),
        )
      : 0;
  const ttl = durationLabel(seconds, t);
  const included = plan.plan.filter((target) => !target.excluded);
  const excluded = plan.plan.filter((target) => target.excluded);
  const irreversible = included.some((target) => target.irreversible && Object.keys(target.irreversible).length > 0);
  const reasons = [
    ...new Set(included.flatMap((target) => target.riskReasons ?? [])),
  ];
  return (
    <>
      <section className="response-intent">
        <h2>{t("governance.intent")}</h2>
        <p className="intent-statement">
          {t(collaboration ? "governance.collaborationIntentSummary" : "governance.intentSummary", {
            capability: localized(
              plan.capabilityTitle ?? definition?.title,
              i18n.language,
              definition?.id ?? plan.capability,
            ),
            targets:
              plan.targetValues?.map((target) => target.value).join(", ") ||
              "—",
            count: included.length,
          })}
        </p>
        {collaboration && irreversible && <p><strong>{t("governance.collaborationIrreversible")}</strong></p>}
        {!collaboration && (plan.expireAt ? (
          <>
            <p>
              {t(
                plan.dryRun
                  ? "governance.ttlSummary"
                  : "governance.ttlScheduledSummary",
                { ttl },
              )}{" "}
              <strong>
                {new Date(plan.expireAt).toLocaleString(i18n.language)}
              </strong>
            </p>
            {plan.dryRun && (
              <p className="hint">{t("governance.expiryHint")}</p>
            )}
          </>
        ) : (
          <p>{t(irreversible ? "governance.noExpiryIrreversible" : "governance.noExpiry")}</p>
        ))}
        <p>
          <span className="muted">{t("governance.reason")}: </span>
          <strong>{plan.reason}</strong>
        </p>
      </section>
      <section className="intent-section">
        <div className="section-heading">
          <h3>{t("governance.riskReasons")}</h3>
          <RiskBadge risk={plan.risk} />
        </div>
        <p>
          {plan.risk === "L2"
            ? t("governance.approvalCount", { count: plan.approvalsRequired })
            : t("governance.autoApproved")}
        </p>
        {collaboration && <p className="muted">{t("governance.collaborationSafeguards")}</p>}
        {reasons.length ? (
          <ul className="risk-reasons">
            {reasons.map((reason) => (
              <li key={reason}>
                <code>{reason}</code>
                <span>
                  {t(collaboration && reason === "irreversible" ? "governance.collaborationIrreversibleReason" : "governance." + reason, { defaultValue: reason })}
                </span>
              </li>
            ))}
          </ul>
        ) : !collaboration && (
          <p className="muted">{t("governance.recoveryReady")}</p>
        )}
      </section>
      <section className="intent-section">
        <h3>{t("governance.exclusions")}</h3>
        <p>
          {t("governance.excludedScope", { count: plan.excludedScope ?? 0 })}
        </p>
        {excluded.length ? (
          <ul>
            {excluded.map((target) => (
              <li key={target.deviceId}>
                <strong>{target.deviceName}</strong> ·{" "}
                {t("governance." + target.excluded)}
              </li>
            ))}
          </ul>
        ) : (
          <p className="muted">{t("governance.noExclusions")}</p>
        )}
      </section>
      <section className="intent-section">
        <h3>{t("governance.recoveryPreview")}</h3>
        <p className="muted">{t(irreversible ? "governance.irreversibleRecoveryHelp" : collaboration ? "governance.collaborationRecoveryHelp" : "governance.recoveryPreviewHelp")}</p>
        <div className="recovery-plans">
          {included.map((target) => (
            <div key={target.deviceId}>
              <strong>{target.deviceName}</strong>
              {target.rollbackSteps?.length ? (
                <ol className="plan-steps">
                  {target.rollbackSteps.map((step) => (
                    <li key={step.id}>
                      <code>{step.id}</code>
                      <span>{step.operation}</span>
                      {step.skipIf && (
                        <span className="hint">
                          {" "}
                          · {t("governance.conditional")}
                        </span>
                      )}
                    </li>
                  ))}
                </ol>
              ) : (
                <p className="notice notice-warning">
                  {localized(target.irreversible, i18n.language, t("governance.noRecovery"))}
                </p>
              )}
            </div>
          ))}
        </div>
      </section>
    </>
  );
}
