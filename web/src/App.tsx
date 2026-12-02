import { useEffect, lazy, Suspense, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Routes, Route } from "react-router-dom";
import "./lib/i18n";
import { Loading } from "./components/shared";
import { ErrorBoundary } from "./components/error-boundary";
import { RequireAuth, useMe } from "./lib/auth";
import { Layout } from "./components/layout";
import { LoginPage, ChangePasswordPage } from "./pages/auth";
import { HomePage, ComingSoon, AccessDenied } from "./pages/home";
import { MergedPage, LegacyRedirect } from "./pages/merged";
import {
  legacyDestinations,
  pageTabs,
  type MergedPageName,
} from "./lib/navigation";
import { UserDetailPage } from "./pages/users";

import { ProfilePage } from "./pages/profile";

import { AuditPage } from "./pages/audit";
import { PackagePage } from "./pages/packages";
import { DevicesPage, DevicePage, DeviceWizardPage } from "./pages/devices";
import { QueryPage } from "./pages/query";

import { DispatchRulesPage, DispatchRecordsPage } from "./pages/dispatch";
import { ResponsePage } from "./pages/response";
import { ChangePage } from "./pages/changes";
const DataSearchPage = lazy(() => import("./data-search/workspace"));
function Guard({
  permission,
  children,
}: {
  permission?: string | string[];
  children: ReactNode;
}) {
  const me = useMe();
  const allowed =
    !permission ||
    (typeof permission === "string" ? [permission] : permission).some((value) =>
      me.permissions.includes(value),
    );
  return allowed ? children : <AccessDenied />;
}
export default function App() {
  const { i18n } = useTranslation();
  useEffect(() => {
    document.documentElement.classList.toggle(
      "dark",
      localStorage.getItem("secfabric-theme") === "dark",
    );
  }, []);
  useEffect(() => {
    document.documentElement.lang = i18n.language;
    localStorage.setItem("secfabric-language", i18n.language);
  }, [i18n.language]);
  return (
    <ErrorBoundary>
      <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<RequireAuth />}>
        <Route path="/change-password" element={<ChangePasswordPage />} />
        <Route element={<Layout />}>
          <Route index element={<HomePage />} />
          <Route
            path="/data-search"
            element={
              <Guard permission="data:search">
                <Suspense fallback={<Loading />}>
                  <DataSearchPage />
                </Suspense>
              </Guard>
            }
          />
          <Route
            path="/response"
            element={
              <Guard permission="change:create">
                <ResponsePage />
              </Guard>
            }
          />
          <Route
            path="/changes/:id"
            element={
              <Guard permission={["change:read", "change:approve"]}>
                <ChangePage />
              </Guard>
            }
          />
          <Route path="/dispatch-rules" element={<Guard permission="dispatch:read"><DispatchRulesPage /></Guard>} />
          <Route path="/dispatch-records" element={<Guard permission="dispatch:read"><DispatchRecordsPage /></Guard>} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route
            path="/iam/users/:id"
            element={
              <Guard permission="user:manage">
                <UserDetailPage />
              </Guard>
            }
          />
          <Route
            path="/audit"
            element={
              <Guard permission="audit:read">
                <AuditPage />
              </Guard>
            }
          />
          <Route
            path="/packages/:id"
            element={
              <Guard permission="package:read">
                <PackagePage />
              </Guard>
            }
          />
          <Route
            path="/devices"
            element={
              <Guard permission="device:read">
                <DevicesPage />
              </Guard>
            }
          />
          <Route
            path="/devices/new"
            element={
              <Guard permission="device:write">
                <DeviceWizardPage />
              </Guard>
            }
          />
          <Route
            path="/devices/:id/edit"
            element={
              <Guard permission="device:write">
                <DeviceWizardPage />
              </Guard>
            }
          />
          <Route
            path="/devices/:id"
            element={
              <Guard permission="device:read">
                <DevicePage />
              </Guard>
            }
          />
          <Route
            path="/query"
            element={
              <Guard permission="query:execute">
                <QueryPage />
              </Guard>
            }
          />
          {Object.keys(pageTabs).map((page) => (
            <Route
              key={page}
              path={"/" + page}
              element={<MergedPage page={page as MergedPageName} />}
            />
          ))}
          {Object.entries(legacyDestinations).map(([path, target]) => (
            <Route
              key={path}
              path={path}
              element={<LegacyRedirect {...target} />}
            />
          ))}
          <Route
            path="/users/:id"
            element={<LegacyRedirect path="/iam/users/:id" />}
          />
          <Route path="*" element={<ComingSoon label="home" />} />
        </Route>
      </Route>
    </Routes>
    </ErrorBoundary>
  );
}
