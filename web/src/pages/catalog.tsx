import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api, queryString } from "../lib/api";
import { useMe } from "../lib/auth";
import { localized } from "../lib/resources";
import {
  categories,
  allCatalog,
  catalogTitle,
  productVersion,
  verificationLevels,
  type CatalogEntry,
} from "../lib/catalog";
import type { Page } from "../lib/types";
import {
  Badge,
  EmptyState,
  ErrorNotice,
  Field,
  Input,
  Loading,
  useAction,
} from "../components/shared";
import { Button } from "../components/ui/button";
import { Dialog } from "../components/ui/dialog";

import { PackageContents } from "../components/package-contents";

type Filters = {
  group: string;
  keyword: string;
  category: string;
  vendor: string;
  productVersion: string;
  tier: string;
  verification: string;
  hasDatasets: string;
};
const emptyFilters: Filters = {
  group: "",
  keyword: "",
  category: "",
  vendor: "",
  productVersion: "",
  tier: "",
  verification: "",
  hasDatasets: "",
};
export function CatalogPage() {
  const { t, i18n } = useTranslation();
  const [filters, setFilters] = useState(emptyFilters),
    [page, setPage] = useState(1),
    [selected, setSelected] = useState<string>();
  const query = useQuery({
    queryKey: ["catalog", filters, page],
    queryFn: () =>
      api<Page<CatalogEntry>>(
        "/catalog" + queryString({ ...filters, page, pageSize: 20 }),
      ),
  });
  const options = useQuery({
    queryKey: ["catalog-options"], queryFn: allCatalog, staleTime: 60_000,
  });
  const vendors = new Map((options.data ?? []).map((entry) => [entry.vendor.id, entry.vendor]));
  const groups = [...new Map((options.data ?? []).map(entry => [entry.group.id, entry.group])).values()];
  const visible = (query.data?.items ?? []).filter(entry => !registeredOnly(entry));
  const displayedGroups = [...new Map(visible.map(entry => [entry.group.id, entry.group])).values()];
  const versions = [...new Set((options.data ?? [])
    .filter((entry) => !filters.vendor || entry.vendor.id === filters.vendor)
    .map((entry) => entry.productVersions))].filter(version => productVersion(version)).sort();
  const update = (key: keyof Filters, value: string) => {
    setFilters({ ...filters, [key]: value });
    setPage(1);
  };
  const select = (key: keyof Filters, values: string[], prefix: string) => (
    <Field label={t("catalog." + key)}>
      <select
        value={filters[key]}
        onChange={(event) => update(key, event.target.value)}
      >
        <option value="">{t("catalog.all")}</option>
        {values.map((value) => (
          <option key={value} value={value}>
            {t(prefix + value)}
          </option>
        ))}
      </select>
    </Field>
  );
  const hasActiveFilters = Object.values(filters).some(Boolean);
  return (
    <section className="section">
      <div className="catalog-toolbar">
        <p className="muted">{t("catalog.subtitle")}</p>
        <div className="catalog-toolbar-meta">
          {query.data && (
            <span className="muted">
              {t("common.pagination", { page, total: query.data.total })}
            </span>
          )}
          {hasActiveFilters && visible.length > 0 && (
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                setFilters(emptyFilters);
                setPage(1);
              }}
            >
              {t("catalog.clearFilters")}
            </Button>
          )}
        </div>
      </div>
      <div className="card catalog-filters">
        <Field label={t("catalog.keyword")}>
          <Input
            value={filters.keyword}
            onChange={(event) => update("keyword", event.target.value)}
          />
        </Field>
        <Field label={t("catalog.group")}>
          <select value={filters.group} onChange={event => update("group", event.target.value)}>
            <option value="">{t("catalog.all")}</option>
            {groups.map(group => <option value={group.id} key={group.id}>{localized(group.title, i18n.language, group.id)}</option>)}
          </select>
        </Field>
        {select("category", categories, "catalog.category.")}
        <Field label={t("catalog.vendor")}>
          <select value={filters.vendor} onChange={(event) => {
            setFilters({ ...filters, vendor: event.target.value, productVersion: "" }); setPage(1);
          }}>
            <option value="">{t("catalog.all")}</option>
            {[...vendors.values()].map((vendor) => <option key={vendor.id} value={vendor.id}>{localized(vendor.title, i18n.language, vendor.id)}</option>)}
          </select>
        </Field>
        <Field label={t("catalog.productVersion")}>
          <select value={filters.productVersion} onChange={(event) => update("productVersion",event.target.value)}>
            <option value="">{t("catalog.all")}</option>
            {versions.map((version) => <option key={version} value={version}>{productVersion(version)}</option>)}
          </select>
        </Field>
        {select("tier", ["builtin", "optional"], "catalog.tier.")}
        {select("verification", verificationLevels, "catalog.verification.")}
        {select("hasDatasets", ["true", "false"], "catalog.hasDatasets.")}
      </div>
      <ErrorNotice error={query.error ?? options.error} onRetry={() => { void query.refetch(); void options.refetch(); }} />
      {query.isPending && !query.error && !options.error && <Loading />}
      {query.data && (
        <>
          {displayedGroups.map(group => <section className="catalog-group" key={group.id} aria-label={localized(group.title, i18n.language, group.id)}>
          <h2>{localized(group.title, i18n.language, group.id)}</h2>
          <div className="catalog-grid">
            {visible.filter(entry => entry.group.id === group.id).map((entry) => (
              <article className="card catalog-card" key={entry.id}>
                <header>
                  <div className="catalog-card-top">
                    <h2>
                      {catalogTitle(entry, i18n.language)}
                    </h2>
                    {!registeredOnly(entry) && (
                      <Badge tone={entry.installed ? "good" : "neutral"}>
                        {t(
                          entry.installed
                            ? "catalog.installed"
                            : entry.installedVersions.length
                              ? "catalog.olderInstalled"
                              : "catalog.notInstalled",
                        )}
                      </Badge>
                    )}
                  </div>
                  {!registeredOnly(entry) && (
                    <span className="catalog-version">
                      {localized(entry.vendor.title, i18n.language, entry.vendor.id)} ·{" "}
                      {t("catalog.category." + entry.category)} ·{" "}
                      <code>{t("catalog.packageVersion", { version: entry.version })}</code>
                    </span>
                  )}
                </header>
                <CatalogBadges entry={entry} hideInstall />
                <ClassificationProgress entry={entry} />
                <PackageContents datasets={entry.datasets} capabilities={entry.support?.capabilities ?? []} />
                {!registeredOnly(entry) && <p>
                  {t("catalog.counts", {
                    operations: entry.operationCount,
                    capabilities: entry.capabilityCount,
                    datasets: entry.datasetCount,
                  })}
                </p>}
                {entry.canUpgrade && (
                  <p className="muted">{t("catalog.upgradeHelp")}</p>
                )}
                <div className="actions">
                  <Button
                    variant="outline"
                    aria-label={t("catalog.view", {
                      name: catalogTitle(entry, i18n.language),
                    })}
                    onClick={() => setSelected(entry.id)}
                  >
                    {t("common.details")}
                  </Button>
                  <InstallAction entry={entry} />
                </div>
              </article>
            ))}
          </div>
          </section>)}
          {visible.length === 0 && (
            <EmptyState
              title={t("catalog.empty")}
              description={t("catalog.emptyHelp")}
            >
              <Button
                variant="outline"
                onClick={() => {
                  setFilters(emptyFilters);
                  setPage(1);
                }}
              >
                {t("catalog.clearFilters")}
              </Button>
            </EmptyState>
          )}
          <div className="pagination">
            <span className="muted">
              {t("common.pagination", { page, total: query.data.total })}
            </span>
            <div className="actions">
              <Button
                variant="outline"
                disabled={page === 1}
                onClick={() => setPage(page - 1)}
              >
                {t("common.previous")}
              </Button>
              <Button
                variant="outline"
                disabled={page * 20 >= query.data.total}
                onClick={() => setPage(page + 1)}
              >
                {t("common.next")}
              </Button>
            </div>
          </div>
        </>
      )}
      {selected && (
        <CatalogDetail id={selected} onClose={() => setSelected(undefined)} />
      )}
    </section>
  );
}
function registeredOnly(entry: CatalogEntry) {
  return entry.status === "deferred" || entry.installable === false;
}
function CatalogBadges({
  entry,
  hideInstall = false,
}: {
  entry: CatalogEntry;
  hideInstall?: boolean;
}) {
  const { t, i18n } = useTranslation();
  if (registeredOnly(entry)) return <div className="catalog-badges">
    <Badge tone="warning">{t("catalog.deferred")}</Badge>
    <p className="muted">{t("catalog.registeredOnly")}</p>
  </div>;
  const verificationTone: "good" | "neutral" | "warning" =
    entry.verification === "none"
      ? "warning"
      : ["octobus-impl", "flocks", "first-party"].includes(entry.verification)
        ? "neutral"
        : "good";
  return (
    <div className="catalog-badges">
      {entry.tags.filter((tag) => entry.tagTitles?.[tag]).map((tag) => (
        <Badge key={tag} tone="neutral">{localized(entry.tagTitles?.[tag], i18n.language)}</Badge>
      ))}
      <Badge tone={entry.tier === "builtin" ? "good" : "neutral"}>
        {t("catalog.tier." + entry.tier)}
      </Badge>
      <span className="catalog-evidence" role="group" aria-label={t("catalog.evidence")}>
        {entry.sources.map((source) => <Badge key={source} tone="neutral">{t("catalog.sourceBadge", { source: t("catalog.source." + source) })}</Badge>)}
        <Badge tone={verificationTone}>
          {entry.deviceVersions?.length ? t("catalog.deviceVersions", { versions: entry.deviceVersions.join(", ") }) : t("catalog.verificationBadge", { level: t("catalog.verification." + entry.verification) })}
        </Badge>
      </span>
      {!hideInstall && (
        <Badge tone={entry.installed ? "good" : "neutral"}>
          {t(
            entry.installed
              ? "catalog.installed"
              : entry.installedVersions.length
                ? "catalog.olderInstalled"
                : "catalog.notInstalled",
          )}
        </Badge>
      )}
      {entry.canUpgrade && (
        <Badge tone="warning">{t("catalog.upgradeAvailable")}</Badge>
      )}
    </div>
  );
}
function InstallAction({ entry }: { entry: CatalogEntry }) {
  const { t } = useTranslation(),
    me = useMe(),
    cache = useQueryClient(),
    state = useAction();
  if (registeredOnly(entry) || !me.permissions.includes("package:import") || entry.installed)
    return null;
  return (
    <div className="catalog-install">
      <ErrorNotice error={state.error} />
      <Button
        disabled={state.pending}
        onClick={() =>
          void state.run(async () => {
            await api(
              "/catalog/" + encodeURIComponent(entry.id) + "/install",
              "POST",
              {},
            );
            await Promise.all([
              cache.invalidateQueries({ queryKey: ["catalog"] }),
              cache.invalidateQueries({
                queryKey: ["catalog-detail", entry.id],
              }),
              cache.invalidateQueries({ queryKey: ["packages"] }),
            ]);
          })
        }
      >
        {t(
          state.pending
            ? "common.loading"
            : entry.canUpgrade
              ? "catalog.upgrade"
              : "catalog.install",
        )}
      </Button>
    </div>
  );
}
function CatalogDetail({ id, onClose }: { id: string; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: ["catalog-detail", id],
    queryFn: () => api<CatalogEntry>("/catalog/" + encodeURIComponent(id)),
  });
  const entry = query.data;
  return (
    <Dialog
      open
      drawer
      title={
        entry
          ? catalogTitle(entry, i18n.language)
          : t("catalog.details")
      }
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
      {query.isPending && <Loading />}
      {entry && (
        <div className="section">
          <CatalogBadges entry={entry} />
          {registeredOnly(entry) ? <DeferredDetails entry={entry} /> : <>
          <p>
            {t("catalog.counts", {
              operations: entry.operationCount,
              capabilities: entry.capabilityCount,
              datasets: entry.datasetCount,
            })}
          </p>
          <dl className="catalog-metadata">
            <dt>{t("catalog.version")}</dt>
            <dd>{entry.version}</dd>
            <dt>{t("catalog.productVersion")}</dt>
            <dd>{productVersion(entry.productVersions) || t('catalog.versionUnspecified')}</dd>
            <dt>{t("catalog.vendor")}</dt>
            <dd>
              {localized(entry.vendor.title, i18n.language, entry.vendor.id)}
            </dd>
            <dt>{t("catalog.product")}</dt>
            <dd>
              {localized(entry.product.title, i18n.language, entry.product.id)}
            </dd>
            <dt>{t("catalog.sources")}</dt>
            <dd>{entry.sources.map((source) => t("catalog.source." + source)).join(", ") || t("common.none")}</dd>
            <dt>{t("catalog.mock")}</dt>
            <dd>{entry.mock || t("common.none")}</dd>
            {entry.verificationNote && <><dt>{t("support.evidence")}</dt><dd>{localized(entry.verificationNote, i18n.language)}</dd></>}
            {entry.limitations && <><dt>{t("support.limitations")}</dt><dd>{localized(entry.limitations, i18n.language)}</dd></>}
            <dt>{t("catalog.installedVersions")}</dt>
            <dd>
              {entry.installedVersions.length
                ? entry.installedVersions.map((version) => (
                    <Link key={version.id} to={"/packages/" + version.id}>
                      {version.name ? version.name + "@" : ""}
                      {version.version}
                    </Link>
                  ))
                : t("common.none")}
            </dd>
          </dl>
          {entry.canUpgrade && (
            <p className="muted">{t("catalog.upgradeHelp")}</p>
          )}
          <InstallAction entry={entry} />
          <PackageContents datasets={entry.datasets} capabilities={entry.support?.capabilities ?? []} />
          <section className="resource-stack">
            {entry.datasets.filter(dataset => dataset.fieldSource).map(dataset => <p key={dataset.id} className="hint">
              {dataset.id}: {t("catalog.verification." + dataset.fieldSource)}
              {!!dataset.deviceVersions?.length && <span> · {t("catalog.deviceVersions", {versions: dataset.deviceVersions.join(", ")})}</span>}
            </p>)}
          </section>
          <section>
            <h3>{t("catalog.readme")}</h3>
            <pre className="catalog-readme">
              {entry.readme || t("catalog.noReadme")}
            </pre>
          </section>
          </>}
        </div>
      )}
    </Dialog>
  );
}

function ClassificationProgress({ entry }: { entry: CatalogEntry }) {
  const { t } = useTranslation();
  if (registeredOnly(entry) || !entry.classification) return null;
  const coverage = Math.round(entry.classification.coverage);
  const confirmed = Math.round(entry.classification.confirmedCoverage);
  if (coverage === 100 && confirmed === 100) return null;
  return <p className="muted">{t("catalog.classification", { coverage, confirmed })}</p>;
}

function DeferredDetails({ entry }: { entry: CatalogEntry }) {
  const { t, i18n } = useTranslation();
  return <dl className="catalog-metadata">
    <dt>{t("catalog.vendor")}</dt><dd>{localized(entry.vendor.title, i18n.language, entry.vendor.id)}</dd>
    <dt>{t("catalog.product")}</dt><dd>{localized(entry.product.title, i18n.language, entry.product.id)}</dd>
    {entry.productVersions && <><dt>{t("catalog.productVersion")}</dt><dd>{productVersion(entry.productVersions) || t('catalog.versionUnspecified')}</dd></>}
    <dt>{t("catalog.deferredReason")}</dt><dd>{localized(entry.deferredReason, i18n.language)}</dd>
    <dt>{t("catalog.sourceRefs")}</dt><dd><ul>{entry.sourceRefs?.map(source => <li key={source} className="break-all">{source}</li>)}</ul></dd>
  </dl>;
}
