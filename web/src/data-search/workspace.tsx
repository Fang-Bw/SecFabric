import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Plus,
  Save,
  Search,
  ChevronDown,
  ChevronUp,
  PanelLeft,
  Pencil,
  X,
  Database,
} from "lucide-react";
import { useMe } from "../lib/auth";
import { api } from "../lib/api";
import {
  loadSearchSessions,
  saveSearchSessions,
  type SearchSession,
} from "../lib/data-search-sessions";
import { localized, type Capability } from "../lib/resources";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";
import {
  PageHeader,
  Loading,
  ErrorNotice,
  EmptyState,
  Input,
  Field,
  useAction,
} from "../components/shared";
import {
  createTab,
  defaultSortForKind,
  filterChips,
  loadTabs,
  normalizeTabForKinds,
  parseDeepLinkSearch,
  primaryTimeField,
  saveTabs,
  tabSpec,
  type Investigation,
} from "./model";
import { sourceCatalog, sessionPath, isExpired } from "./api";
import {
  conditionLabel,
  FilterChips,
  FilterEditor,
  SearchInput,
} from "./filters";
import {
  BasisNotice,
  Facet,
  FieldPanel,
  GroupCounts,
  Histogram,
  SessionError,
  SourceBar,
  SourceDetail,
} from "./results";
import { ResultsTable } from "./table";
import { ExportDialog, QueryLibrary, Reference, SaveQuery } from "./drawers";
import {
  Processing,
  QuerySelectors,
  queryName,
  timeName,
} from "./query-controls";
import type {
  DataField,
  DataKind,
  Events,
  FilterNode,
  QueryTab,
  SearchResult,
  SearchSpec,
  Source,
  SourceCatalog,
  Timeline,
} from "./types";
import "./i18n";
import "./style.css";

type Completed = SearchSession;
export default function DataSearchPage() {
  const { t, i18n } = useTranslation(),
    [searchParams] = useSearchParams(),
    me = useMe(),
    deepLink = parseDeepLinkSearch(searchParams.toString()),
    pendingSearches = useRef(new Set<string>()),
    [state, setState] = useState(() => {
      const base = loadTabs(localStorage, me.user.id);
      if (!deepLink.spec) return base;
      const tab = createTab(deepLink.spec);
      if (deepLink.autorun) pendingSearches.current.add(tab.id);
      return { tabs: [...base.tabs, tab], active: tab.id };
    }),
    [mode, setMode] = useState("api"),
    [storageError, setStorageError] = useState(false),
    [sessions, setSessions] = useState(() => loadSearchSessions(me.user.id)),
    [renaming, setRenaming] = useState<string>(),
    [name, setName] = useState("");
  const tabStrip = useRef<HTMLDivElement>(null);
  const canLegacyCatalog =
    me.permissions.includes("device:read") &&
    me.permissions.includes("package:read");
  const kinds = useQuery({
      queryKey: ["data-kinds"],
      queryFn: () => api<{ items: DataKind[] }>("/data/kinds"),
    }),
    catalog = useQuery({
      queryKey: ["data-sources", canLegacyCatalog],
      queryFn: () => sourceCatalog(canLegacyCatalog),
    }),
    capabilities = useQuery({
      queryKey: ["change-capabilities"],
      queryFn: () => api<{ items: Capability[] }>("/changes/capabilities"),
      enabled: me.permissions.includes("change:create"),
    });
  const canCatalog = canLegacyCatalog || (catalog.data?.length ?? 0) > 0;
  useEffect(() => {
    try {
      saveTabs(localStorage, me.user.id, state.tabs, state.active);
    } catch {
      setStorageError(true);
    }
  }, [state, me.user.id]);
  useEffect(() => {
    try {
      saveSearchSessions(me.user.id, sessions);
    } catch {
      setStorageError(true);
    }
  }, [sessions, me.user.id]);
  useEffect(() => {
    const reveal = () => {
      const selected =
        tabStrip.current?.querySelector<HTMLElement>(".ds-tab-active");
      selected?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
    };
    reveal();
    window.addEventListener("resize", reveal);
    return () => window.removeEventListener("resize", reveal);
  }, [state.active, kinds.data, mode, i18n.language]);
  useEffect(() => {
    if (!kinds.data?.items.length) return;
    setState((s) => {
      const next = s.tabs.map((tab) =>
        normalizeTabForKinds(tab, kinds.data.items),
      );
      return next.some((t, i) => t !== s.tabs[i]) ? { ...s, tabs: next } : s;
    });
  }, [kinds.data]);
  const normalizedTabs = kinds.data?.items.length
    ? state.tabs.map((tab) => normalizeTabForKinds(tab, kinds.data.items))
    : state.tabs;
  const active =
    normalizedTabs.find((tab) => tab.id === state.active) ?? normalizedTabs[0];
  function update(tab: QueryTab) {
    setState((s) => ({
      ...s,
      tabs: s.tabs.map((item) => (item.id === tab.id ? tab : item)),
    }));
    setSessions((sessions) => {
      const current = sessions[tab.id];
      if (
        !current ||
        JSON.stringify(current.sort) === JSON.stringify(tab.spec.sort)
      )
        return sessions;
      return {
        ...sessions,
        [tab.id]: { ...current, page: 1, sort: tab.spec.sort },
      };
    });
  }
  function open(spec?: SearchSpec, name?: string, execute = false) {
    const rawTab = createTab(spec);
    const tab =
      !spec?.kind && kinds.data?.items.length
        ? normalizeTabForKinds(rawTab, kinds.data.items)
        : rawTab;
    if (execute) pendingSearches.current.add(tab.id);
    tab.name = name;
    setState((s) => ({ tabs: [...s.tabs, tab], active: tab.id }));
    setMode("api");
  }
  function close(id: string) {
    setState((s) => {
      const remaining = s.tabs.filter((tab) => tab.id !== id);
      if (!remaining.length) {
        const tab = createTab();
        return { tabs: [tab], active: tab.id };
      }
      return {
        tabs: remaining,
        active: s.active === id ? remaining[remaining.length - 1].id : s.active,
      };
    });
    setSessions((s) => {
      const next = { ...s };
      delete next[id];
      return next;
    });
  }
  if (kinds.isPending) return <Loading />;
  if (kinds.error)
    return (
      <ErrorNotice error={kinds.error} onRetry={() => void kinds.refetch()} />
    );
  const dictionary = kinds.data.items;
  return (
    <div className="ds-workspace">
      <PageHeader title={t("data.title")} description={t("data.subtitle")} />
      <div className="ds-modes" role="tablist" aria-label={t("data.title")}>
        <button
          role="tab"
          aria-selected={mode === "api"}
          onClick={() => setMode("api")}
        >
          {t("data.realtime")}
        </button>
        <button
          role="tab"
          aria-selected={mode === "collected"}
          onClick={() => setMode("collected")}
        >
          {t("data.collected")}
        </button>
      </div>
      {mode === "collected" ? (
        <section className="card ds-placeholder">
          <Database size={36} />
          <h2>{t("data.collected")}</h2>
          <p className="muted">{t("data.coming")}</p>
        </section>
      ) : (
        <>
          {storageError && (
            <p role="status" className="notice notice-warning">
              {t("data.storageError")}
            </p>
          )}
          <div className="ds-tabs">
            <div ref={tabStrip} role="tablist" aria-label={t("data.newTab")}>
              {normalizedTabs.map((tab) => (
                <div
                  className={`ds-tab ${tab.id === active.id ? "ds-tab-active" : ""}`}
                  key={tab.id}
                >
                  <button
                    role="tab"
                    title={
                      tab.name ??
                      queryName(tab.spec, dictionary, i18n.language, t)
                    }
                    aria-selected={tab.id === active.id}
                    onClick={() => setState({ ...state, active: tab.id })}
                  >
                    {tab.name ??
                      queryName(tab.spec, dictionary, i18n.language, t)}
                  </button>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={t("data.rename")}
                    onClick={() => {
                      setRenaming(tab.id);
                      setName(
                        tab.name ??
                          queryName(tab.spec, dictionary, i18n.language, t),
                      );
                    }}
                  >
                    <Pencil size={12} />
                  </Button>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={t("data.closeTab")}
                    onClick={() => close(tab.id)}
                  >
                    <X size={12} />
                  </Button>
                </div>
              ))}
            </div>
            <Button
              size="icon"
              variant="outline"
              aria-label={t("data.newTab")}
              onClick={() => open()}
            >
              <Plus size={16} />
            </Button>
          </div>
          {catalog.error && (
            <ErrorNotice
              error={catalog.error}
              onRetry={() => void catalog.refetch()}
            />
          )}
          {capabilities.error && (
            <ErrorNotice
              error={capabilities.error}
              onRetry={() => void capabilities.refetch()}
            />
          )}
          <Workbench
            key={active.id}
            tab={active}
            kinds={dictionary}
            catalog={catalog.data ?? []}
            limited={!canCatalog}
            catalogPending={canCatalog && catalog.isPending}
            capabilities={capabilities.data?.items ?? []}
            completed={sessions[active.id]}
            autoRun={pendingSearches.current.has(active.id)}
            onAutoRun={() => pendingSearches.current.delete(active.id)}
            onCompleted={(completed) =>
              setSessions((s) => ({ ...s, [active.id]: completed }))
            }
            onChange={update}
            onOpen={open}
          />
        </>
      )}
      {renaming && (
        <Dialog
          open
          title={t("data.rename")}
          onOpenChange={(open) => {
            if (!open) setRenaming(undefined);
          }}
        >
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const tab = state.tabs.find((t) => t.id === renaming);
              if (tab) update({ ...tab, name: name.trim() || undefined });
              setRenaming(undefined);
            }}
          >
            <Field label={t("data.name")}>
              <Input
                value={name}
                maxLength={200}
                onChange={(e) => setName(e.target.value)}
              />
            </Field>
            <div className="dialog-actions">
              <Button>{t("common.save")}</Button>
            </div>
          </form>
        </Dialog>
      )}
    </div>
  );
}
function Workbench({
  tab,
  kinds,
  catalog,
  limited,
  catalogPending,
  capabilities,
  completed,
  onCompleted,
  onChange,
  onOpen,
  autoRun,
  onAutoRun,
}: {
  tab: QueryTab;
  kinds: DataKind[];
  catalog: SourceCatalog[];
  limited: boolean;
  catalogPending: boolean;
  capabilities: Capability[];
  completed?: Completed;
  onCompleted: (value: Completed) => void;
  onChange: (tab: QueryTab) => void;
  onOpen: (spec?: SearchSpec, name?: string, execute?: boolean) => void;
  autoRun: boolean;
  onAutoRun: () => void;
}) {
  const { t, i18n } = useTranslation(),
    me = useMe(),
    cache = useQueryClient(),
    action = useAction(),
    [valid, setValid] = useState(true),
    [collapsed, setCollapsed] = useState(false),
    [editor, setEditor] = useState<number>(),
    [filterSeed, setFilterSeed] = useState<FilterNode>(),
    [drawer, setDrawer] = useState(""),
    [source, setSource] = useState<Source[]>(),
    [facet, setFacet] = useState<DataField>(),
    [showFields, setShowFields] = useState(true),
    [saved, setSaved] = useState(false);
  const lastRequest = useRef(0),
    kind = kinds.find((k) => k.key === tab.spec.kind),
    fields = (kind?.fields ?? []).filter(
      (f) =>
        !f.data_types?.length ||
        !tab.spec.dataTypes?.length ||
        f.data_types.some((d) => tab.spec.dataTypes?.includes(d)),
    );
  const sources = catalog.map((source) => ({
    ...source,
    datasets: source.datasets.filter((dataset) =>
      dataset.kind === tab.spec.kind &&
      (!tab.spec.dataTypes?.length || tab.spec.dataTypes.some((type) => dataset.dataTypes.includes(type))),
    ),
  })).filter((source) => source.datasets.length > 0),
    selectedSources = sources.filter(
      (s) =>
        !tab.spec.selector?.deviceIds?.length ||
        tab.spec.selector.deviceIds.includes(s.device.id),
    );
  const selectedTypes = [...new Set(tab.spec.dataTypes ?? [])],
    subtype =
      selectedTypes.length === 1
        ? kind?.data_types.find((candidate) => candidate.key === selectedTypes[0])
        : undefined;
  const columns = tab.columns.length
      ? tab.columns.filter((key) => fields.some((f) => f.key === key))
      : (
          subtype?.default_columns ??
          kind?.default_columns ??
          fields.filter((f) => f.default_column).map((f) => f.key)
        ).filter((key) => fields.some((f) => f.key === key)),
    result =
      completed?.spec.kind === tab.spec.kind ? completed.result : undefined;
  const page = completed?.page ?? 1,
    size = completed?.pageSize ?? 50,
    resultSort = completed?.sort ?? tab.spec.sort;
  function paginate(page: number, pageSize = size) {
    if (completed) onCompleted({ ...completed, page, pageSize });
  }
  const spec = tabSpec(tab),
    stale =
      !!completed &&
      JSON.stringify({ ...spec, sort: undefined }) !==
        JSON.stringify({ ...completed.spec, sort: undefined }),
    name = queryName(tab.spec, kinds, i18n.language, t);
  const events = useQuery({
      queryKey: ["data-events", result?.id, page, size, resultSort],
      queryFn: () =>
        api<Events>(
          `${sessionPath(result!.id)}/events?` +
            new URLSearchParams({
              page: String(page),
              pageSize: String(size),
              sort: JSON.stringify(resultSort ?? []),
            }),
        ),
      enabled: !!result,
      retry: false,
    }),
    timeline = useQuery({
      queryKey: ["data-timeline", result?.id],
      queryFn: () =>
        api<Timeline>(sessionPath(result!.id) + "/timeline?span=auto"),
      enabled: !!result,
      retry: false,
    });
  const run = useCallback(
    async (next = tab) => {
      const request = ++lastRequest.current,
        requestSpec = tabSpec(next);
      await action.run(async () => {
        const result = await api<SearchResult>(
          "/data/searches",
          "POST",
          requestSpec,
        );
        if (request !== lastRequest.current) return;
        onCompleted({
          result,
          spec: requestSpec,
          page: 1,
          pageSize: size,
          sort: requestSpec.sort,
        });
        setFacet(undefined);
        await cache.invalidateQueries({ queryKey: ["data-history"] });
      });
    },
    [tab, action, onCompleted, size, cache],
  );
  const autoStarted = useRef(false);
  useEffect(() => {
    if (!autoRun || autoStarted.current) return;
    autoStarted.current = true;
    onAutoRun();
    void run();
  }, [autoRun, onAutoRun, run]);
  function addFilter(node: FilterNode) {
    onChange({ ...tab, filters: [...tab.filters, { node, enabled: true }] });
  }
  function investigation(item: Investigation) {
    if (!item.kind) {
      const next = {
        ...tab,
        filters: [...tab.filters, { node: item.filter, enabled: true }],
      };
      onChange(next);
      void run(next);
      return;
    }
    const targetKind = kinds.find((k) => k.key === item.kind);
    onOpen(
      {
        mode: "api",
        kind: item.kind,
        dataTypes: item.dataType ? [item.dataType] : [],
        time: tab.spec.time,
        selector: tab.spec.selector
          ? { ...tab.spec.selector, deviceIds: [] }
          : { deviceIds: [] },
        filter: item.filter,
        sort: defaultSortForKind(targetKind),
      },
      undefined,
      true,
    );
  }
  const retry = () => {
    setDrawer("");
    setFacet(undefined);
    void run();
  };
  const expired = isExpired(events.error) || isExpired(timeline.error);
  const panel = (
    <FieldPanel
      fields={fields}
      columns={columns}
      onColumns={(columns) => onChange({ ...tab, columns })}
      onFacet={setFacet}
      hasResult={!!result && !stale}
      timeField={
        primaryTimeField(kind) ??
        (tab.spec.kind === "intel" ? "last_seen" : "event_time")
      }
    />
  );
  return (
    <>
      <div className="ds-tools">
        {(["fieldsHelp", "syntaxHelp", "history", "saved"] as const).map(
          (item) => (
            <Button
              size="sm"
              variant="ghost"
              key={item}
              onClick={() => setDrawer(item)}
            >
              {t("data." + item)}
            </Button>
          ),
        )}
      </div>
      <section className="card ds-query">
        <div className="ds-summary">
          <strong>
            {t("data.summary", {
              name: localized(
                kind?.data_types.find((d) => d.key === tab.spec.dataTypes?.[0])
                  ?.title ?? kind?.title,
                i18n.language,
                tab.spec.kind,
              ),
              time: timeName(tab.spec, t, i18n.language, kind?.time_semantics),
            })}
          </strong>
          <div>
            <Button
              size="icon"
              variant="ghost"
              aria-label={t("data.save")}
              disabled={!valid}
              onClick={() => setDrawer("save")}
            >
              <Save size={17} />
            </Button>
            <Button
              size="icon"
              variant="ghost"
              aria-label={t(collapsed ? "data.expand" : "data.collapse")}
              onClick={() => setCollapsed(!collapsed)}
            >
              {collapsed ? <ChevronDown size={17} /> : <ChevronUp size={17} />}
            </Button>
          </div>
        </div>
        <div hidden={collapsed} className="ds-query-body">
          <QuerySelectors
            tab={tab}
            kinds={kinds}
            sources={sources}
            limited={limited}
            matchedDevices={result?.matchedDevices}
            onChange={onChange}
          />
          <div className="ds-search-line">
            <SearchInput
              kind={tab.spec.kind}
              fields={fields}
              initialQ={tab.spec.q}
              chips={tab.filters}
              onChange={(filters) => onChange({ ...tab, filters })}
              onValid={setValid}
            />
            <Button
              onClick={() => void run()}
              disabled={!valid || action.pending || catalogPending}
            >
              <Search size={16} />
              {t("data.search")}
            </Button>
          </div>
          <div className="ds-toolbar">
            <Button size="sm" variant="ghost" onClick={() => setEditor(-1)}>
              <Plus size={14} />
              {t("data.addFilter")}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => setDrawer("processing")}
            >
              <Plus size={14} />
              {t("data.processing")}
            </Button>
          </div>
          <FilterChips
            fields={fields}
            chips={tab.filters}
            sources={selectedSources}
            onEdit={setEditor}
            onChange={(filters) => onChange({ ...tab, filters })}
          />
        </div>
        {collapsed && (
          <div className="ds-collapsed-action">
            <Button
              size="sm"
              onClick={() => void run()}
              disabled={!valid || action.pending}
            >
              {t("data.search")}
            </Button>
          </div>
        )}
      </section>
      {saved && (
        <p role="status" className="notice notice-success">
          {t("data.savedNotice")}
        </p>
      )}
      <ErrorNotice error={action.error} onRetry={retry} />
      {action.pending && <Loading />}
      {!limited && !catalogPending && !sources.length && (
        <p className="notice notice-warning">{t("data.noSources")}</p>
      )}
      {result ? (
        <>
          {result.partial && (
            <p className="notice notice-warning" role="status">
              {t("data.partial")}
            </p>
          )}
          <SourceBar
            sources={result.sources}
            onDetail={setSource}
            onAddFilter={(fieldKey) => {
              setFilterSeed({ field: fieldKey, op: "eq", value: "" });
              setEditor(-1);
            }}
          />
          {stale && (
            <p role="status" className="notice notice-warning">
              {t("data.stale")}
            </p>
          )}
          <SessionError
            error={timeline.error}
            onRetry={
              isExpired(timeline.error) ? retry : () => void timeline.refetch()
            }
          />
          {!expired && kind?.time_semantics !== "state" && timeline.data && (
            <Histogram
              key={result.id}
              timeline={timeline.data}
              onSelect={(time) => {
                const next = { ...tab, spec: { ...tab.spec, time } };
                onChange(next);
                void run(next);
              }}
            />
          )}
          <section className="card ds-result-card">
            <div className="ds-results-header">
              <div className="ds-toolbar">
                <Button
                  size="sm"
                  variant="ghost"
                  aria-label={t(
                    showFields ? "data.hideFields" : "data.showFields",
                  )}
                  className="ds-desktop-fields"
                  onClick={() => setShowFields(!showFields)}
                >
                  <PanelLeft size={15} />
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  className="ds-mobile-fields"
                  onClick={() => setDrawer("fields")}
                >
                  <PanelLeft size={15} />
                  {t("data.fieldPanel")}
                </Button>
                <h2>
                  {t("data.events")} ({result.basis.matched}
                  {result.basis.truncated ? "+" : ""})
                </h2>
              </div>
              <Button
                size="sm"
                variant="outline"
                disabled={stale}
                onClick={() => setDrawer("export")}
              >
                {t("data.export")}
              </Button>
            </div>
            <div
              className={`ds-result-grid ${showFields ? "" : "ds-fields-hidden"}`}
            >
              <aside className="ds-fields-desktop">{panel}</aside>
              <div className="ds-results-main">
                <BasisNotice basis={result.basis} />
                <SessionError
                  error={events.error}
                  onRetry={
                    isExpired(events.error)
                      ? retry
                      : () => void events.refetch()
                  }
                />
                {events.isPending ? (
                  <Loading />
                ) : (
                  !expired &&
                  events.data && (
                    <>
                      <ResultsTable
                        kind={(completed?.spec ?? tab.spec).kind}
                        kinds={kinds}
                        key={
                          result.id +
                          ":" +
                          page +
                          ":" +
                          JSON.stringify(resultSort)
                        }
                        rows={events.data.rows}
                        fields={fields}
                        columns={columns}
                        sort={resultSort}
                        onSort={(field) => {
                          const sort = [
                            {
                              field,
                              desc:
                                resultSort?.[0]?.field === field
                                  ? !resultSort[0].desc
                                  : false,
                            },
                          ];
                          onChange({
                            ...tab,
                            spec: {
                              ...tab.spec,
                              sort,
                            },
                          });
                          if (completed)
                            onCompleted({ ...completed, page: 1, sort });
                        }}
                        capabilities={capabilities}
                        permissions={me.permissions}
                        reason={t("data.responseReason", {
                          name: queryName(
                            completed?.spec ?? tab.spec,
                            kinds,
                            i18n.language,
                            t,
                          ),
                          summary: filterChips(completed?.spec.filter)
                            .map((c) =>
                              conditionLabel(c.node, fields, i18n.language, t),
                            )
                            .join(" AND "),
                        })}
                        onInvestigate={investigation}
                      />
                      <div className="ds-pagination">
                        <span>
                          {t("common.pagination", {
                            page,
                            total: events.data.total,
                          })}
                        </span>
                        <select
                          aria-label={t("common.rows")}
                          value={size}
                          onChange={(e) => {
                            paginate(1, Number(e.target.value));
                          }}
                        >
                          {[50, 100, 200].map((n) => (
                            <option key={n} value={n}>
                              {n}
                            </option>
                          ))}
                        </select>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={page === 1}
                          onClick={() => paginate(page - 1)}
                        >
                          {t("common.previous")}
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={page * size >= events.data.total}
                          onClick={() => paginate(page + 1)}
                        >
                          {t("common.next")}
                        </Button>
                      </div>
                    </>
                  )
                )}
                {!expired && tab.groups.length > 0 && (
                  <GroupCounts id={result.id} by={tab.groups} onRetry={retry} />
                )}
              </div>
            </div>
          </section>
        </>
      ) : (
        <EmptyState title={t("data.empty")} description={t("data.emptyHelp")} />
      )}
      {editor !== undefined && (
        <FilterEditor
          fields={fields}
          initial={
            editor >= 0
              ? tab.filters[editor].node
              : filterSeed
          }
          onClose={() => {
            setEditor(undefined);
            setFilterSeed(undefined);
          }}
          onSave={(node) => {
            setFilterSeed(undefined);
            onChange({
              ...tab,
              filters:
                editor < 0
                  ? [...tab.filters, { node, enabled: true }]
                  : tab.filters.map((c, i) =>
                      i === editor ? { ...c, node } : c,
                    ),
            });
          }}
        />
      )}
      {source && (
        <SourceDetail
          source={source}
          onClose={() => setSource(undefined)}
          onAddFilter={(fieldKey) => {
            setFilterSeed({ field: fieldKey, op: "eq", value: "" });
            setEditor(-1);
          }}
        />
      )}
      {facet && result && (
        <Facet
          id={result.id}
          field={facet}
          onFilter={(node) => {
            addFilter(node);
            setFacet(undefined);
            if (drawer === "fields") setDrawer("");
          }}
          onClose={() => setFacet(undefined)}
          onExpired={retry}
        />
      )}
      {(drawer === "history" || drawer === "saved") && (
        <QueryLibrary
          mode={drawer}
          userId={me.user.id}
          nameFor={(spec) => queryName(spec, kinds, i18n.language, t)}
          onRestore={onOpen}
          onClose={() => setDrawer("")}
        />
      )}
      {(drawer === "fieldsHelp" || drawer === "syntaxHelp") && kind && (
        <Reference kind={kind} mode={drawer} onClose={() => setDrawer("")} />
      )}
      {drawer === "save" && (
        <SaveQuery
          spec={spec}
          name={tab.name ?? name}
          onClose={() => setDrawer("")}
          onSaved={() => setSaved(true)}
        />
      )}
      {drawer === "export" && result && (
        <ExportDialog
          id={result.id}
          columns={columns}
          fields={fields}
          basis={result.basis}
          onClose={() => setDrawer("")}
          onRetry={retry}
        />
      )}
      {drawer === "processing" && (
        <Processing
          fields={fields}
          tab={tab}
          onChange={onChange}
          onClose={() => setDrawer("")}
          onColumns={() => setDrawer("fields")}
        />
      )}
      {drawer === "fields" && (
        <Dialog
          open
          drawer
          title={t("data.fieldPanel")}
          onOpenChange={(open) => {
            if (!open) setDrawer("");
          }}
        >
          {panel}
        </Dialog>
      )}
    </>
  );
}
