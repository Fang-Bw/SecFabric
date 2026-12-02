import { test, expect, type Page } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import { resolve } from "node:path";
const screenshots = resolve("../.cache/r10c/screenshots");
async function post(page: Page, path: string, data: unknown) {
  const r = await page.request.post("/api/v1" + path, { data });
  expect(r.ok(), await r.text()).toBeTruthy();
  return r.json();
}
async function search(page: Page, q?: string) {
  if (q !== undefined)
    await page.getByRole("textbox", { name: "搜索表达式" }).fill(q);
  const button = page.getByRole("button", { name: "检索", exact: true });
  await expect(button).toBeEnabled();
  const done = page.waitForResponse(
    (r) =>
      r.url().endsWith("/data/searches") && r.request().method() === "POST",
  );
  await button.click();
  const response = await done;
  expect(response.ok(), await response.text()).toBeTruthy();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  return response.json();
}
async function newQuery(page: Page, kind: string, subtype: string, q: string) {
  await page.getByRole("button", { name: "新建查询", exact: true }).click();
  await page
    .getByRole("combobox", { name: "种类", exact: true })
    .selectOption(kind);
  if (subtype)
    await page
      .getByRole("combobox", { name: "子类", exact: true })
      .selectOption(subtype);
  return search(page, q);
}
async function menu(page: Page, name: string) {
  await page.getByRole("button", { name: "调查", exact: true }).first().click();
  const done = page.waitForResponse(
    (r) =>
      r.url().endsWith("/data/searches") && r.request().method() === "POST",
  );
  await page.getByRole("menuitem", { name, exact: true }).click();
  const response = await done;
  expect(response.ok(), await response.text()).toBeTruthy();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  return response.json();
}
async function shot(page: Page, name: string) {
  await page.screenshot({
    path: resolve(screenshots, name + ".png"),
    fullPage: false,
  });
}

async function checkInvestigationMenu(page: Page, position: "first" | "last") {
  const rows = page.locator(".ds-table tbody tr");
  const row = position === "first" ? rows.first() : rows.last();
  const trigger = row.getByRole("button", { name: "调查", exact: true });
  await trigger.scrollIntoViewIfNeeded();
  // Exercise constrained space near the middle, then collision flip above the last row.
  await trigger.evaluate(
    (button, top) => {
      window.scrollBy(0, button.getBoundingClientRect().top - top);
    },
    position === "first" ? 450 : 800,
  );
  await trigger.click();
  const dropdown = page.getByRole("menu");
  await expect(dropdown).toBeInViewport({ ratio: 1 });
  const bounds = await dropdown.evaluate((menu) => ({
    top: menu.getBoundingClientRect().top,
    bottom: menu.getBoundingClientRect().bottom,
    viewport: window.innerHeight,
    height: menu.clientHeight,
    content: menu.scrollHeight,
  }));
  expect(bounds.top).toBeGreaterThanOrEqual(0);
  expect(bounds.bottom).toBeLessThanOrEqual(bounds.viewport);
  if (position === "first")
    expect(bounds.content).toBeGreaterThan(bounds.height);
  else await expect(dropdown).toHaveAttribute("data-side", "top");
  await shot(
    page,
    position === "first" ? "27-menu-first-top-zh" : "29-menu-last-top-zh",
  );
  if (bounds.content > bounds.height) {
    await dropdown.hover();
    await page.mouse.wheel(0, bounds.content);
    await expect
      .poll(() => dropdown.evaluate((menu) => menu.scrollTop))
      .toBeGreaterThan(0);
  }
  const lastItem = dropdown.getByRole("menuitem").last();
  await expect(lastItem).toBeInViewport({ ratio: 1 });
  await shot(
    page,
    position === "first" ? "28-menu-first-bottom-zh" : "30-menu-last-bottom-zh",
  );
  await lastItem.click();
  await expect(page).toHaveURL(/\/response\?capability=/);
  await page.goto("/data-search");
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
}

async function checkIPv4Columns(page: Page) {
  const ips = await page
    .locator(".ds-table tbody tr")
    .first()
    .locator(".ds-ip")
    .evaluateAll((buttons) =>
      buttons.map((button) => {
        const span = button.querySelector("span")!;
        const value = span.textContent!;
        const measure = () => {
          const range = document.createRange();
          range.selectNodeContents(span);
          return {
            text: range.getBoundingClientRect().width,
            available: span.getBoundingClientRect().width,
          };
        };
        const actual = measure();
        // Also verify a maximum-length IPv4 using the real cell, font and icon spacing.
        span.textContent = "255.255.255.255";
        const longest = measure();
        span.textContent = value;
        const cell = button.closest("td")!;
        return {
          value,
          actual,
          longest,
          iconCount: button.querySelectorAll("svg").length,
          right: cell.getBoundingClientRect().right,
          actionsLeft: cell
            .parentElement!.querySelector(".ds-actions")!
            .getBoundingClientRect().left,
        };
      }),
    );
  expect(ips).toHaveLength(3);
  for (const [index, ip] of ips.entries()) {
    expect(ip.actual.text, ip.value).toBeLessThanOrEqual(ip.actual.available);
    expect(
      ip.longest.text,
      `maximum IPv4 in column ${index}`,
    ).toBeLessThanOrEqual(ip.longest.available);
    expect(ip.right).toBeLessThanOrEqual(ip.actionsLeft);
    expect(ip.iconCount).toBe(index === 0 ? 1 : 0);
  }
}

test("R10 complete federated investigation, governed response, export, recovery and responsive UI", async ({
  page,
  browser,
  baseURL,
}) => {
  await mkdir(screenshots, { recursive: true });
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await post(page, "/auth/login", {
    username: "admin",
    password: "fake-e2e-bootstrap-password",
  });
  await post(page, "/auth/change-password", {
    currentPassword: "fake-e2e-bootstrap-password",
    newPassword: "fake-r10-changed-password",
  });
  await page.goto("/data-search");
  await expect(
    page.getByRole("heading", { name: "数据检索", exact: true }),
  ).toBeVisible();
  await shot(page, "01-empty-zh");
  let result = await search(page, "host_ip=10.20.0.10 pname=curl");
  expect(
    result.sources.map((s: { deviceName: string }) => s.deviceName).sort(),
  ).toEqual(["secfabric EDR（模拟）", "secfabric HIDS（模拟）"]);
  await expect(
    page.locator(".ds-source").filter({ hasText: "secfabric HIDS（模拟）" }),
  ).toContainText("下推 2");
  await expect(
    page.locator(".ds-source").filter({ hasText: "secfabric EDR（模拟）" }),
  ).toContainText("下推 0");
  await expect(page.locator(".ds-chip").first()).toContainText("本地");
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "02-process-search-zh");
  // Every default data column fits beside the field panel at 1440×900.
  const geometry = await page.locator(".ds-table").evaluate((table) => {
    const region = table.parentElement!.getBoundingClientRect();
    const actions = table
      .querySelector("th.ds-actions")!
      .getBoundingClientRect();
    return [
      ...table.querySelectorAll("thead th:not(.ds-actions):not(.ds-expand)"),
    ].map((th) => ({
      text: th.textContent,
      left: th.getBoundingClientRect().left,
      right: th.getBoundingClientRect().right,
      width: th.getBoundingClientRect().width,
      regionLeft: region.left,
      actionsLeft: actions.left,
    }));
  });
  expect(geometry).toHaveLength(8);
  expect(
    geometry.find((column) => column.text === "命令行")!.width,
  ).toBeGreaterThan(
    1.5 * geometry.find((column) => column.text === "进程名")!.width,
  );
  for (const column of geometry) {
    expect(column.left, column.text ?? "").toBeGreaterThanOrEqual(
      column.regionLeft,
    );
    expect(column.right, column.text ?? "").toBeLessThanOrEqual(
      column.actionsLeft + 1,
    );
    expect(column.width, column.text ?? "").toBeGreaterThan(40);
  }
  await expect(page.locator(".ds-basis").first()).toContainText(
    `基于命中的 ${result.basis.matched} 条（共获取 ${result.basis.fetched} 条）`,
  );
  result = await menu(page, "按 进程名 筛选：curl");
  expect(result.basis.matched).toBeGreaterThan(0);
  await page.locator(".ds-source").filter({ hasText: "secfabric EDR（模拟）" }).click();
  await expect(page.getByRole("dialog")).toContainText("本地校验 3");
  await shot(page, "03-source-detail-zh");
  await page.getByRole("button", { name: "关闭", exact: true }).click();
  await page.getByRole("button", { name: "添加筛选", exact: true }).click();
  await expect(
    page.getByRole("combobox", { name: "条件", exact: true }),
  ).toBeDisabled();
  await page.getByRole("dialog").getByLabel("搜索字段").fill("euser");
  await page.getByRole("option", { name: /euser/ }).click();
  await page.getByRole("dialog").getByLabel("值", { exact: true }).fill("root");
  await shot(page, "04-filter-zh");
  await page.getByRole("button", { name: "确认", exact: true }).click();
  await search(page);
  await page
    .getByRole("button", { name: "进程名 · 前 10 个值", exact: true })
    .click();
  await expect(page.getByRole("dialog")).toContainText("curl");
  await shot(page, "05-facet-zh");
  await page
    .getByRole("button", { name: "加入筛选 curl", exact: true })
    .click();
  await expect(page.locator(".ds-chips")).toContainText("curl");
  await search(page);
  const histogram = page.locator(".ds-bars"),
    bounds = await histogram.boundingBox();
  expect(bounds).toBeTruthy();
  const previous = result.id;
  await page.mouse.move(bounds!.x + 1, bounds!.y + 20);
  await page.mouse.down();
  await page.mouse.move(bounds!.x + bounds!.width - 1, bounds!.y + 25, {
    steps: 8,
  });
  const brush = page.waitForResponse(
    (r) =>
      r.url().endsWith("/data/searches") && r.request().method() === "POST",
  );
  await page.mouse.up();
  result = await (await brush).json();
  expect(result.id).not.toBe(previous);
  await expect(page.locator(".ds-summary")).not.toContainText("最近 1 小时");
  await page.getByRole("button", { name: "展开第 1 行", exact: true }).click();
  await expect(page.locator(".ds-row-detail summary")).toBeVisible();
  await page.locator(".ds-row-detail summary").click();
  await shot(page, "06-row-expanded-zh");
  result = await menu(page, "查看相关告警");
  expect(
    result.rows.some((r: { host_ip: string }) => r.host_ip === "10.20.0.10"),
  ).toBeTruthy();
  await checkInvestigationMenu(page, "first");
  await checkInvestigationMenu(page, "last");
  await checkIPv4Columns(page);
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "07-alerts-zh");
  const repeatedTargetRow = result.rows.findIndex(
    (row: { host_ip: string; dst_ip: string }) => row.host_ip === row.dst_ip,
  );
  expect(repeatedTargetRow).toBeGreaterThanOrEqual(0);
  await page
    .locator(".ds-table tbody tr")
    .nth(repeatedTargetRow)
    .getByRole("button", { name: "调查", exact: true })
    .click();
  for (const label of [
    "封禁 IP · 10.20.0.10",
    "解封 IP · 10.20.0.10",
    "查情报：10.20.0.10",
  ])
    await expect(
      page.getByRole("menuitem", { name: label, exact: true }),
    ).toHaveCount(1);
  await shot(page, "25-investigation-dedup-zh");
  await page.keyboard.press("Escape");
  await menu(page, "查看网络连接");
  await page.getByRole("button", { name: "展开第 1 行", exact: true }).click();
  await expect(page.locator(".ds-row-detail")).toContainText("203.0.113.66");
  result = await menu(page, "查情报：203.0.113.66");
  expect(
    result.rows.some(
      (r: { ioc_value: string }) => r.ioc_value === "203.0.113.66",
    ),
  ).toBeTruthy();
  await expect(
    page.locator('.ds-tabs [role="tab"][aria-selected="true"]'),
  ).toBeInViewport({ ratio: 0.99 });
  expect(result.basis.matched).toBe(1);
  await expect(page.locator(".ds-table tbody")).toContainText("恶意");
  expect(result.rows[0]).toMatchObject({
    reputation: "malicious",
    confidence: 98,
  });
  expect(result.rows[0].host_ip).toBeUndefined();
  const intelColumns = page.locator(".ds-table thead");
  for (const label of [
    "IOC值",
    "子类",
    "信誉",
    "置信度",
    "标签",
    "情报来源",
    "最近发现",
    "来源设备",
  ])
    await expect(
      intelColumns.getByRole("columnheader", { name: label, exact: true }),
    ).toBeVisible();
  await expect(
    intelColumns.getByRole("columnheader", { name: "主机IP", exact: true }),
  ).toHaveCount(0);
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "08-intel-zh");
  const intelSession = result.id;
  let searchPosts = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/data/searches") && r.method() === "POST")
      searchPosts++;
  });
  // Match the current target through x-sf-target, then keep the full governance flow.
  await page.getByRole("button", { name: "调查", exact: true }).first().click();
  await page
    .getByRole("menuitem", { name: "封禁 IP · 203.0.113.66", exact: true })
    .click();
  await expect(page).toHaveURL(/\/response\?capability=network.block_ip/);
  await expect(page.getByLabel("能力", { exact: true })).toHaveValue(
    "network.block_ip",
  );
  await page.getByRole("button", { name: "下一步", exact: true }).click();
  await page
    .getByRole("checkbox", { name: "选择 secfabric 防火墙 1（模拟）", exact: true })
    .check();
  await page.getByRole("button", { name: "下一步", exact: true }).click();
  await expect(page.getByLabel("IP 地址或网段", { exact: true })).toHaveValue(
    "203.0.113.66",
  );
  await expect(
    page.getByRole("textbox", { name: "变更原因", exact: true }),
  ).toHaveValue(/来自数据检索/);
  await shot(page, "09-response-prefill-zh");
  await page.getByRole("button", { name: "下一步", exact: true }).click();
  await expect(page.getByText("L1", { exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "立即执行", exact: true }).click();
  await expect(page).toHaveURL(/\/changes\/\d+/);
  await expect
    .poll(async () => {
      const id = new URL(page.url()).pathname.split("/").at(-1);
      const r = await page.request.get("/api/v1/changes/" + id);
      return (await r.json()).status;
    })
    .toBe("succeeded");
  // Return to query tabs; the state is local per user and survives navigation/reload.
  const restored = page.waitForResponse((r) =>
    r.url().includes(`/data/searches/${intelSession}/events`),
  );
  await page.goto("/data-search");
  expect((await restored).ok()).toBeTruthy();
  await expect(page.locator(".ds-table tbody")).toContainText("203.0.113.66");
  expect(searchPosts).toBe(0);
  expect(await page.evaluate(() => JSON.stringify(localStorage))).not.toContain(
    intelSession,
  );
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "24-restored-session-zh");
  result = await newQuery(page, "asset", "software", "host_ip=10.20.0.10");
  expect(JSON.stringify(result.rows).toLowerCase()).toContain("log4j");
  result = await menu(page, "查看该主机漏洞");
  expect(JSON.stringify(result.rows)).toContain("CVE-2021-44228");
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "10-vulnerabilities-zh");
  result = await menu(page, "查看该主机风险");
  expect(result.rows.length).toBeGreaterThan(0);
  await newQuery(
    page,
    "event",
    "login",
    "host_ip=10.20.0.10 login_result=failure",
  );
  await newQuery(
    page,
    "event",
    "login",
    "host_ip=10.20.0.10 login_result=success",
  );
  await newQuery(page, "intel", "domain", "ioc_value=c2.attack.example");
  await page.getByRole("button", { name: "导出全部", exact: true }).click();
  for (const format of ["CSV", "JSON"]) {
    const download = page.waitForEvent("download");
    await page.getByRole("button", { name: format, exact: true }).click();
    const file = await download;
    expect(file.suggestedFilename()).toMatch(
      /^secfabric-intel-\d{8}T\d{6}Z\.(csv|json)$/,
    );
    await file.saveAs(
      resolve("../.cache/r10c", `export.${format.toLowerCase()}`),
    );
    await expect(page.getByRole("status")).toContainText("未截断");
  }
  await expect(
    page.getByRole("dialog").getByTitle("ioc_value", { exact: true }),
  ).toHaveText("IOC值");
  await shot(page, "11-export-zh");
  await page.getByRole("button", { name: "关闭", exact: true }).click();
  await page.getByRole("button", { name: "保存查询", exact: true }).click();
  await page.getByLabel("名称", { exact: true }).fill("R10 攻击链调查");
  await page.getByLabel("共享", { exact: true }).check();
  await page.getByRole("button", { name: "保存", exact: true }).click();
  await expect(page.getByText("查询已保存。")).toBeVisible();
  await page.getByRole("button", { name: "保存的查询", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("R10 攻击链调查");
  await shot(page, "12-saved-zh");
  await page
    .getByRole("button", { name: "在新标签恢复", exact: true })
    .first()
    .click();
  await expect(
    page.getByRole("tab", { name: "R10 攻击链调查", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "查询记录", exact: true }).click();
  await page
    .getByRole("button", { name: "在新标签恢复", exact: true })
    .first()
    .click();
  await search(page);
  await newQuery(page, "event", "network_connection", "host_ip=10.20.0.10");
  await expect(
    page.getByText("部分数据源失败；其余结果正常展示。", { exact: true }),
  ).toBeVisible();
  const failedSource = page
    .locator(".ds-source")
    .filter({ hasText: "secfabric NDR 故障（模拟）" });
  await expect(failedSource).not.toContainText("拉取 0 条");
  await expect(failedSource).toContainText("设备服务暂不可用，请稍后重试。");
  await failedSource.click();
  await expect(page.getByRole("dialog")).not.toContainText("queryErrors.");
  await shot(page, "13-partial-zh");
  await page.getByRole("button", { name: "关闭", exact: true }).click();
  await page.evaluate(() => {
    localStorage.setItem("secfabric-language", "en");
    localStorage.setItem("secfabric-theme", "dark");
  });
  await page.reload();
  await expect(
    page.getByRole("heading", { name: "Data search", exact: true }),
  ).toBeVisible();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  await shot(page, "14-search-en-dark");
  await page.locator('.ds-tabs [role="tab"]').first().click();
  // The oldest server session has been evicted by the completed investigation chain.
  await page
    .getByRole("button", { name: "Search again", exact: true })
    .first()
    .click();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  const actionBounds = await page
    .locator(".ds-table tbody tr .ds-actions")
    .first()
    .evaluate((cell) => ({
      right: cell.getBoundingClientRect().right,
      arrowRight: cell.querySelector("svg")!.getBoundingClientRect().right,
    }));
  expect(actionBounds.arrowRight).toBeLessThanOrEqual(actionBounds.right);
  await page
    .locator(".ds-results-header")
    .evaluate((header) => header.scrollIntoView({ block: "center" }));
  await shot(page, "26-process-results-en-dark");
  await page.locator('.ds-tabs [role="tab"]').last().click();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();

  await page
    .getByRole("button", { name: "Field reference", exact: true })
    .click();
  await shot(page, "15-fields-en-dark");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page
    .getByRole("button", { name: "Syntax reference", exact: true })
    .click();
  await shot(page, "16-syntax-en-dark");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page
    .getByRole("button", { name: "Add processing", exact: true })
    .click();
  await shot(page, "17-processing-en-dark");
  await page
    .getByRole("dialog")
    .getByRole("checkbox", { name: "Host IP", exact: true })
    .check();
  await page.getByRole("button", { name: "Confirm", exact: true }).click();
  await expect(page.locator(".ds-group-results tbody")).toContainText(
    "10.20.0.10",
  );
  await page
    .getByRole("button", { name: "Collapse query", exact: true })
    .click();
  await page.locator(".ds-results-header").scrollIntoViewIfNeeded();
  await shot(page, "22-results-en-dark");
  await page.locator(".ds-group-results").scrollIntoViewIfNeeded();
  await shot(page, "23-groups-en-dark");
  await page.getByRole("button", { name: "Expand query", exact: true }).click();
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.locator(".sidebar")).not.toBeInViewport();
  await expect(
    page.locator('.ds-tabs [role="tab"][aria-selected="true"]'),
  ).toBeInViewport({ ratio: 0.99 });
  await expect(page.locator(".ds-tab-active")).toBeInViewport({ ratio: 0.99 });
  await shot(page, "18-search-mobile-dark");
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "Fields", exact: true }).click();
  const fieldDrawer = page.getByRole("dialog");
  const facetIcon = fieldDrawer
    .getByRole("button", { name: "Host IP · Top 10 values", exact: true })
    .locator("svg");
  await expect(facetIcon).toBeVisible();
  expect((await facetIcon.boundingBox())!.width).toBeGreaterThanOrEqual(12);
  await expect(
    fieldDrawer.getByRole("button", { name: "Move host_ip up", exact: true }),
  ).toBeVisible();
  await shot(page, "19-fields-mobile-dark");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page
    .getByRole("tab", {
      name: "Log analysis (built-in collection)",
      exact: true,
    })
    .click();
  await shot(page, "20-collected-mobile-dark");
  // Native viewer role must not see either navigation or command results.
  const roles = (await (await page.request.get("/api/v1/roles")).json()).items;
  await post(page, "/users", {
    username: "r10.viewer",
    password: "fake-r10-initial-password",
    roleIds: [roles.find((r: { name: string }) => r.name === "viewer").id],
  });
  const context = await browser.newContext({ baseURL });
  try {
    const viewer = await context.newPage();
    await post(viewer, "/auth/login", {
      username: "r10.viewer",
      password: "fake-r10-initial-password",
    });
    await post(viewer, "/auth/change-password", {
      currentPassword: "fake-r10-initial-password",
      newPassword: "fake-r10-view-changed-password",
    });
    await viewer.goto("/");
    await expect(
      viewer.getByRole("link", { name: "数据检索", exact: true }),
    ).toHaveCount(0);
    await viewer.keyboard.press("Control+k");
    await expect(
      viewer.getByRole("option", { name: "数据检索", exact: true }),
    ).toHaveCount(0);
  } finally {
    await context.close();
  }
  await page.setViewportSize({ width: 1440, height: 1100 });
  const packages = (await (await page.request.get("/api/v1/packages")).json())
    .items;
  const datasetPackage = packages.find(
    (p: { name: string }) => p.name === "demo-hids",
  );
  await page.goto("/packages/" + datasetPackage.id);
  await page.getByRole("tab", { name: "Datasets", exact: true }).click();
  await expect(
    page.getByText("Event / Process Start", { exact: true }),
  ).toBeVisible();
  await expect(page.getByText("Time range is not pushed down", { exact: true }).first()).toBeVisible();
  await shot(page, "21-package-datasets-en-dark");
  expect(errors).toEqual([]);
});
