import {
  render,
  screen,
  within,
  waitFor,
  cleanup,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter, useLocation } from "react-router-dom";
import { beforeEach, afterEach, expect, it, vi } from "vitest";
import App from "../App";
import i18n from "../lib/i18n";

let permissions: string[],
  userId = 1;
const requests: string[] = [];
function Location() {
  const l = useLocation();
  return (
    <output data-testid="location">
      {l.pathname}
      {l.search}
      {l.hash}
    </output>
  );
}
function mount(path = "/settings?tab=about") {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const result = render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[path]}>
        <App />
        <Location />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return { ...result, user: userEvent.setup() };
}
beforeEach(async () => {
  permissions = [];
  userId = 1;
  requests.length = 0;
  localStorage.clear();
  await i18n.changeLanguage("en");
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input);
      requests.push(path);
      if (path.includes("/auth/me"))
        return Response.json({
          user: {
            id: userId,
            username: "test",
            displayName: "Test",
            mustChangePassword: false,
          },
          permissions,
          scope: { all: true, selectors: [] },
        });
      return Response.json({ items: [], total: 0, page: 1, pageSize: 20 });
    }),
  );
});
afterEach(() => vi.unstubAllGlobals());
it.each([
  [
    "viewer",
    ["device:read", "package:read", "query:execute", "change:read"],
    ["Data queries", "Response control", "Device management", "System"],
  ],
  [
    "operator",
    ["change:create", "change:read"],
    ["Response control", "System"],
  ],
  ["approver", ["change:approve"], ["Response control", "System"]],
  ["partial", ["role:manage"], ["System"]],
])("groups navigation for %s", async (_role, allowed, groups) => {
  permissions = allowed;
  mount();
  const nav = await screen.findByRole("navigation", {
    name: "Main navigation",
  });
  expect(
    within(nav)
      .getAllByRole("button")
      .map((b) => b.textContent),
  ).toEqual(groups);
  expect(
    within(nav).queryByRole("link", { name: "Approvals" }),
  ).not.toBeInTheDocument();
});
it("defaults and falls back to an accessible tab without requesting forbidden resources", async () => {
  permissions = ["role:manage"];
  mount("/iam?tab=users&search=alice#saved");
  expect(await screen.findByRole("tab", { name: "Roles" })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  expect(screen.queryByRole("tab", { name: "Users" })).not.toBeInTheDocument();
  expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
  await waitFor(() =>
    expect(screen.getByTestId("location")).toHaveTextContent(
      "/iam?tab=roles&search=alice#saved",
    ),
  );
  expect(requests.some((p) => p.endsWith("/users"))).toBe(false);
});
it("updates URL tabs and preserves unrelated search and hash", async () => {
  permissions = ["user:manage", "role:manage"];
  const { user } = mount("/iam?tab=users&search=alice#saved");
  await user.click(await screen.findByRole("tab", { name: "Roles" }));
  expect(screen.getByTestId("location")).toHaveTextContent(
    "/iam?tab=roles&search=alice#saved",
  );
  expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
});
it.each([
  ["/approvals", "/changes", "pending"],
  ["/capabilities", "/packages", "capabilities"],
  ["/protected", "/policies", "protected"],
  ["/guardrails", "/policies", "guardrails"],
  ["/users", "/iam", "users"],
  ["/roles", "/iam", "roles"],
  ["/tokens", "/openapi", "tokens"],
  ["/api-docs", "/openapi", "docs"],
  ["/webhooks", "/settings", "webhooks"],
  ["/about", "/settings", "about"],
  ["/packages/import", "/packages", "import"],
])(
  "redirects old bookmark %s preserving query and hash",
  async (from, to, tab) => {
    // No permissions: redirects still preserve bookmark state before the access guard.
    mount(`${from}?filter=kept#anchor`);
    await waitFor(() =>
      expect(screen.getByTestId("location")).toHaveTextContent(
        `${to}?filter=kept&tab=${tab}#anchor`,
      ),
    );
  },
);
it("redirects user detail bookmarks preserving ID, query and hash", async () => {
  mount("/users/42?from=search#bindings");
  await waitFor(() =>
    expect(screen.getByTestId("location")).toHaveTextContent(
      "/iam/users/42?from=search#bindings",
    ),
  );
});
it("persists collapse by user and applies it in the mobile drawer", async () => {
  permissions = ["device:read"];
  const first = mount();
  await first.user.click(
    await screen.findByRole("button", { name: "Device management" }),
  );
  expect(
    screen.queryByRole("link", { name: "Devices" }),
  ).not.toBeInTheDocument();
  cleanup();
  const second = mount();
  expect(
    await screen.findByRole("button", { name: "Device management" }),
  ).toHaveAttribute("aria-expanded", "false");
  await second.user.click(
    screen.getByRole("button", { name: "Open navigation" }),
  );
  expect(
    screen.getByRole("button", { name: "Device management" }),
  ).toHaveAttribute("aria-expanded", "false");
  cleanup();
  userId = 2;
  mount();
  expect(
    await screen.findByRole("button", { name: "Device management" }),
  ).toHaveAttribute("aria-expanded", "true");
});
it("shows the pending approval badge only for approvers", async () => {
  permissions = ["change:approve"];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) =>
      String(input).includes("/auth/me")
        ? Response.json({
            user: { id: 1, username: "approver" },
            permissions,
            scope: { all: true, selectors: [] },
          })
        : Response.json({ items: [{ id: 1 }, { id: 2 }] }),
    ),
  );
  mount();
  expect(await screen.findByLabelText("2 pending approvals")).toBeVisible();
  expect(
    screen.getByRole("link", { name: /Changes and approvals/ }),
  ).toHaveAttribute("href", "/changes");
});
it("defaults an approver to pending and exposes only that tab", async () => {
  permissions = ["change:approve"];
  mount("/changes");
  expect(
    await screen.findByRole("tab", { name: /Pending my approval/ }),
  ).toHaveAttribute("aria-selected", "true");
  expect(
    screen.queryByRole("tab", { name: "All changes" }),
  ).not.toBeInTheDocument();
  expect(screen.getByTestId("location")).toHaveTextContent(
    "/changes?tab=pending",
  );
});
it("R13a keeps desktop, mobile and command destinations in the same task order", async () => {
  permissions = ["device:read", "package:read", "data:search", "query:execute", "change:create", "change:read", "protected:manage", "role:manage", "audit:read"];
  const { user } = mount();
  const links = ["Overview", "Data search", "Query", "Response", "Changes and approvals", "Protection policies", "Devices", "Packages", "Users and roles", "Open API", "Audit", "System settings"];
  const nav = await screen.findByRole("navigation", { name: "Main navigation" });
  expect(within(nav).getAllByRole("link").map((item) => item.textContent)).toEqual(links);
  await user.click(screen.getByRole("button", { name: "Open navigation" }));
  expect(within(nav).getAllByRole("link").map((item) => item.textContent)).toEqual(links);
  await user.click(screen.getByRole("button", { name: /Search pages/ }));
  const pages = screen.getByRole("group", { name: "Pages" });
  expect(within(pages).getAllByRole("option").map((item) => item.textContent)).toEqual([...links, "Profile"]);
});
it("command palette navigates to merged pages", async () => {
  permissions = ["role:manage"];
  const { user } = mount();
  await user.click(await screen.findByRole("button", { name: /Search pages/ }));
  await user.type(screen.getByRole("combobox"), "Users and roles");
  await user.click(screen.getByRole("option", { name: "Users and roles" }));
  await waitFor(() =>
    expect(screen.getByTestId("location")).toHaveTextContent("/iam?tab=roles"),
  );
});
it("supports arrow and edge keys across only permitted tabs", async () => {
  permissions = ["user:manage", "role:manage"];
  const { user } = mount("/iam?tab=users");
  const users = await screen.findByRole("tab", { name: "Users" });
  users.focus();
  await user.keyboard("{ArrowRight}");
  expect(screen.getByRole("tab", { name: "Roles" })).toHaveFocus();
  expect(screen.getByTestId("location")).toHaveTextContent("/iam?tab=roles");
  await user.keyboard("{Home}");
  expect(screen.getByRole("tab", { name: "Users" })).toHaveFocus();
  expect(screen.getByTestId("location")).toHaveTextContent("/iam?tab=users");
});
it("corrects an unknown tab and does not request approvals without permission", async () => {
  permissions = ["role:manage"];
  mount("/iam?tab=unknown");
  await waitFor(() =>
    expect(screen.getByTestId("location")).toHaveTextContent("/iam?tab=roles"),
  );
  expect(requests.some((path) => path.includes("/approvals"))).toBe(false);
});
it.each([
  ["/packages", ["package:read"], ["Installed", "Package catalog"]],
  ["/packages", ["query:execute"], ["Capabilities"]],
  ["/policies", ["protected:manage"], ["Protected targets"]],
  ["/policies", ["settings:manage"], ["Guardrails"]],
  ["/iam", ["user:manage"], ["Users"]],
  ["/openapi", [], ["API documentation"]],
  ["/openapi", ["token:manage"], ["API tokens", "API documentation"]],
  ["/settings", [], ["About"]],
  ["/settings", ["settings:manage"], ["Webhooks", "About"]],
])(
  "limits %s tabs to permitted sections (%j)",
  async (path, allowed, names) => {
    permissions = allowed;
    mount(path);
    const tabs = await screen.findByRole("tablist");
    expect(
      within(tabs)
        .getAllByRole("tab")
        .map((tab) => tab.textContent),
    ).toEqual(names);
  },
);
it.each(["approve", "reject"])(
  "lets an approve-only user %s from pending without reading change detail",
  async (decision) => {
    permissions = ["change:approve"];
    let pending = true;
    const detail = {
      id: 7,
      capability: "network.block_ip",
      capabilityTitle: { en: "Block IP", zh: "封禁 IP" },
      input: { ip: "192.0.2.8" },
      reason: "Review incident",
      risk: "L2",
      status: "pending_approval",
      requesterName: "operator",
      requesterUserId: 2,
      canApprove: true,
      approvalsRequired: 1,
      approvedBy: "",
      expireAt: null,
      createdAt: "2026-10-07T00:00:00Z",
      updatedAt: "2026-10-07T00:00:00Z",
      drift: false,
      error: "",
      plan: [],
      targets: [],
      timeline: [],
      approvals: [],
      guards: [],
      dryRun: false,
      idempotent: false,
    };
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const path = String(input);
        requests.push(path);
        if (path.endsWith("/auth/me"))
          return Response.json({
            user: { id: 1, username: "approver" },
            permissions,
            scope: { all: true, selectors: [] },
          });
        if (path === "/api/v1/approvals?status=pending")
          return Response.json({ items: pending ? [detail] : [] });
        if (
          path === "/api/v1/changes/7/" + decision &&
          init?.method === "POST"
        ) {
          pending = false;
          return Response.json({
            ...detail,
            status: decision === "approve" ? "approved" : "rejected",
          });
        }
        return Response.json(
          { code: "SF_FORBIDDEN", message: "No read permission" },
          { status: 403 },
        );
      }),
    );
    const { user } = mount("/changes?tab=pending");
    await user.click(
      await screen.findByRole("link", { name: "#7" }),
    );
    await user.click(
      await screen.findByRole("button", {
        name: decision === "approve" ? "Approve" : "Reject",
      }),
    );
    const dialog = screen.getByRole("dialog");
    await user.type(
      within(dialog).getByRole("textbox"),
      "Reviewed by approve-only user",
    );
    await user.click(
      within(dialog).getByRole("button", { name: "Confirm" }),
    );
    await waitFor(() =>
      expect(screen.getByTestId("location")).toHaveTextContent(
        "/changes?tab=pending",
      ),
    );
    expect(requests).toContain("/api/v1/changes/7/" + decision);
    expect(requests).not.toContain("/api/v1/changes/7");
    expect(
      screen.queryByRole("link", { name: "#7" }),
    ).not.toBeInTheDocument();
  },
);
it("explains an unavailable pending approval without calling the read-protected endpoint", async () => {
  permissions = ["change:approve"];
  mount("/changes/999");
  expect(
    await screen.findByText(
      "This change is no longer in your pending approvals.",
    ),
  ).toBeVisible();
  expect(requests).not.toContain("/api/v1/changes/999");
  expect(
    screen.getByRole("link", { name: "Back to pending approvals" }),
  ).toHaveAttribute("href", "/changes?tab=pending");
});
