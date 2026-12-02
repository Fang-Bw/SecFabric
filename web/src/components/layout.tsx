import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation, useNavigate, Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import * as Dropdown from "@radix-ui/react-dropdown-menu";
import {
  ChevronDown,
  Globe,
  KeyRound,
  Menu,
  Moon,
  Search,
  Shield,
  ShieldCheck,
  Sun,
  UserRound,
  Upload,
} from "lucide-react";
import { visibleNavigation } from "../lib/navigation";
import type { Items } from "../lib/types";
import type { Change } from "../lib/governance";
import { useMe } from "../lib/auth";
import { api } from "../lib/api";
import { Button } from "./ui/button";
import { CommandPalette } from "./command-palette";
import { ErrorBoundary } from "./error-boundary";
import { ErrorNotice, useAction } from "./shared";
export { navigation } from "../lib/navigation";
function readCollapsed(userId: number): string[] {
  try {
    const saved: unknown = JSON.parse(
      localStorage.getItem(`secfabric-nav-${userId}`) ?? "[]",
    );
    return Array.isArray(saved)
      ? saved.filter((value): value is string => typeof value === "string")
      : [];
  } catch {
    return [];
  }
}
export function Layout() {
  const { t, i18n } = useTranslation(),
    me = useMe(),
    location = useLocation(),
    navigate = useNavigate(),
    cache = useQueryClient(),
    state = useAction();
  const [command, setCommand] = useState(false),
    [mobile, setMobile] = useState(false),
    [dark, setDark] = useState(
      () => localStorage.getItem("secfabric-theme") === "dark",
    );
  const items = visibleNavigation(me.permissions);
  const [collapse, setCollapse] = useState(() => ({
    userId: me.user.id,
    groups: readCollapsed(me.user.id),
  }));
  const collapsed =
    collapse.userId === me.user.id
      ? collapse.groups
      : readCollapsed(me.user.id);
  const toggleGroup = (group: string) => {
    const groups = collapsed.includes(group)
      ? collapsed.filter((value) => value !== group)
      : [...collapsed, group];
    setCollapse({ userId: me.user.id, groups });
    try {
      localStorage.setItem(
        `secfabric-nav-${me.user.id}`,
        JSON.stringify(groups),
      );
    } catch {
      /* Navigation remains usable when storage is unavailable. */
    }
  };
  const pending = useQuery({
    queryKey: ["approvals"],
    queryFn: () => api<Items<Change>>("/approvals?status=pending"),
    enabled: me.permissions.includes("change:approve"),
    refetchInterval: 5000,
  });
  const pendingCount = me.permissions.includes("change:approve")
    ? (pending.data?.items?.length ?? 0)
    : 0;
  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
    localStorage.setItem("secfabric-theme", dark ? "dark" : "light");
  }, [dark]);
  useEffect(() => {
    const handle = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setCommand((open) => !open);
      }
    };
    window.addEventListener("keydown", handle);
    return () => window.removeEventListener("keydown", handle);
  }, []);
  const actions = [
    {
      path: "/response?capability=network.block_ip",
      label: "command.block",
      icon: Shield,
      permission: "change:create",
    },
    {
      path: "/query",
      label: "command.query",
      icon: Search,
      permission: "query:execute",
    },
    {
      path: "/packages?tab=import",
      label: "command.import",
      icon: Upload,
      permission: "package:import",
    },
  ]
    .filter((item) => me.permissions.includes(item.permission))
    .map((item) => ({ ...item, label: t(item.label) }));
  const destinations = [
    ...items,
    { path: "/profile", label: "profile", icon: UserRound },
  ].map((item) => ({ ...item, label: t("nav." + item.label) }));
  const goto = (path: string) => {
    setCommand(false);
    setMobile(false);
    navigate(path);
  };
  return (
    <div className="app-shell">
      {mobile && (
        <button
          className="sidebar-backdrop"
          aria-label={t("common.close")}
          onClick={() => setMobile(false)}
        />
      )}
      <aside className={`sidebar ${mobile ? "sidebar-open" : ""}`}>
        <Link to="/" className="brand">
          <span className="brand-icon">
            <ShieldCheck size={21} />
          </span>
          <span>{t("brand")}</span>
        </Link>
        <nav aria-label={t("nav.navigation")}>
          {[...new Set(items.map((item) => item.group))].map((group) => {
            const children = items.filter((item) => item.group === group);
            if (!children.length) return null;
            const expanded = !collapsed.includes(group);
            return (
              <div className="nav-group" key={group || "overview"}>
                {group && (
                  <button
                    type="button"
                    className="nav-group-label nav-group-toggle"
                    aria-expanded={expanded}
                    aria-controls={`nav-${group}`}
                    onClick={() => toggleGroup(group)}
                  >
                    {t("nav.group." + group)}
                    <ChevronDown
                      size={14}
                      className={expanded ? "" : "nav-collapsed"}
                    />
                  </button>
                )}
                {(expanded || !group) && (
                  <div id={group ? `nav-${group}` : undefined}>
                    {children.map((item) => (
                      <NavLink
                        end={item.path === "/"}
                        to={item.path}
                        key={item.path}
                        onClick={() => setMobile(false)}
                        className={({ isActive }) =>
                          `nav-item ${isActive ? "nav-active" : ""}`
                        }
                      >
                        <item.icon size={17} />
                        <span>{t("nav." + item.label)}</span>
                        {item.path === "/changes" && pendingCount > 0 && (
                          <span
                            className="nav-badge"
                            aria-label={t("nav.pendingCount", {
                              count: pendingCount,
                            })}
                          >
                            {pendingCount}
                          </span>
                        )}
                      </NavLink>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </nav>
        <div className="sidebar-footer">
          <span>{t("brand.tagline")}</span>
        </div>
      </aside>
      <div className="main-shell">
        <header className="topbar">
          <Button
            variant="ghost"
            size="icon"
            className="mobile-menu"
            aria-label={t("nav.openMenu")}
            onClick={() => setMobile(true)}
          >
            <Menu size={20} />
          </Button>
          <Button
            variant="ghost"
            className="command-trigger"
            onClick={() => setCommand(true)}
          >
            <Search size={17} />
            <span>{t("nav.search")}</span>
            <kbd>⌘ K</kbd>
          </Button>
          <div className="topbar-actions">
            <Button
              variant="ghost"
              size="icon"
              aria-label={t("common.language")}
              onClick={() =>
                void i18n.changeLanguage(
                  i18n.language === "en" ? "zh-CN" : "en",
                )
              }
            >
              <Globe size={18} />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              aria-label={t("common.theme")}
              onClick={() => setDark((value) => !value)}
            >
              {dark ? <Sun size={18} /> : <Moon size={18} />}
            </Button>
            <Dropdown.Root>
              <Dropdown.Trigger asChild>
                <Button
                  variant="ghost"
                  className="account-trigger"
                  aria-label={t("common.userMenu")}
                >
                  <span className="avatar">
                    {me.user.username.slice(0, 1).toUpperCase()}
                  </span>
                  <span>{me.user.displayName || me.user.username}</span>
                  <ChevronDown size={14} />
                </Button>
              </Dropdown.Trigger>
              <Dropdown.Portal>
                <Dropdown.Content className="dropdown-content" align="end">
                  <Dropdown.Label className="dropdown-label">
                    {me.user.username}
                  </Dropdown.Label>
                  <Dropdown.Item
                    className="dropdown-item"
                    onSelect={() => navigate("/profile")}
                  >
                    <UserRound size={16} />
                    {t("nav.profile")}
                  </Dropdown.Item>
                  <Dropdown.Item
                    className="dropdown-item"
                    onSelect={() => navigate("/change-password")}
                  >
                    <KeyRound size={16} />
                    {t("auth.change")}
                  </Dropdown.Item>
                  <Dropdown.Separator className="dropdown-separator" />
                  <Dropdown.Item
                    className="dropdown-item danger-text"
                    disabled={state.pending}
                    onSelect={() =>
                      void state.run(async () => {
                        await api("/auth/logout", "POST");
                        cache.clear();
                        navigate("/login", { replace: true });
                      })
                    }
                  >
                    {t("common.logout")}
                  </Dropdown.Item>
                </Dropdown.Content>
              </Dropdown.Portal>
            </Dropdown.Root>
          </div>
        </header>
        <main className="page-content">
          <ErrorNotice error={state.error} />
          <ErrorBoundary key={location.pathname}>
            <Outlet />
          </ErrorBoundary>
        </main>
      </div>
      {command && (
        <CommandPalette
          actions={actions}
          destinations={destinations}
          onClose={() => setCommand(false)}
          onSelect={goto}
        />
      )}
    </div>
  );
}
