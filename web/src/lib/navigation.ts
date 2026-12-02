import {
  BookOpen,
  Boxes,
  Database,
  FileCheck2,
  Fingerprint,
  History,
  Home,
  Layers3,
  Route,
  Search,
  Settings2,
  Shield,
  Users,
  Zap,
} from "lucide-react";

export const pageTabs = {
  packages: [
    { id: "installed", label: "tabs.installed", permission: "package:read" },
    { id: "catalog", label: "tabs.catalog", permission: "package:read" },
    { id: "import", label: "command.import", permission: "package:import" },
    {
      id: "capabilities",
      label: "nav.capabilities",
      permission: "query:execute",
    },
  ],
  changes: [
    { id: "pending", label: "tabs.pending", permission: "change:approve" },
    { id: "all", label: "tabs.allChanges", permission: "change:read" },
  ],
  policies: [
    { id: "protected", label: "nav.protected", permission: "protected:manage" },
    {
      id: "guardrails",
      label: "nav.guardrails",
      permission: "settings:manage",
    },
  ],
  iam: [
    { id: "users", label: "nav.users", permission: "user:manage" },
    { id: "roles", label: "nav.roles", permission: "role:manage" },
  ],
  openapi: [
    { id: "tokens", label: "nav.tokens", permission: "token:manage" },
    { id: "docs", label: "nav.api" },
  ],
  settings: [
    { id: "webhooks", label: "nav.webhooks", permission: "settings:manage" },
    { id: "about", label: "nav.about" },
  ],
} satisfies Record<
  string,
  { id: string; label: string; permission?: string }[]
>;
export type MergedPageName = keyof typeof pageTabs;
export const canAccess = (
  permissions: string[],
  item: { permission?: string },
) => !item.permission || permissions.includes(item.permission);
export const visibleTabs = (page: MergedPageName, permissions: string[]) =>
  pageTabs[page].filter((tab) => canAccess(permissions, tab));
export const navigation = [
  { path: "/", label: "home", icon: Home, group: "" },
  {
    path: "/data-search",
    label: "dataSearch",
    icon: Database,
    group: "data",
    permission: "data:search",
  },
  {
    path: "/query",
    label: "query",
    icon: Search,
    group: "data",
    permission: "query:execute",
  },
  {
    path: "/response",
    label: "response",
    icon: Zap,
    group: "response",
    permission: "change:create",
  },
  {
    path: "/changes",
    label: "changes",
    icon: FileCheck2,
    group: "response",
    page: "changes",
  },
  { path: "/dispatch-rules", label: "dispatchRules", icon: Route, group: "response", permission: "dispatch:read" },
  { path: "/dispatch-records", label: "dispatchRecords", icon: History, group: "response", permission: "dispatch:read" },
  {
    path: "/policies",
    label: "policies",
    icon: Shield,
    group: "response",
    page: "policies",
  },
  {
    path: "/devices",
    label: "devices",
    icon: Layers3,
    group: "devices",
    permission: "device:read",
  },
  {
    path: "/packages",
    label: "packages",
    icon: Boxes,
    group: "devices",
    page: "packages",
  },
  { path: "/iam", label: "iam", icon: Users, group: "system", page: "iam" },
  {
    path: "/openapi",
    label: "openapi",
    icon: BookOpen,
    group: "system",
    page: "openapi",
  },
  {
    path: "/audit",
    label: "audit",
    icon: Fingerprint,
    group: "system",
    permission: "audit:read",
  },
  {
    path: "/settings",
    label: "settings",
    icon: Settings2,
    group: "system",
    page: "settings",
  },
] satisfies {
  path: string;
  label: string;
  icon: typeof Home;
  group: string;
  permission?: string;
  page?: MergedPageName;
}[];
export const visibleNavigation = (permissions: string[]) =>
  navigation.filter((item) =>
    item.page
      ? visibleTabs(item.page, permissions).length > 0
      : canAccess(permissions, item),
  );
export const legacyDestinations: Record<string, { path: string; tab: string }> =
  {
    "/approvals": { path: "/changes", tab: "pending" },
    "/capabilities": { path: "/packages", tab: "capabilities" },
    "/protected": { path: "/policies", tab: "protected" },
    "/guardrails": { path: "/policies", tab: "guardrails" },
    "/users": { path: "/iam", tab: "users" },
    "/roles": { path: "/iam", tab: "roles" },
    "/tokens": { path: "/openapi", tab: "tokens" },
    "/api-docs": { path: "/openapi", tab: "docs" },
    "/webhooks": { path: "/settings", tab: "webhooks" },
    "/about": { path: "/settings", tab: "about" },
    "/packages/import": { path: "/packages", tab: "import" },
  };
