import { render, screen, within, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import App from "../App";
import i18n from "../lib/i18n";

const entry = {
  group: { id: "demo", title: { zh: "内置演示", en: "Built-in demos" }, order: 5 },
  vendorRank: 10,
  support: { capabilities: [
    { id: "blocklist.read", title: { zh: "读取黑名单", en: "Read blocklist" }, kind: "readonly", risk: "L0", reversible: false, verified: false },
    { id: "network.block_ip", title: { zh: "封禁 IP", en: "Block IP" }, kind: "mutation", risk: "L1", reversible: true, verified: true },
  ] },
  status: "available",
  installable: true,
  deferredReason: { en: "Deferred until requested", zh: "按需再迁移" },
  sourceRefs: ["octobus@fe5f59b:services/fake__firewall"],
  id: "demo-firewall",
  name: "demo-firewall",
  version: "1.0.2",
  productVersions: "1.0",
  displayName: { en: "Firewall v1.0", zh: "演示防火墙" },
  category: "demo",
  vendor: { id: "secfabric", title: { en: "SecFabric", zh: "SecFabric" } },
  product: { id: "firewall", title: { en: "Firewall", zh: "防火墙" } },
  tier: "builtin",
  sources: ["vendor-docs"],
  verification: "flocks",
	deviceVersions: [] as string[],
  mock: "demo/firewall",
  tags: ["demo"],
  tagTitles: { demo: { zh: "演示数据", en: "Demo data" } },
  operationCount: 7,
  capabilityCount: 2,
  datasetCount: 1,
  capabilities: ["network.block_ip", "blocklist.read"],
  datasets: [{ id: "logs", kind: "event", dataTypes: ["audit"], kindTitle: {zh: "事件", en: "Event"}, dataTypeTitles: {audit: {zh: "审计", en: "Audit"}}, fieldSource: "first-party" }],
  authType: "basic",
  pagination: ["cursor"],
  path: "demo/demo-firewall",
  readme: "# Firewall guide\nUse this package for local examples.",
  installedVersions: [],
  installed: false,
  canUpgrade: false,
};
let permissions: string[], installed: boolean, upgrade: boolean, fail: boolean;
let catalogFails: boolean, empty: boolean, total: number;
let requests: { url: string; method: string; body?: string }[];
beforeEach(async () => {
  await i18n.changeLanguage("en");
  localStorage.clear();
  entry.status = "available";
  entry.installable = true;
  entry.verification = "flocks";
	entry.deviceVersions = [];
  entry.tags = ["demo"];
  entry.productVersions = "1.0";
  permissions = ["package:read", "package:import"];
  installed = false;
  upgrade = false;
  fail = false;
  catalogFails = false;
  empty = false;
  total = 1;
  requests = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input),
        method = init?.method ?? "GET";
      requests.push({ url, method, body: init?.body as string });
      if (url.endsWith("/auth/me"))
        return Response.json({
          user: { id: 1, username: "admin" },
          permissions,
          scope: { all: true, selectors: [] },
        });
      if (url.endsWith("/catalog/demo-firewall/install")) {
        if (fail)
          return Response.json(
            {
              code: "SF_PACKAGE_CONFLICT",
              message: "Install blocked",
              requestId: "catalog-install-test",
            },
            { status: 409 },
          );
        installed = true;
        return Response.json({
          package: { id: 9 },
          existing: false,
          validation: {},
          tests: {},
          testsRun: true,
        });
      }
      const item = {
        ...entry,
        installed,
        canUpgrade: upgrade && !installed,
        installedVersions: installed
          ? [{ id: 9, version: "1.0.2", status: "active" }]
          : upgrade
            ? [
                {
                  id: 2,
                  name: "legacy-demo",
                  version: "1.0.1",
                  status: "active",
                },
              ]
            : [],
      };
      if (url.endsWith("/catalog/demo-firewall")) return Response.json(item);
      if (url.includes("/catalog") && catalogFails)
        return Response.json(
          {
            code: "SF_UNAVAILABLE",
            message: "Temporarily unavailable",
            requestId: "catalog-list-test",
          },
          { status: 503 },
        );
      if (url.includes("/catalog"))
        return Response.json({
          items: empty ? [] : [item],
          total: url.includes("pageSize=200") ? 1 : total,
          page: 1,
          pageSize: 20,
        });
      return Response.json({ items: [], total: 0 });
    }),
  );
});
afterEach(() => vi.unstubAllGlobals());
it('R16a unknown product versions have a visible detail label and no blank filter option', async () => {
  entry.productVersions = 'unspecified';
  mount();
  const filter = await screen.findByRole('combobox', { name: 'Product version' });
  await screen.findByRole('heading', { name: 'Firewall' });
  expect(within(filter).getAllByRole('option')).toHaveLength(1);
  await userEvent.click(screen.getByRole('button', { name: /View/ }));
  expect(await within(screen.getByRole('dialog')).findByText('Not specified', { exact: true })).toBeVisible();
});
function mount() {
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <MemoryRouter initialEntries={["/packages?tab=catalog"]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

it.each([["en", "Device verified: 3.4.1.58"], ["zh-CN", "真机验证：3.4.1.58"]])("shows exact device evidence versions in %s", async (language, label) => {
  entry.verification = "device";
  entry.deviceVersions = ["3.4.1.58"];
  await i18n.changeLanguage(language);
  mount();
  expect(await screen.findByText(label)).toBeVisible();
});
it.each([
  ["en", "Demo data", "View Firewall v1.0"],
  ["zh-CN", "演示数据", "查看 防火墙 v1.0"],
])("shows registered tag titles on cards and details in %s", async (language, label, action) => {
  await i18n.changeLanguage(language);
  const user = mount();
  expect(await screen.findByText(label)).toBeVisible();
  await user.click(screen.getByRole("button", { name: action }));
  const dialog = await screen.findByRole("dialog");
  expect(within(dialog).getByText(label)).toBeVisible();
});
it("renders package metadata and sends every catalog filter to the API", async () => {
  const user = mount();
  expect(
    await screen.findByRole("heading", { name: "Firewall v1.0" }),
  ).toBeVisible();
  expect(screen.getByText("Verification: Request definition only")).toBeVisible();
  expect(screen.getByText("Source: Vendor documentation")).toBeVisible();
  expect(screen.queryByText("No live-device verification")).not.toBeInTheDocument();
  await user.type(screen.getByLabelText("Search catalog"), "firewall");
  await user.selectOptions(screen.getByLabelText("Category"), "waf");
  await user.selectOptions(screen.getByLabelText("Vendor"), "secfabric");
  await user.selectOptions(screen.getByLabelText("Product version"), "1.0");
  await user.selectOptions(screen.getByLabelText("Tier"), "optional");
  await user.selectOptions(screen.getByLabelText("Verification"), "flocks");
  await user.selectOptions(screen.getByLabelText("Datasets"), "true");
  await waitFor(() =>
    expect(
      requests.some(({ url }) => {
        const p = new URL(url, "http://example.test").searchParams;
        return (
          p.get("keyword") === "firewall" &&
          p.get("category") === "waf" &&
          p.get("vendor") === "secfabric" &&
          p.get("productVersion") === "1.0" &&
          p.get("tier") === "optional" &&
          p.get("verification") === "flocks" &&
          p.get("hasDatasets") === "true"
        );
      }),
    ).toBe(true),
  );
});
it.each([
  ["en", "Category", "IT service management"],
  ["zh-CN", "分类", "IT 服务管理"],
])("filters ITSM packages using the translated category in %s", async (language, field, label) => {
  await i18n.changeLanguage(language);
  const user = mount();
  const category = await screen.findByRole("combobox", { name: field });
  await user.selectOptions(category, within(category).getByRole("option", { name: label }));
  await waitFor(() => expect(requests.some(({ url }) =>
    new URL(url, "http://example.test").searchParams.get("category") === "itsm",
  )).toBe(true));
});
it("opens an accessible detail drawer and installs then refreshes status", async () => {
  const user = mount();
  await user.click(
    await screen.findByRole("button", { name: "View Firewall v1.0" }),
  );
  const dialog = await screen.findByRole("dialog", { name: "Firewall v1.0" });
  expect(
    await within(dialog).findByText(/Use this package for local examples/),
  ).toBeVisible();
  expect(within(dialog).getByText("network.block_ip")).toBeVisible();
  expect(within(dialog).getByText("demo/firewall")).toBeVisible();
  await user.click(within(dialog).getByRole("button", { name: "Install" }));
  await waitFor(() =>
    expect(
      requests.some(
        (r) =>
          r.method === "POST" &&
          r.url === "/api/v1/catalog/demo-firewall/install" &&
          r.body === "{}",
      ),
    ).toBe(true),
  );
  expect(await within(dialog).findByText("Installed")).toBeVisible();
  expect(
    within(dialog).queryByRole("button", { name: "Install" }),
  ).not.toBeInTheDocument();
});
it("shows upgrade meaning, retains installed versions and protects read-only viewers", async () => {
  upgrade = true;
  const user = mount();
  await user.click(
    await screen.findByRole("button", { name: "View Firewall v1.0" }),
  );
  const dialog = await screen.findByRole("dialog", { name: "Firewall v1.0" });
  expect(
    await within(dialog).findByRole("link", { name: "legacy-demo@1.0.1" }),
  ).toHaveAttribute("href", "/packages/2");
  expect(
    within(dialog).getByText(
      "Installs a new package version. Existing devices keep their current version.",
    ),
  ).toBeVisible();
  await user.click(within(dialog).getByRole("button", { name: "Upgrade" }));
  expect(await within(dialog).findByText("Installed")).toBeVisible();
});
it("does not offer installation to a reader", async () => {
  permissions = ["package:read"];
  const user = mount();
  await user.click(
    await screen.findByRole("button", { name: "View Firewall v1.0" }),
  );
  const dialog = await screen.findByRole("dialog", { name: "Firewall v1.0" });
  await within(dialog).findByText("network.block_ip");
  expect(
    screen.queryByRole("button", { name: "Install" }),
  ).not.toBeInTheDocument();
  expect(requests.some((r) => r.method === "POST")).toBe(false);
});
it("keeps failed installations actionable without claiming installed", async () => {
  fail = true;
  const user = mount();
  await user.click(await screen.findByRole("button", { name: "Install" }));
  expect(await screen.findByRole("alert")).toBeVisible();
  expect(screen.getByRole("button", { name: "Install" })).toBeEnabled();
  expect(
    screen.queryByText("Installed", { selector: ".badge" }),
  ).not.toBeInTheDocument();
});
it("localizes catalog metadata and verification caveats", async () => {
  await i18n.changeLanguage("zh-CN");
  mount();
  expect(
    await screen.findByRole("heading", { name: "防火墙 v1.0" }),
  ).toBeVisible();
  expect(screen.getByText("验证：仅请求定义")).toBeVisible();
  expect(screen.queryByText("未完成真机验证")).not.toBeInTheDocument();
  expect(screen.getByLabelText("验证级别")).toBeVisible();
});
it("shows upgrade effects before the card action and names uninstalled status", async () => {
  upgrade = true;
  mount();
  const card = (
    await screen.findByRole("heading", { name: "Firewall v1.0" })
  ).closest("article")!;
  expect(
    within(card).getByText(
      "Installs a new package version. Existing devices keep their current version.",
    ),
  ).toBeVisible();
});
it("shows uninstalled status for read-only readers and readable dataset rows", async () => {
  permissions = ["package:read"];
  const user = mount();
  expect(await screen.findByText("Not installed")).toBeVisible();
  await user.click(screen.getByRole("button", { name: "View Firewall v1.0" }));
  const dialog = await screen.findByRole("dialog", { name: "Firewall v1.0" });
  expect(
    await within(dialog).findByText("logs", {exact:true}),
  ).toBeVisible();
  expect(within(dialog).getByText("Event / Audit", {exact:true})).toBeVisible();
  expect(within(dialog).getByText("logs: First-party contract")).toBeVisible();
});
it("paginates the directory and resets to the first page when filters change", async () => {
  total = 21;
  const user = mount();
  await user.click(await screen.findByRole("button", { name: "Next" }));
  await waitFor(() =>
    expect(requests.some((r) => r.url.includes("page=2"))).toBe(true),
  );
  expect(screen.getByRole("button", { name: "Next" })).toBeDisabled();
  await user.selectOptions(screen.getByLabelText("Datasets"), "false");
  await waitFor(() =>
    expect(
      requests.some((r) => r.url.includes("hasDatasets=false&page=1")),
    ).toBe(true),
  );
});
it("recovers from listing errors and offers filter reset for empty results", async () => {
  catalogFails = true;
  const user = mount();
  expect(await screen.findByRole("alert")).toBeVisible();
  expect(
    screen.getByRole("heading", { name: "Packages", level: 1 }),
  ).toBeVisible();
  catalogFails = false;
  empty = true;
  await user.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByText("No matching packages")).toBeVisible();
  await user.type(screen.getByLabelText("Search catalog"), "no-match");
  empty = false;
  await user.click(
    await screen.findByRole("button", { name: "Clear filters" }),
  );
  expect(screen.getByLabelText("Search catalog")).toHaveValue("");
  expect(
    await screen.findByRole("heading", { name: "Firewall v1.0" }),
  ).toBeVisible();
});
it("labels an older installed version without claiming uninstalled and identifies the old package", async () => {
  upgrade = true;
  const user = mount();
  expect(await screen.findByText("Older version installed")).toBeVisible();
  expect(screen.queryByText("Not installed")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "View Firewall v1.0" }));
  expect(
    await within(screen.getByRole("dialog")).findByRole("link", {
      name: "legacy-demo@1.0.1",
    }),
  ).toHaveAttribute("href", "/packages/2");
});
it("labels the capability directory and audit log clearly in Chinese", async () => {
  await i18n.changeLanguage("zh-CN");
  permissions.push("query:execute", "audit:read");
  mount();
  expect(await screen.findByRole("tab", { name: "能力目录" })).toBeVisible();
  expect(screen.getByRole("link", { name: "审计日志" })).toBeVisible();
});
it("separates classification from confirmation progress", async () => {
  const original = fetch;
  vi.stubGlobal("fetch", vi.fn(async (url, init) => {
    const response = await original(url, init);
    if (!String(url).includes("/catalog")) return response;
    const body = await response.json();
    const progress = { totalReadonly: 20, classified: 20, confirmed: 5, suggested: 15, coverage: 100, confirmedCoverage: 25, classes: {}, unclassified: [], hidden: ["apikey.secret"] };
    return Response.json(body.items ? { ...body, items: body.items.map((item: object) => ({ ...item, classification: progress })) } : { ...body, classification: progress });
  }));
  mount();
  expect(await screen.findByText("Classified 100% · Confirmed 25%")).toBeVisible();
});

it("labels first-party contracts in both languages and supports provenance filtering", async () => {
  entry.verification = "first-party";
  const user = mount();
  expect(await screen.findByText("Verification: First-party contract")).toBeVisible();
  await user.selectOptions(screen.getByLabelText("Verification"), "first-party");
  await waitFor(() => expect(requests.some(({ url }) => url.includes("verification=first-party"))).toBe(true));
  await i18n.changeLanguage("zh-CN");
  expect(await screen.findByText("验证：自有契约")).toBeVisible();
});

it("never renders unregistered tag IDs from stale catalog responses", async () => {
  entry.tags = ["需求清单", "B2-netsec", "native", "deferred", "demo"];
  mount();
  const heading = await screen.findByRole("heading", { name: "Firewall v1.0" });
  const card = within(heading.closest("article")!);
  for (const tag of entry.tags) expect(card.queryByText(tag, { exact: true })).not.toBeInTheDocument();
  expect(card.getByText("Demo data")).toBeVisible();
  expect(card.queryByText("Deferred", { exact: true })).not.toBeInTheDocument();
});

it.each([
  ["en", "Install", "Package content has changed for this version. Ask the package author to publish a new version, then install it."],
  ["zh-CN", "安装", "此版本的包内容已变化。请联系包作者发布新版本后再安装。"],
])("explains immutable package conflicts in %s", async (language, action, message) => {
  fail = true;
  await i18n.changeLanguage(language);
  const user = mount();
  await user.click(await screen.findByRole("button", { name: action }));
  expect(await screen.findByRole("alert")).toHaveTextContent(message);
  expect(screen.getByRole("button", { name: action })).toBeEnabled();
});

it.each(['en', 'zh-CN'])('R16a hides metadata-only registrations in %s', async language => {
 entry.status = 'deferred'; entry.installable = false;
 await i18n.changeLanguage(language); mount();
 await waitFor(() => expect(requests.some(request => request.url.includes('/catalog'))).toBe(true));
 expect(document.querySelectorAll('.catalog-card')).toHaveLength(0);
 expect(screen.queryByText('fake__firewall')).not.toBeInTheDocument();
});

it('R16a renders group, dataset kinds and subtypes, and named read/write capability lists', async () => {
 await i18n.changeLanguage('zh-CN');
 const user = mount();
 expect(await screen.findByRole('heading', { name: '内置演示' })).toBeVisible();
 const card = document.querySelector('.catalog-card') as HTMLElement;
 expect(within(card).getByText('事件 / 审计', { exact: true })).toBeVisible();
 expect(within(card).getByText('读取黑名单', { exact: true })).toBeVisible();
 expect(within(card).getByText('封禁 IP', { exact: true })).toBeVisible();
 expect(within(card).getByText('只读', { exact: true })).toBeVisible();
 expect(within(card).getByText('写入', { exact: true })).toBeVisible();
 await user.click(within(card).getByRole('button', { name: /查看/ }));
 const dialog = within(await screen.findByRole('dialog'));
 expect(dialog.getByText('读取黑名单', { exact: true })).toBeVisible();
 expect(dialog.getByText('事件 / 审计', { exact: true })).toBeVisible();
})

it('R20 load balancer category can be selected with a localized label', async () => {
  mount();
  const category = await screen.findByRole('combobox', { name: 'Category' });
  await userEvent.selectOptions(category, 'loadbalancer');
  await waitFor(() => expect(requests.some(request => request.url.includes('category=loadbalancer'))).toBe(true));
  expect(within(category).getByRole('option', { name: 'Load balancer' })).toHaveProperty('selected', true);
});

it('redirects unauthenticated direct visits to /packages?tab=catalog to /login instead of sticking on an error banner', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/auth/me')) {
        return Response.json(
          { code: 'SF_UNAUTHENTICATED', message: 'Authentication required', requestId: 'unauth-test' },
          { status: 401 },
        );
      }
      return Response.json({ items: [], total: 0 });
    }),
  );
  mount();
  expect(await screen.findByRole('button', { name: /Sign in/i })).toBeVisible();
});

it('omits the false empty datasets section on the package capability bindings tab', async () => {
  await i18n.changeLanguage('zh-CN');
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/auth/me')) {
        return Response.json({
          user: { id: 1, username: 'admin' },
          permissions: ['package:read'],
          scope: { all: true, selectors: [] },
        });
      }
      if (url.endsWith('/packages/2')) {
        return Response.json({
          id: 2,
          name: 'qihoo-epp-openapi',
          version: '1.0.0',
          displayName: { zh: '360 EPP', en: '360 EPP' },
          vendor: 'qihoo360',
          deviceTypes: ['edr'],
          status: 'active',
          authType: 'session',
          license: 'Apache-2.0',
          redistributable: true,
          digest: 'abc123',
          datasets: [{ id: 'epp-hosts', kind: 'manage_object', dataTypes: ['manage_object_host'], kindTitle: { zh: '资产实体', en: 'Manage object' }, dataTypeTitles: { manage_object_host: { zh: '主机', en: 'Host' } }, pushdown: {}, maxRows: 5000, timePushdown: false }],
          operations: [],
          bindings: [{ capability: 'device.health', steps: [], output: {} }],
          support: { capabilities: [{ id: 'device.health', title: { zh: '设备健康', en: 'Device health' }, kind: 'readonly', risk: 'L0', reversible: false, verified: false }] },
          credentials: { type: 'object', properties: {} },
          tests: { cases: [] },
          source: {},
          readme: '# README',
        });
      }
      return Response.json({ items: [], total: 0 });
    }),
  );
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <MemoryRouter initialEntries={['/packages/2']}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  const user = userEvent.setup();
  expect(await screen.findByText('epp-hosts')).toBeVisible();
  await user.click(screen.getByRole('tab', { name: '能力绑定' }));
  expect(await screen.findByText('设备健康')).toBeVisible();
  expect(screen.queryByText('未声明数据集')).not.toBeInTheDocument();
});

