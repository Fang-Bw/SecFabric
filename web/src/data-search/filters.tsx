import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { X, Plus } from "lucide-react";
import { api } from "../lib/api";
import { localized } from "../lib/resources";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import { ErrorNotice, Field, Input } from "../components/shared";
import {
  activeFilter,
  byteOffset,
  filterChips,
  leafValue,
  pushdownCoverage,
  splitTextFilters,
  valueMode,
} from "./model";
import type {
  DataField,
  FilterChip,
  FilterNode,
  Parsed,
  SourceCatalog,
} from "./types";

export function conditionLabel(
  node: FilterNode,
  fields: DataField[],
  language: string,
  t: (key: string) => string,
): string {
  if (node.logic)
    return `(${(node.children ?? []).map((c) => conditionLabel(c, fields, language, t)).join(node.logic === "or" ? " OR " : " AND ")})`;
  const field = fields.find((f) => f.key === node.field);
  const display = (value: unknown) =>
    localized(
      field?.enum?.find((e) => e.value === value)?.title,
      language,
      String(value ?? ""),
    );
  return `${localized(field?.title, language, node.field === "*" ? t("data.fullText") : node.field)} ${t("data.op." + node.op)} ${Array.isArray(node.value) ? node.value.map(display).join(", ") : display(node.value)}`.trim();
}
export function FilterChips({
  chips,
  fields,
  sources,
  onChange,
  onEdit,
}: {
  chips: FilterChip[];
  fields: DataField[];
  sources: SourceCatalog[];
  onChange: (chips: FilterChip[]) => void;
  onEdit: (index: number) => void;
}) {
  const { t, i18n } = useTranslation();
  return (
    <div className="ds-chips">
      {chips.map((chip, index) => {
        const coverage = pushdownCoverage(chip.node, sources),
          label = conditionLabel(chip.node, fields, i18n.language, t);
        return (
          <div
            className={`ds-chip ${chip.enabled ? "" : "ds-disabled"}`}
            key={index}
          >
            <input
              type="checkbox"
              checked={chip.enabled}
              aria-label={`${t("data.enable")}: ${label}`}
              onChange={(e) =>
                onChange(
                  chips.map((c, i) =>
                    i === index ? { ...c, enabled: e.target.checked } : c,
                  ),
                )
              }
            />
            <button
              className="ds-chip-label"
              title={label}
              aria-label={`${t("common.edit")}: ${label}`}
              onClick={() => onEdit(index)}
            >
              {label}
            </button>
            {coverage.pushed > 0 && (
              <span className="ds-tag" title={t("data.coverage", coverage)}>
                {t("data.pushdown")} {coverage.pushed}/{coverage.total}
              </span>
            )}
            {(coverage.pushed < coverage.total || coverage.total === 0) && (
              <span className="ds-tag ds-local" title={t("data.localHint")}>
                {t("data.local")}
              </span>
            )}
            <Button
              size="icon"
              variant="ghost"
              aria-label={`${t("common.delete")}: ${label}`}
              onClick={() => onChange(chips.filter((_, i) => i !== index))}
            >
              <X size={13} />
            </Button>
          </div>
        );
      })}
    </div>
  );
}
export function legalSearchPlaceholder(
  fields: DataField[] | undefined,
  fallback: string,
): string {
  if (!fields?.length) return fallback;
  const has = (key: string) => fields.some((f) => f.key === key);
  if (has("host_ip") && has("pname")) return "host_ip=192.0.2.10 pname=curl";
  if (has("agent_ip") && has("host_name"))
    return 'agent_ip=192.0.2.10 host_name="SRV-01"';
  if (has("agent_ip") && has("vul_id"))
    return 'agent_ip=192.0.2.10 vul_id="CVE-2025-10230"';
  if (has("agent_ip")) return "agent_ip=192.0.2.10";
  if (has("host_ip")) return "host_ip=192.0.2.10";
  if (has("src_ip")) return "src_ip=192.0.2.10";
  if (has("ioc_value")) return "ioc_value=192.0.2.10";
  const first = fields.find((f) => f.type === "STRING" && f.key !== "raw");
  if (first) return `${first.key}="example"`;
  return fallback;
}

export function SearchInput({
  kind,
  fields,
  initialQ,
  chips,
  onChange,
  onValid,
}: {
  kind: string;
  fields?: DataField[];
  initialQ?: string;
  chips: FilterChip[];
  onChange: (chips: FilterChip[]) => void;
  onValid: (valid: boolean) => void;
}) {
  const { t } = useTranslation(),
    [text, setText] = useState(initialQ ?? ""),
    [diagnostics, setDiagnostics] = useState<Parsed["diagnostics"]>([]),
    [error, setError] = useState<unknown>(),
    [checking, setChecking] = useState(false);
  const latest = useRef({ chips, onChange, onValid });
  latest.current = { chips, onChange, onValid };
  const version = useRef({ value: 0 }),
    echo = useRef(""),
    input = useRef<HTMLInputElement>(null),
    timer = useRef<ReturnType<typeof setTimeout>>(undefined),
    skipInitialEmptyParse = useRef(Boolean(initialQ));
  const signature = JSON.stringify(chips);
  useEffect(() => {
    if (signature === echo.current) return;
    const nodes = splitTextFilters(latest.current.chips).text;
    if (nodes.length === 0 && skipInitialEmptyParse.current) {
      skipInitialEmptyParse.current = false;
      return;
    }
    skipInitialEmptyParse.current = false;
    const tracker = version.current;
    const run = ++tracker.value;
    clearTimeout(timer.current);
    const filter = activeFilter(nodes.map((node) => ({ node, enabled: true })));
    void api<Parsed>("/data/parse", "POST", { kind, filter })
      .then((parsed) => {
        if (run !== version.current.value) return;
        const diags = parsed.diagnostics ?? [];
        setText(parsed.q ?? "");
        setDiagnostics(diags);
        setError(undefined);
        setChecking(false);
        latest.current.onValid(!diags.length);
      })
      .catch((error) => {
        if (run === version.current.value) {
          setError(error);
          latest.current.onValid(false);
          setChecking(false);
        }
      });
    return () => {
      tracker.value++;
      clearTimeout(timer.current);
    };
  }, [kind, signature]);
  function edit(value: string) {
    setText(value);
    setChecking(true);
    setError(undefined);
    latest.current.onValid(false);
    const run = ++version.current.value;
    clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      void api<Parsed>("/data/parse", "POST", { kind, q: value })
        .then((parsed) => {
          if (run !== version.current.value) return;
          const diags = parsed.diagnostics ?? [];
          setChecking(false);
          setDiagnostics(diags);
          latest.current.onValid(!diags.length);
          if (diags.length) return;
          const next = [
            ...splitTextFilters(latest.current.chips).chips,
            ...filterChips(parsed.filter),
          ];
          echo.current = JSON.stringify(next);
          latest.current.onChange(next);
        })
        .catch((error) => {
          if (run === version.current.value) {
            setChecking(false);
            setError(error);
            latest.current.onValid(false);
          }
        });
    }, 250);
  }
  const hidden = splitTextFilters(chips).chips;
  return (
    <div className="ds-search-input">
      <Input
        ref={input}
        aria-label={t("data.expression")}
        aria-invalid={diagnostics.length > 0}
        aria-describedby="ds-diagnostics"
        placeholder={legalSearchPlaceholder(fields, t("data.placeholder"))}
        value={text}
        onChange={(e) => edit(e.target.value)}
      />
      <div id="ds-diagnostics" aria-live="polite">
        {checking && <span className="hint">{t("data.parsing")}</span>}
        {diagnostics.map((d, i) => (
          <div className="field-error" key={i}>
            <button
              type="button"
              onClick={() => {
                const start = byteOffset(text, d.position);
                input.current?.focus();
                input.current?.setSelectionRange(start, start + 1);
              }}
            >
              {t("data.diagnostic", {
                position: byteOffset(text, d.position) + 1,
              })}
            </button>
            <details>
              <summary>{t("data.original")}</summary>
              {d.message}
            </details>
          </div>
        ))}
        {hidden.some((c) => c.enabled && c.node.logic) && (
          <p className="hint">{t("data.groupHint")}</p>
        )}
        {hidden.some((c) => c.enabled && !c.node.logic) && (
          <p className="hint">{t("data.nonTextHint")}</p>
        )}
        {hidden.some((c) => !c.enabled) && (
          <p className="hint">{t("data.disabledHint")}</p>
        )}
      </div>
      <ErrorNotice error={error} />
    </div>
  );
}
function ValueInputs({
  field,
  op,
  values,
  onChange,
}: {
  field: DataField;
  op: string;
  values: string[];
  onChange: (values: string[]) => void;
}) {
  const { t, i18n } = useTranslation(),
    [draft, setDraft] = useState(""),
    mode = valueMode(op);
  if (mode === "none") return null;
  if (mode === "range")
    return (
      <div className="ds-range">
        {["from", "to"].map((label, i) => (
          <Field key={label} label={t("data." + label)}>
            <Input
              type={
                ["NUMBER", "INT"].includes(field.type)
                  ? "number"
                  : field.type === "TIME"
                    ? "datetime-local"
                    : "text"
              }
              value={values[i] ?? ""}
              onChange={(e) => {
                const v = [values[0] ?? "", values[1] ?? ""];
                v[i] = e.target.value;
                onChange(v);
              }}
            />
          </Field>
        ))}
      </div>
    );
  const enums =
    field.enum ??
    (field.type === "BOOL"
      ? [
          { value: true, title: { en: "True", zh: "是" } },
          { value: false, title: { en: "False", zh: "否" } },
        ]
      : []);
  const append = (v: string) => {
    if (v) onChange([...values, v]);
    setDraft("");
  };
  if (mode === "list")
    return (
      <div className="ds-values">
        <div className="ds-value-tags">
          {values.map((v, i) => (
            <span className="ds-tag" key={i}>
              {v}
              <Button
                type="button"
                size="icon"
                variant="ghost"
                aria-label={t("data.removeValue", { value: v })}
                onClick={() => onChange(values.filter((_, j) => i !== j))}
              >
                <X size={12} />
              </Button>
            </span>
          ))}
        </div>
        {enums.length ? (
          <Field label={t("data.addValue")}>
            <select value="" onChange={(e) => append(e.target.value)}>
              <option value="">{t("data.addValue")}</option>
              {enums.map((e) => (
                <option key={String(e.value)} value={String(e.value)}>
                  {localized(e.title, i18n.language)}
                </option>
              ))}
            </select>
          </Field>
        ) : (
          <div className="ds-value-entry">
            <Field label={t("data.addValue")}>
              <Input
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" || e.key === ",") {
                    e.preventDefault();
                    append(draft);
                  }
                }}
                onBlur={() => {
                  if (draft.trim()) append(draft);
                }}
              />
            </Field>
            <Button
              type="button"
              variant="outline"
              aria-label={t("data.addValue")}
              onClick={() => append(draft)}
            >
              <Plus size={14} />
            </Button>
          </div>
        )}
      </div>
    );
  return (
    <Field label={t("data.value")}>
      {enums.length ? (
        <select
          value={values[0] ?? ""}
          onChange={(e) => onChange([e.target.value])}
        >
          <option value="">{t("data.value")}</option>
          {enums.map((e) => (
            <option key={String(e.value)} value={String(e.value)}>
              {localized(e.title, i18n.language)}
            </option>
          ))}
        </select>
      ) : (
        <Input
          type={
            ["NUMBER", "INT"].includes(field.type)
              ? "number"
              : field.type === "TIME"
                ? "datetime-local"
                : "text"
          }
          value={values[0] ?? ""}
          onChange={(e) => onChange([e.target.value])}
        />
      )}
    </Field>
  );
}
function initialValues(node: FilterNode | undefined, fields: DataField[]) {
  if (node?.value === undefined) return [];
  const values = Array.isArray(node.value) ? node.value : [node.value];
  const isTime =
    fields.find((field) => field.key === node.field)?.type === "TIME";
  return values.map((value) => {
    if (!isTime) return String(value);
    const date = new Date(String(value));
    if (!Number.isFinite(date.getTime())) return String(value);
    return new Date(date.getTime() - date.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, -1);
  });
}
export function FilterEditor({
  fields,
  initial,
  onSave,
  onClose,
}: {
  fields: DataField[];
  initial?: FilterNode;
  onSave: (node: FilterNode) => void;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation(),
    [search, setSearch] = useState(""),
    [key, setKey] = useState(initial?.field ?? ""),
    [op, setOp] = useState(initial?.op ?? ""),
    [values, setValues] = useState<string[]>(() =>
      initialValues(initial, fields),
    ),
    [group, setGroup] = useState<FilterNode[]>(initial?.children ?? []),
    [logic, setLogic] = useState<"and" | "or">(initial?.logic ?? "and"),
    [invalid, setInvalid] = useState(false);
  const field = fields.find((f) => f.key === key),
    mode = valueMode(op);
  const leaf = (): FilterNode | undefined => {
    if (!field || !op) return undefined;
    return {
      field: key,
      op,
      ...(mode === "none"
        ? {}
        : { value: leafValue(field, op, values.length ? values : [""]) }),
    };
  };
  const submit = (add: boolean) => {
    try {
      const node = leaf();
      const children = node ? [...group, node] : group;
      if (!children.length) throw new Error("field");
      setInvalid(false);
      if (add) {
        setGroup(children);
        setKey("");
        setOp("");
        setValues([]);
        return;
      }
      onSave(
        children.length === 1 && !initial?.logic
          ? children[0]
          : { logic, children },
      );
      onClose();
    } catch {
      setInvalid(true);
    }
  };
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={t(initial ? "data.editFilter" : "data.addFilter")}
      wide
    >
      <div className="ds-filter-editor">
        <section>
          <h3>{t("data.field")}</h3>
          <Input
            aria-label={t("data.fieldSearch")}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <div
            className="ds-field-options"
            role="listbox"
            aria-label={t("data.field")}
          >
            {fields
              .filter(
                (f) =>
                  f.operators.length &&
                  (f.key + " " + localized(f.title, i18n.language))
                    .toLowerCase()
                    .includes(search.toLowerCase()),
              )
              .map((f) => (
                <button
                  type="button"
                  role="option"
                  aria-selected={key === f.key}
                  key={f.key}
                  onClick={() => {
                    setKey(f.key);
                    setOp(f.operators[0]);
                    setValues([]);
                    setInvalid(false);
                  }}
                >
                  <code>{f.key}</code>
                  <span>{localized(f.title, i18n.language)}</span>
                </button>
              ))}
          </div>
        </section>
        <section>
          <h3>{t("data.operator")}</h3>
          <Field label={t("data.operator")}>
            <select
              disabled={!field}
              value={op}
              onChange={(e) => {
                setOp(e.target.value);
                setValues([]);
                setInvalid(false);
              }}
            >
              {!field && <option>{t("data.selectField")}</option>}
              {field?.operators.map((o) => (
                <option key={o} value={o}>
                  {t("data.op." + o)} · {o}
                </option>
              ))}
            </select>
          </Field>
          {field && (
            <ValueInputs
              key={key + op}
              field={field}
              op={op}
              values={values}
              onChange={setValues}
            />
          )}
          <Button
            type="button"
            variant="outline"
            onClick={() => submit(true)}
            disabled={!field}
          >
            {t("data.addGroup")}
          </Button>
          {group.length > 0 && (
            <>
              <Field label={t("data.groupLogic")}>
                <select
                  value={logic}
                  onChange={(e) => setLogic(e.target.value as "and" | "or")}
                >
                  <option value="and">{t("data.and")}</option>
                  <option value="or">{t("data.or")}</option>
                </select>
              </Field>
              <ul className="ds-group-list">
                {group.map((node, i) => (
                  <li key={i}>
                    <span>
                      {conditionLabel(node, fields, i18n.language, t)}
                    </span>
                    <Button
                      size="icon"
                      variant="ghost"
                      aria-label={`${t("common.delete")} ${i + 1}`}
                      onClick={() => setGroup(group.filter((_, j) => i !== j))}
                    >
                      <X size={14} />
                    </Button>
                  </li>
                ))}
              </ul>
            </>
          )}
        </section>
      </div>
      {invalid && (
        <p role="alert" className="field-error">
          {t("data.invalidValue")}
        </p>
      )}
      <div className="dialog-actions">
        <Button variant="outline" onClick={onClose}>
          {t("common.cancel")}
        </Button>
        <Button onClick={() => submit(false)}>{t("common.confirm")}</Button>
      </div>
    </Dialog>
  );
}
