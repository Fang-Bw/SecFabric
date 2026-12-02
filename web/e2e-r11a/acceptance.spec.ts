import {
  test,
  expect,
  type Page,
  type Locator,
  type Browser,
  type BrowserContext,
} from "@playwright/test";
import { mkdir, writeFile } from "node:fs/promises";
import { createServer } from "node:http";
import { resolve } from "node:path";

const screenshotDir = resolve("../.cache/r11a/screenshots");
const csrf = { "X-SF-CSRF": "1" };
const changedPassword = "fake-r11a-changed-password";
const screenshots: string[] = [];
const applicationErrors: string[] = [];

function observe(page: Page) {
  page.on("pageerror", (error) => applicationErrors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error") applicationErrors.push(message.text());
  });
}
async function post(page: Page, path: string, data: unknown) {
  const response = await page.request.post("/api/v1" + path, {
    headers: csrf,
    data,
  });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json();
}
async function login(page: Page, username: string, password: string) {
  await post(page, "/auth/login", { username, password });
  await post(page, "/auth/change-password", {
    currentPassword: password,
    newPassword: changedPassword,
  });
  await page.addInitScript(() => {
    if (!localStorage.getItem("secfabric-language"))
      localStorage.setItem("secfabric-language", "en");
  });
}
async function capture(page: Page, name: string, resetScroll = true) {
  await expect(page.locator(".loading")).toHaveCount(0);
  if (resetScroll)
    await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth > innerWidth,
    ),
    name + ": horizontal overflow",
  ).toBe(false);
  expect(applicationErrors, name + ": application errors").toEqual([]);
  const path = resolve(screenshotDir, name + ".png");
  await page.screenshot({
    path,
    animations: "disabled",
    fullPage: name === "overview-en-light",
  });
  screenshots.push(name + ".png");
}
async function visit(page: Page, path: string, heading: string) {
  await page.goto(path);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(heading);
  await expect(page.locator(".loading")).toHaveCount(0);
}
async function appearance(page: Page, language: string, theme: string) {
  await page.evaluate(
    ({ language, theme }) => {
      localStorage.setItem("secfabric-language", language);
      localStorage.setItem("secfabric-theme", theme);
    },
    { language, theme },
  );
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", language);
  await expect
    .poll(() =>
      page.locator("html").evaluate((node) => node.classList.contains("dark")),
    )
    .toBe(theme === "dark");
}

const mergedPages = [
  {
    path: "/packages",
    title: "Packages",
    tabs: [
      ["Installed", "installed"],
      ["Package catalog", "catalog"],
      ["Import a package", "import"],
      ["Capabilities", "capabilities"],
    ],
  },
  {
    path: "/changes",
    title: "Changes and approvals",
    tabs: [
      ["Pending my approval", "pending"],
      ["All changes", "all"],
    ],
  },
  {
    path: "/policies",
    title: "Protection policies",
    tabs: [
      ["Protected targets", "protected"],
      ["Guardrails", "guardrails"],
    ],
  },
  {
    path: "/iam",
    title: "Users and roles",
    tabs: [
      ["Users", "users"],
      ["Roles", "roles"],
    ],
  },
  {
    path: "/openapi",
    title: "Open API",
    tabs: [
      ["API tokens", "tokens"],
      ["API documentation", "docs"],
    ],
  },
  {
    path: "/settings",
    title: "System settings",
    tabs: [
      ["Webhooks", "webhooks"],
      ["About", "about"],
    ],
  },
];
async function tabReady(page: Page, tab: string) {
  const selectors: Record<string, string> = {
    installed: ".data-table",
    catalog: ".catalog-card",
    capabilities: ".capability-item",
    pending: ".data-table, .empty-state",
    all: ".data-table",
    protected: ".data-table",
    users: ".data-table",
    roles: ".data-table",
    tokens: ".data-table",
    docs: ".api-endpoint",
    webhooks: ".data-table",
    about: ".coming-soon",
  };
  if (tab === "guardrails")
    await expect(
      page.getByRole("button", { name: "Save", exact: true }),
    ).toBeVisible();
  else if (selectors[tab])
    await expect(page.locator(selectors[tab]).first()).toBeVisible();
  await expect(page.locator(".loading")).toHaveCount(0);
}
async function checkMergedPages(page: Page) {
  for (const entry of mergedPages) {
    await visit(page, entry.path, entry.title);
    await expect(page.locator(".merged-tabs").getByRole("tab")).toHaveText(
      entry.tabs.map(([label]) => label),
    );
    for (const [label, tab] of entry.tabs) {
      await page
        .locator(".merged-tabs")
        .getByRole("tab", { name: label, exact: true })
        .click();
      await expect(page).toHaveURL(
        new RegExp(entry.path + "\\?tab=" + tab + "$"),
      );
      if (tab !== "import") {
        await expect(
          page
            .locator(".merged-tabs")
            .getByRole("tab", { name: label, exact: true }),
        ).toHaveAttribute("aria-selected", "true");
        await tabReady(page, tab);
      }
      if (tab === "import") {
        await expect(
          page.getByRole("dialog", { name: "Import package" }),
        ).toBeVisible();
        await capture(page, "packages-import-en-light");
        await page
          .getByRole("dialog")
          .getByRole("button", { name: "Close", exact: true })
          .first()
          .click();
      } else {
        await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
        await capture(page, entry.path.slice(1) + "-" + tab + "-en-light");
      }
    }
  }
}
async function checkBookmarksAndCommands(page: Page, userID: number) {
  const bookmarks = [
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
  ];
  for (const [old, path, tab] of bookmarks) {
    await page.goto(old + "?saved=bookmark#position");
    await expect.poll(() => new URL(page.url()).pathname).toBe(path);
    await expect
      .poll(() => new URL(page.url()).searchParams.get("tab"))
      .toBe(tab);
    expect(new URL(page.url()).searchParams.get("saved")).toBe("bookmark");
    expect(new URL(page.url()).hash).toBe("#position");
  }
  await page.goto("/users/" + userID + "?saved=detail#bindings");
  await expect(page).toHaveURL(
    new RegExp("/iam/users/" + userID + "\\?saved=detail#bindings$"),
  );
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "r11a.viewer",
  );
  await page.goto("/packages/import?saved=import#upload");
  await expect(page).toHaveURL(/\/packages\?saved=import&tab=import#upload$/);
  await expect(
    page.getByRole("dialog", { name: "Import package" }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await page.goto("/iam?tab=users&saved=tab#position");
  await page.getByRole("tab", { name: "Roles", exact: true }).click();
  await expect(page).toHaveURL(/\/iam\?tab=roles&saved=tab#position$/);
  await page.keyboard.press("Control+k");
  await page
    .getByRole("combobox", { name: "Search pages and actions…" })
    .fill("Users and roles");
  await expect(
    page.getByRole("option", { name: "Users and roles" }),
  ).toBeVisible();
  await capture(page, "command-merged-en-light");
  await page.getByRole("option", { name: "Users and roles" }).click();
  await expect(page).toHaveURL(/\/iam\?tab=users$/);
  const group = page.getByRole("button", { name: "Data queries", exact: true });
  await group.click();
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await page.reload();
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await expect(
    page
      .getByRole("navigation")
      .getByRole("link", { name: "Query", exact: true }),
  ).toHaveCount(0);
  await group.click();
  await expect(group).toHaveAttribute("aria-expanded", "true");
}

async function roleViews(
  page: Page,
  browser: Browser,
  baseURL: string,
  roles: { id: number; name: string }[],
  changeID: number,
) {
  const contexts: BrowserContext[] = [];
  try {
    for (const role of ["viewer", "approver", "operator"]) {
      await post(page, "/users", {
        username: "r11a." + role,
        password: "fake-r11a-initial-password",
        roleIds: [roles.find((value) => value.name === role)!.id],
      });
      const context = await browser.newContext({
        baseURL,
        viewport: { width: 1440, height: 1000 },
      });
      contexts.push(context);
      const current = await context.newPage();
      observe(current);
      await login(current, "r11a." + role, "fake-r11a-initial-password");
      await current.goto(role === "approver" ? "/changes" : "/packages");
      const nav = current.getByRole("navigation", { name: "Main navigation" });
      await expect(
        nav.getByRole("link", { name: "Users and roles" }),
      ).toHaveCount(0);
      await expect(
        nav.getByRole("link", { name: "Protection policies" }),
      ).toHaveCount(0);
      if (role === "viewer") {
        await expect(
          nav.getByRole("button", { name: "Data queries" }),
        ).toHaveCount(0);
        await expect(
          current.locator(".merged-tabs").getByRole("tab"),
        ).toHaveText(["Installed", "Package catalog"]);
        await current
          .getByRole("tab", { name: "Package catalog", exact: true })
          .click();
        await expect(
          current.getByRole("tab", { name: "Package catalog", exact: true }),
        ).toHaveAttribute("aria-selected", "true");
        await expect(current.locator(".catalog-card").first()).toBeVisible();
        await expect(
          current.getByRole("button", { name: "Install", exact: true }),
        ).toHaveCount(0);
      }
      if (role === "approver") {
        await expect(
          nav.getByRole("link", { name: "Packages", exact: true }),
        ).toHaveCount(0);
        await expect(current.getByLabel("1 pending approvals")).toBeVisible();
        await expect(
          current.getByRole("tab", { name: "Pending my approval" }),
        ).toHaveAttribute("aria-selected", "true");
        await expect(
          current.getByRole("link", { name: "#" + changeID, exact: true }),
        ).toBeVisible();
      }
      if (role === "operator") {
        await expect(
          nav.getByRole("link", { name: "Data search", exact: true }),
        ).toBeVisible();
        await expect(
          nav.getByRole("link", { name: "Response", exact: true }),
        ).toBeVisible();
        await current.goto("/changes?tab=pending");
        await expect(current).toHaveURL(/\/changes\?tab=all$/);
        await expect(
          current.locator(".merged-tabs").getByRole("tab"),
        ).toHaveText(["All changes"]);
      }
      await capture(current, "role-" + role + "-en-light");
    }
  } finally {
    await Promise.all(contexts.map((context) => context.close()));
  }
}

async function approvalOnlyWorkflow(
  page: Page,
  browser: Browser,
  baseURL: string,
  changeID: number,
) {
  const role = await post(page, "/roles", {
    name: "r11a-approve-only",
    displayName: "Approval only",
    description: "Browser partial permission fixture",
    permissions: ["change:approve"],
  });
  await post(page, "/users", {
    username: "r11a.approval-only",
    password: "fake-r11a-initial-password",
    roleIds: [role.id],
  });
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1440, height: 1000 },
  });
  try {
    const current = await context.newPage();
    observe(current);
    await login(current, "r11a.approval-only", "fake-r11a-initial-password");
    const forbiddenReads: string[] = [];
    current.on("request", (request) => {
      if (
        request.method() === "GET" &&
        new URL(request.url()).pathname === "/api/v1/changes/" + changeID
      )
        forbiddenReads.push(request.url());
    });
    await current.goto("/changes?tab=pending");
    await expect(current.locator(".merged-tabs").getByRole("tab")).toHaveText([
      "Pending my approval",
    ]);
    await current
      .getByRole("link", { name: "#" + changeID, exact: true })
      .click();
    await expect(
      current.getByRole("button", { name: "Approve", exact: true }),
    ).toBeVisible();
    await capture(current, "role-approval-only-detail-en-light");
    await current.getByRole("button", { name: "Approve", exact: true }).click();
    await current
      .getByRole("dialog")
      .getByLabel("Review comment", { exact: true })
      .fill("Approve-only browser verification");
    await current
      .getByRole("dialog")
      .getByRole("button", { name: "Confirm", exact: true })
      .click();
    await expect(current).toHaveURL(/\/changes\?tab=pending$/);
    expect(forbiddenReads).toEqual([]);
    await expect(
      current.getByRole("link", { name: "#" + changeID, exact: true }),
    ).toHaveCount(0);
  } finally {
    await context.close();
  }
}

async function assertDrawer(page: Page, drawer: Locator) {
  const box = await drawer.boundingBox(),
    viewport = page.viewportSize()!;
  expect(box).not.toBeNull();
  expect(box!.x + box!.width).toBeCloseTo(viewport.width, 0);
  expect(box!.y).toBeCloseTo(0, 0);
  expect(box!.height).toBeGreaterThanOrEqual(viewport.height - 2);
  expect(box!.width).toBeGreaterThanOrEqual(Math.min(600, viewport.width));
  expect(box!.width).toBeLessThanOrEqual(Math.min(880, viewport.width));
}

async function optionalPackageJourney(page: Page, upstreamURL: string) {
  await visit(page, "/packages?tab=catalog", "Packages");
  await page
    .getByLabel("Search catalog", { exact: true })
    .fill("chaitin-safeline-v1-0-0");
  await page.getByLabel(/^Category/).selectOption("waf");
  await page.getByLabel(/^Tier/).selectOption("optional");
  await expect(page.locator(".catalog-card")).toHaveCount(1);
  await expect(
    page.getByText("Verification: OctoBus implementation", { exact: true }),
  ).toBeVisible();
  await capture(page, "catalog-filter-en-light");
  await page.getByRole("button", { name: "View SafeLine v1.0" }).click();
  const drawer = page.getByRole("dialog", { name: "SafeLine v1.0" });
  await expect(
    drawer.getByRole("heading", { name: "README", exact: true }),
  ).toBeVisible();
  await expect(
    drawer.getByText("network.block_ip", { exact: true }),
  ).toBeVisible();
  await assertDrawer(page, drawer);
  await capture(page, "catalog-drawer-en-light");
  await drawer.getByRole("button", { name: "Install", exact: true }).click();
  await expect(drawer.getByText("Installed", { exact: true })).toBeVisible();
  await expect(
    drawer.getByRole("button", { name: "Install", exact: true }),
  ).toHaveCount(0);
  await capture(page, "catalog-installed-en-light");
  await drawer.getByRole("button", { name: "Close", exact: true }).click();
  await page.goto("/devices/new");
  await page.getByLabel("Name", { exact: true }).fill("r11a-safeline");
  const packageSelector = page.getByLabel("Choose a package", { exact: true });
  const installedPackage = packageSelector.locator("option").filter({ hasText: /^chaitin-safeline-v1-0-0 @ / });
  await expect(installedPackage).toHaveCount(1);
  await packageSelector.selectOption((await installedPackage.getAttribute("value"))!);
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByLabel("Appliance service URL", { exact: true }).fill(upstreamURL);
  await page
    .getByLabel("API access credential", { exact: true })
    .fill("fake-r11a-api-token");
  await page
    .getByLabel("Block group id parameter", { exact: true })
    .fill("g1");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page
    .getByRole("button", { name: "Test connection", exact: true })
    .click();
  await expect(page.locator(".probe-notice")).toContainText(
    "Connection successful",
  );
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "r11a-safeline", exact: true }),
  ).toBeVisible();
  await capture(page, "catalog-created-device-en-light");
  await page.goto("/query");
  await page.locator("#query-capability").selectOption("blocklist.read");
  await page
    .getByRole("checkbox", { name: "Select r11a-safeline", exact: true })
    .check();
  await page.getByRole("button", { name: "Run query", exact: true }).click();
  await expect(page.locator(".summary-ok strong")).toHaveText("1");
  await expect(page.getByRole("table")).toContainText("192.0.2.8");
  await expect(page.getByRole("table")).toContainText("198.51.100.0/24");
  await capture(page, "catalog-device-query-en-light");
}

test("R11a real grouped navigation, roles, bookmarks, mobile and catalog installation to device query", async ({
  page,
  browser,
  baseURL,
}) => {
  await mkdir(screenshotDir, { recursive: true });
  observe(page);
  const seen: string[] = [];
  const upstream = createServer((request, response) => {
    const url = new URL(request.url ?? "/", "http://127.0.0.1");
    if (
      request.method !== "GET" ||
      request.headers["api-token"] !== "fake-r11a-api-token"
    ) {
      response.writeHead(400);
      response.end();
      return;
    }
    response.setHeader("Content-Type", "application/json");
    if (url.pathname === "/api/ProfileAPI") {
      seen.push("profile");
      response.end(
        JSON.stringify({
          data: { username: "fixture-user", version: "1.0.0" },
        }),
      );
      return;
    }
    if (
      url.pathname === "/api/IPGroupAPI" &&
      url.searchParams.get("id") === "g1"
    ) {
      seen.push("blocklist");
      response.end(
        JSON.stringify({
          data: { id: "g1", ips: ["192.0.2.8", "198.51.100.0/24"] },
        }),
      );
      return;
    }
    response.writeHead(400);
    response.end();
  });
  await new Promise<void>((resolve) =>
    upstream.listen(0, "127.0.0.1", resolve),
  );
  const address = upstream.address();
  if (!address || typeof address === "string")
    throw new Error("Expected isolated upstream port");
  console.log('R11a local upstream port:', address.port);
  try {
    await login(page, "admin", "fake-e2e-bootstrap-password");
    await page.goto("/");
    const roles = (await (await page.request.get("/api/v1/roles")).json())
      .items;
    const devices = (await (await page.request.get("/api/v1/devices")).json())
      .items;
    const change = await post(page, "/changes", {
      capability: "network.block_ip",
      selector: {
        deviceIds: [
          devices.find(
            (device: { name: string }) => device.name === "secfabric 防火墙 1（模拟）",
          ).id,
        ],
      },
      input: { ip: "192.0.0.0/20" },
      reason: "R11a approval navigation fixture",
      ttl: "1h",
    });
    expect(change.status).toBe("pending_approval");
    await page.reload();
    await expect(
      page.getByRole("heading", { name: "Overview", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("link", { name: "#" + change.id, exact: true }),
    ).toBeVisible();
    await expect(
      page.locator('.quick-link[href="/iam?tab=users"]'),
    ).toBeVisible();
    await capture(page, "overview-en-light");
    await checkMergedPages(page);
    await roleViews(page, browser, baseURL!, roles, change.id);
    const users = (await (await page.request.get("/api/v1/users")).json())
      .items;
    await checkBookmarksAndCommands(
      page,
      users.find(
        (user: { username: string }) => user.username === "r11a.viewer",
      ).id,
    );
    await approvalOnlyWorkflow(page, browser, baseURL!, change.id);
    await optionalPackageJourney(page, `http://127.0.0.1:${address.port}`);
    expect(seen).toContain("profile");
    expect(seen).toContain("blocklist");
    await page.goto("/packages?tab=catalog");
    await appearance(page, "zh-CN", "dark");
    await page
      .getByLabel("搜索包目录", { exact: true })
      .fill("chaitin-safeline-v1-0-0");
    await page.getByLabel(/^分类/).selectOption("waf");
    await page.getByLabel(/^内置级别/).selectOption("optional");
    await expect(page.locator(".catalog-card")).toHaveCount(1);
    await capture(page, "catalog-zh-dark");
    await page.setViewportSize({ width: 390, height: 844 });
    await page.getByRole("button", { name: "打开导航", exact: true }).click();
    await expect(page.locator(".sidebar")).toHaveClass(/sidebar-open/);
    await capture(page, "mobile-navigation-zh-dark");
    await page
      .getByRole("navigation")
      .getByRole("link", { name: "能力包", exact: true })
      .click();
    await expect(page.locator(".sidebar")).not.toHaveClass(/sidebar-open/);
    await expect(page).toHaveURL(/\/packages\?tab=installed$/);
    await page.getByRole("tab", { name: "包目录", exact: true }).click();
    await expect(
      page.getByRole("tab", { name: "包目录", exact: true }),
    ).toHaveAttribute("aria-selected", "true");
    await expect(page.locator(".catalog-card").first()).toBeVisible();
    await capture(page, "mobile-catalog-zh-dark");
    await page
      .getByLabel("搜索包目录", { exact: true })
      .fill("chaitin-safeline-v1-0-0");
    await page.getByLabel(/^分类/).selectOption("waf");
    await page.getByLabel(/^内置级别/).selectOption("optional");
    await expect(page.locator(".catalog-card")).toHaveCount(1);
    await page.locator(".catalog-card").scrollIntoViewIfNeeded();
    await capture(page, "mobile-catalog-card-zh-dark", false);
    await page
      .getByRole("button", { name: "查看 雷池 SafeLine v1.0", exact: true })
      .click();
    const mobileDrawer = page.getByRole("dialog", {
      name: "雷池 SafeLine v1.0",
      exact: true,
    });
    await expect(
      mobileDrawer.getByText("已安装", { exact: true }),
    ).toBeVisible();
    await assertDrawer(page, mobileDrawer);
    await capture(page, "mobile-catalog-drawer-zh-dark");
    expect(applicationErrors).toEqual([]);
  } finally {
    await new Promise<void>((resolve, reject) =>
      upstream.close((error) => (error ? reject(error) : resolve())),
    );
    await writeFile(
      resolve(screenshotDir, "manifest.json"),
      JSON.stringify(
        {
          screenshots,
          applicationErrors,
          upstreamCalls: seen,
          upstreamStopped: true,
          upstreamPort: address.port,
        },
        null,
        2,
      ),
    );
  }
});
