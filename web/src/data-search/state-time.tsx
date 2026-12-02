import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Field, Input } from "../components/shared";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import type { QueryTab } from "./types";

export function StateTime({ tab, onChange }: { tab: QueryTab; onChange: (tab: QueryTab) => void }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false), [field, setField] = useState("first_seen"),
    [from, setFrom] = useState(""), [to, setTo] = useState(""), [invalid, setInvalid] = useState(false);
  function apply() {
    const start = Date.parse(from), end = Date.parse(to);
    if (!Number.isFinite(start) || !Number.isFinite(end) || start >= end) { setInvalid(true); return; }
    onChange({ ...tab, filters: [...tab.filters, { enabled: true, node: { field, op: "between", value: [new Date(start).toISOString(), new Date(end).toISOString()] } }] });
    setOpen(false); setInvalid(false);
  }
  return <>
    <div className="field"><span>{t("data.time")}</span><strong>{t("data.currentState")}</strong></div>
    <Button variant="outline" onClick={() => setOpen(true)}>{t("data.discoveryFilter")}</Button>
    {open && <Dialog open wide title={t("data.discoveryFilter")} onOpenChange={setOpen}>
      <p className="hint">{t("data.stateTimeHelp")}</p>
      <Field label={t("data.field")}><select value={field} onChange={e => setField(e.target.value)}>
        <option value="first_seen">{t("data.firstSeen")}</option><option value="last_seen">{t("data.lastSeen")}</option>
      </select></Field>
      <div className="ds-range">
        <Field label={t("data.from")}><Input type="datetime-local" value={from} onChange={e => setFrom(e.target.value)} /></Field>
        <Field label={t("data.to")}><Input type="datetime-local" value={to} onChange={e => setTo(e.target.value)} /></Field>
      </div>
      {invalid && <p role="alert" className="field-error">{t("data.invalidTime")}</p>}
      <div className="dialog-actions"><Button variant="outline" onClick={() => setOpen(false)}>{t("common.cancel")}</Button><Button onClick={apply}>{t("common.confirm")}</Button></div>
    </Dialog>}
  </>;
}
