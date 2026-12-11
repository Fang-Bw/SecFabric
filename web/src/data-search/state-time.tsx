import { useState } from "react";
import { useTranslation } from "react-i18next";
import { localized } from "../lib/resources";
import { Field, Input } from "../components/shared";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import type { DataField, QueryTab } from "./types";

export function StateTime({
  tab,
  fields,
  onChange,
}: {
  tab: QueryTab;
  fields?: DataField[];
  onChange: (tab: QueryTab) => void;
}) {
  const { t, i18n } = useTranslation();
  const hasBuiltinDiscovery =
    !fields?.length ||
    fields.some((f) => f.key === "first_seen" || f.key === "last_seen");
  const options = hasBuiltinDiscovery
    ? [
        { key: "first_seen", label: t("data.firstSeen") },
        { key: "last_seen", label: t("data.lastSeen") },
      ]
    : fields
        .filter(
          (f) =>
            f.type === "TIME" &&
            f.key !== "process_time" &&
            f.key !== "event_time",
        )
        .map((f) => ({
          key: f.key,
          label: localized(f.title, i18n.language, f.key),
        }));
  const [open, setOpen] = useState(false),
    [field, setField] = useState(options[0]?.key ?? "first_seen"),
    [from, setFrom] = useState(""),
    [to, setTo] = useState(""),
    [invalid, setInvalid] = useState(false);
  const selectedField = options.some((o) => o.key === field)
    ? field
    : (options[0]?.key ?? "first_seen");
  function apply() {
    const start = Date.parse(from),
      end = Date.parse(to);
    if (!Number.isFinite(start) || !Number.isFinite(end) || start >= end) {
      setInvalid(true);
      return;
    }
    onChange({
      ...tab,
      filters: [
        ...tab.filters,
        {
          enabled: true,
          node: {
            field: selectedField,
            op: "between",
            value: [new Date(start).toISOString(), new Date(end).toISOString()],
          },
        },
      ],
    });
    setOpen(false);
    setInvalid(false);
  }
  return (
    <>
      <div className="field">
        <span>{t("data.time")}</span>
        <strong>{t("data.currentState")}</strong>
      </div>
      {options.length > 0 && (
        <Button variant="outline" onClick={() => setOpen(true)}>
          {t("data.discoveryFilter")}
        </Button>
      )}
      {open && options.length > 0 && (
        <Dialog
          open
          wide
          title={t("data.discoveryFilter")}
          onOpenChange={setOpen}
        >
          <p className="hint">{t("data.stateTimeHelp")}</p>
          <Field label={t("data.field")}>
            <select
              value={selectedField}
              onChange={(e) => setField(e.target.value)}
            >
              {options.map((opt) => (
                <option key={opt.key} value={opt.key}>
                  {opt.label}
                </option>
              ))}
            </select>
          </Field>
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
            <Button variant="outline" onClick={() => setOpen(false)}>
              {t("common.cancel")}
            </Button>
            <Button onClick={apply}>{t("common.confirm")}</Button>
          </div>
        </Dialog>
      )}
    </>
  );
}
