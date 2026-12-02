import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import { Play, Search } from "lucide-react";
import { api } from "../lib/api";
import { useMe } from "../lib/auth";
import type { Items } from "../lib/types";
import {
  allDevices,
  allPackages,
  localized,
  schemaDefaults,
  type Capability,
  type JsonObject,
  type QueryResponse,
} from "../lib/resources";
import { Button } from "../components/ui/button";
import {
  PageHeader,
  Input,
  ErrorNotice,
  Loading,
  EmptyState,
  useAction,
} from "../components/shared";
import { LabelSelector, RiskBadge } from "../components/resource-widgets";
import { SchemaFields, validateSchema } from "../components/schema-form";
import { DeviceSelector } from "../components/device-selector";
import { QueryResults } from "../components/query-results";
export function QueryPage() {
  const { t, i18n } = useTranslation(),
    me = useMe(),
    state = useAction(),
    [capability, setCapability] = useState("blocklist.read"),
    [labels, setLabels] = useState<Record<string, string>>({}),
    [ids, setIDs] = useState<number[]>([]),
    [deviceTypes, setTypes] = useState<string[]>([]),
    [input, setInput] = useState<JsonObject>({}),
    [limit, setLimit] = useState(500),
    [timeout, setTimeoutValue] = useState("30s"),
    [result, setResult] = useState<QueryResponse>(),
    [errors, setErrors] = useState<Record<string, string>>({});
  const capabilities = useQuery({
      queryKey: ["capabilities"],
      queryFn: () => api<Items<Capability>>("/capabilities"),
    }),
    packages = useQuery({
      queryKey: ["package-options"],
      queryFn: allPackages,
      enabled: me.permissions.includes("package:read"),
    }),
    devices = useQuery({
      queryKey: ["device-options"],
      queryFn: allDevices,
      enabled: me.permissions.includes("device:read"),
    });
  if (capabilities.isPending) return <Loading />;
  if (capabilities.error)
    return (
      <ErrorNotice
        error={capabilities.error}
        onRetry={() => void capabilities.refetch()}
      />
    );
  const readonly = capabilities.data.items.filter((c) => c.kind === "readonly"),
    definition = readonly.find((c) => c.id === capability) ?? readonly[0];
  if (!definition)
    return (
      <>
        <PageHeader title={t("nav.query")} />
        <EmptyState
          title={t("query.noCapabilities")}
          description={t("query.noCapabilitiesHelp")}
        />
      </>
    );
  const filteredDevices = devices.data?.filter((d) => {
    const pkg = packages.data?.find(
      (p) => p.name === d.packageName && p.version === d.packageVersion,
    );
    return (
      Object.entries(labels).every(([key, value]) => d.labels[key] === value) &&
      (!deviceTypes.length ||
        deviceTypes.some((type) => pkg?.deviceTypes.includes(type)))
    );
  });
  const matches = filteredDevices?.filter(
    (d) => d.enabled && (ids.length ? ids.includes(d.id) : true),
  ).length;
  const run = () => {
    const errors = validateSchema(definition.input, input);
    setErrors(errors);
    if (Object.keys(errors).length) return;
    void state.run(async () =>
      setResult(
        await api<QueryResponse>("/query/capability", "POST", {
          capability: definition.id,
          selector: {
            labels: ids.length ? {} : labels,
            deviceIds: ids,
            deviceTypes,
          },
          input,
          limit,
          timeout,
        }),
      ),
    );
  };
  return (
    <>
      <PageHeader title={t("nav.query")} description={t("query.subtitle")} />
      <div className="query-workbench">
        <section className="card query-controls">
          <div className="section-heading">
            <Search size={19} />
            <h2>{t("query.capability")}</h2>
            <RiskBadge risk={definition.risk} />
          </div>
          <div className="field">
            <label htmlFor="query-capability">{t("query.capability")}</label>
            <select
              id="query-capability"
              value={definition.id}
              onChange={(event) => {
                setCapability(event.target.value);
                setInput(
                  schemaDefaults(
                    readonly.find((c) => c.id === event.target.value)?.input ??
                      {},
                  ),
                );
                setErrors({});
              }}
            >
              {readonly.map((c) => (
                <option key={c.id} value={c.id}>
                  {localized(c.title, i18n.language, c.id)} · {c.id}
                </option>
              ))}
            </select>
          </div>
          <div className="query-targets">
            <h3>{t("query.target")}</h3>
            <div className="field">
              <label htmlFor="device-types">{t("query.deviceTypes")}</label>
              <select
                id="device-types"
                value={deviceTypes[0] ?? ""}
                onChange={(event) => {
                  setTypes(event.target.value ? [event.target.value] : []);
                  setIDs([]);
                }}
              >
                <option value="">{t("resource.all")}</option>
                {["firewall", "waf", "edr", "nac", "other"].map((type) => (
                  <option key={type} value={type}>
                    {type.toUpperCase()}
                  </option>
                ))}
              </select>
            </div>
            <LabelSelector
              value={labels}
              onChange={(next) => {
                setLabels(next);
                setIDs([]);
              }}
              matched={matches}
            />
            {filteredDevices && (
              <DeviceSelector
                devices={filteredDevices}
                capability={definition}
                value={ids}
                onChange={setIDs}
              />
            )}
            {!me.permissions.includes("device:read") && (
              <p className="hint">{t("query.permissionPreview")}</p>
            )}
            <ErrorNotice error={devices.error ?? packages.error} />
          </div>
          <div className="query-input">
            <h3>{t("query.input")}</h3>
            <SchemaFields
              schema={definition.input}
              value={input}
              onChange={setInput}
              errors={errors}
            />
          </div>
          <div className="query-limits">
            <div className="field">
              <label htmlFor="query-limit">{t("query.limit")}</label>
              <Input
                id="query-limit"
                type="number"
                min={1}
                max={5000}
                value={limit}
                onChange={(event) => setLimit(Number(event.target.value))}
              />
            </div>
            <div className="field">
              <label htmlFor="query-timeout">{t("query.timeout")}</label>
              <Input
                id="query-timeout"
                value={timeout}
                onChange={(event) => setTimeoutValue(event.target.value)}
              />
            </div>
          </div>
          <ErrorNotice error={state.error} />
          <Button className="run-query" disabled={state.pending} onClick={run}>
            <Play size={16} />
            {t(state.pending ? "common.loading" : "query.run")}
          </Button>
        </section>
        <section className="card query-output">
          {result ? (
            <QueryResults
              key={JSON.stringify(result)}
              response={result}
              outputSchema={
                capabilities.data.items.find((c) => c.id === result.capability)
                  ?.output
              }
            />
          ) : (
            <EmptyState
              title={t("query.ready")}
              description={t("query.readyHelp")}
            />
          )}
        </section>
      </div>
    </>
  );
}
