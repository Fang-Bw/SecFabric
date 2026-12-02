import { CatalogPage } from "./catalog";
import { type ReactNode } from "react";
import {
  Navigate,
  useLocation,
  useNavigate,
  useParams,
} from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useMe } from "../lib/auth";
import { visibleTabs, type MergedPageName } from "../lib/navigation";
import { EmbeddedPageContext, PageHeader } from "../components/shared";
import { PackagesPage, PackageImportPage } from "./packages";
import { CapabilitiesPage } from "./capabilities";
import { ChangesPage, ApprovalsPage } from "./changes";
import {
  ProtectedPage,
  GuardrailsPage,
  WebhooksPage,
} from "./governance-settings";
import { UsersPage } from "./users";
import { RolesPage } from "./roles";
import { TokensPage } from "./tokens";
import { APIDocsPage } from "./api-docs";
import { AccessDenied, ComingSoon } from "./home";

const bodies: Record<MergedPageName, Record<string, ReactNode>> = {
  packages: {
    installed: <PackagesPage />,
    catalog: <CatalogPage />,
    import: <PackageImportPage />,
    capabilities: <CapabilitiesPage />,
  },
  changes: { pending: <ApprovalsPage />, all: <ChangesPage /> },
  policies: { protected: <ProtectedPage />, guardrails: <GuardrailsPage /> },
  iam: { users: <UsersPage />, roles: <RolesPage /> },
  openapi: { tokens: <TokensPage />, docs: <APIDocsPage /> },
  settings: { webhooks: <WebhooksPage />, about: <ComingSoon label="about" /> },
};
export function MergedPage({ page }: { page: MergedPageName }) {
  const { t } = useTranslation(),
    me = useMe(),
    location = useLocation(),
    navigate = useNavigate();
  const tabs = visibleTabs(page, me.permissions);
  const search = new URLSearchParams(location.search);
  const selected = tabs.find((tab) => tab.id === search.get("tab")) ?? tabs[0];
  if (!selected) return <AccessDenied />;
  const destination = (tab: string) => {
    const params = new URLSearchParams(location.search);
    params.set("tab", tab);
    return {
      pathname: location.pathname,
      search: `?${params}`,
      hash: location.hash,
    };
  };
  if (search.get("tab") !== selected.id)
    return <Navigate to={destination(selected.id)} replace />;
  return (
    <>
      <PageHeader title={t("nav." + page)} />
      <div className="merged-tabs" role="tablist" aria-label={t("nav." + page)}>
        {tabs.map((tab) => (
          <button
            type="button"
            role="tab"
            key={tab.id}
            id={`tab-${tab.id}`}
            aria-selected={selected.id === tab.id}
            tabIndex={selected.id === tab.id ? 0 : -1}
            onKeyDown={(event) => {
              const index = tabs.findIndex((item) => item.id === tab.id);
              let next = -1;
              switch (event.key) {
                case "Home":
                  next = 0;
                  break;
                case "End":
                  next = tabs.length - 1;
                  break;
                case "ArrowRight":
                  next = (index + 1) % tabs.length;
                  break;
                case "ArrowLeft":
                  next = (index + tabs.length - 1) % tabs.length;
                  break;
              }
              if (next < 0) return;
              event.preventDefault();
              document.getElementById(`tab-${tabs[next].id}`)?.focus();
              navigate(destination(tabs[next].id));
            }}
            aria-controls={`panel-${page}`}
            onClick={() => navigate(destination(tab.id))}
          >
            {t(tab.label)}
          </button>
        ))}
      </div>
      <div
        role="tabpanel"
        id={`panel-${page}`}
        aria-labelledby={`tab-${selected.id}`}
      >
        <EmbeddedPageContext.Provider value={true}>
          {bodies[page][selected.id]}
        </EmbeddedPageContext.Provider>
      </div>
    </>
  );
}
export function LegacyRedirect({ path, tab }: { path: string; tab?: string }) {
  const location = useLocation(),
    params = useParams();
  const search = new URLSearchParams(location.search);
  if (tab) search.set("tab", tab);
  const target = path.replace(":id", encodeURIComponent(params.id ?? ""));
  return (
    <Navigate
      replace
      to={{
        pathname: target,
        search: search.toString() ? `?${search}` : "",
        hash: location.hash,
      }}
    />
  );
}
