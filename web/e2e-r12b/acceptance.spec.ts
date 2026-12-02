import { test, expect, type Page } from "@playwright/test";
import { mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { startMock, stopMock, type MockProcess } from "../e2e-support/vendor-mock";

type Entry = { id: string; name: string; version: string; path: string; mock: string; tags: string[]; verification: string; capabilities: string[]; datasets: { id: string; kind: string }[]; classification: { totalReadonly: number; confirmed: number; suggested: number } };
type Search = { rows: Record<string, unknown>[]; sources: { deviceName: string; dataset: string; status: string; matched: number; mappingErrors: number }[]; basis: { matched: number } };
const directory = resolve("../.cache/r12b/screenshots");

async function post<T>(page: Page, path: string, data: unknown): Promise<T> {
  const response = await page.request.post("/api/v1" + path, { data });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json() as Promise<T>;
}
async function install(page: Page, entry: Entry): Promise<number> {
  await page.goto("/packages?tab=catalog");
  await page.getByLabel("Search catalog", { exact: true }).fill(entry.name);
  const card = page.locator(".catalog-card");
  await expect(card).toHaveCount(1);
  await card.getByRole("button").first().click();
  const dialog = page.getByRole("dialog");
  const completed = page.waitForResponse((r) => r.url().endsWith("/install") && r.request().method() === "POST");
  await dialog.getByRole("button", { name: "Install", exact: true }).click();
  const response = await completed;
  expect(response.ok(), await response.text()).toBeTruthy();
  const result = await response.json() as { package: { id: number }; unclassifiedCount: number };
  expect(result.unclassifiedCount).toBe(0);
  await expect(dialog.getByText("Installed", { exact: true })).toBeVisible();
  return result.package.id;
}
async function createDevice(page: Page, packageID: number, mock: MockProcess) {
  await page.goto("/devices/new");
  await page.getByLabel("Name", { exact: true }).fill("r12b-huawei");
  await page.getByLabel("Choose a package", { exact: true }).selectOption(String(packageID));
  await page.getByRole("button", { name: "Next", exact: true }).click();
  for (const [label, value] of [["Appliance service URL", mock.url], ["Cloud project identifier", "fake-project"], ["Policy id parameter", "fake-policy"], ["Access identity AK", "fake-mock-ak"], ["Signing secret SK", mock.credential]]) {
    await page.getByLabel(label, { exact: true }).fill(value);
  }
  await page.getByLabel("Target interface reviewed", { exact: true }).check();
  await page.getByLabel("Policy enforced parameter", { exact: true }).check();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Test connection", exact: true }).click();
  await expect(page.locator(".probe-notice")).toContainText("Connection successful");
  const saved = page.waitForResponse((r) => r.url().endsWith("/devices") && r.request().method() === "POST");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  const response = await saved;
  expect(response.ok(), await response.text()).toBeTruthy();
  await expect(page.getByRole("heading", { name: "r12b-huawei", exact: true })).toBeVisible();
  return response.json() as Promise<{ id: number }>;
}

test("R12b reference mapping, governed writes and four raw packages", async ({ page }) => {
  const mocks: MockProcess[] = [], errors: string[] = [], shots: string[] = [], evidence: unknown[] = [];
  const capture = async (name: string) => {
    await expect(page.locator(".loading")).toHaveCount(0);
    expect(errors).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
    await page.screenshot({ path: resolve(directory, name + ".png"), animations: "disabled" });
    shots.push(name + ".png");
  };
  await mkdir(directory, { recursive: true });
  page.on("pageerror", (error) => errors.push(error.message));
  try {
    await post(page, "/auth/login", { username: "admin", password: "fake-e2e-bootstrap-password" });
    await post(page, "/auth/change-password", { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-r12b-changed-password" });
    await page.addInitScript(() => {
      if (!localStorage.getItem("secfabric-language")) localStorage.setItem("secfabric-language", "en");
      if (!localStorage.getItem("secfabric-theme")) localStorage.setItem("secfabric-theme", "light");
    });
    const response = await page.request.get("/api/v1/catalog?pageSize=200");
    expect(response.ok()).toBeTruthy();
    const catalog = await response.json() as { items: Entry[] };
    for (const name of ["qihoo360-firewall-v5-5", "qihoo360-waf-v5-5", "chaitin-muyun-v3", "chaitin-dongjian-v2-8"]) {
      const entry = catalog.items.find((item) => item.name === name)!;
      expect(entry.tags).not.toContain("deferred");
      // Exact R12b raw-only inventories are checked on their frozen releases by
      // the Go history tests. Later patches may add documented data mappings.
      expect(entry.datasets).toEqual(expect.any(Array));
    }
    await page.goto("/packages?tab=catalog");
    await page.getByLabel("Search catalog", { exact: true }).fill("360-");
    await expect(page.locator(".catalog-card")).toHaveCount(2);
    await expect(page.getByText("Deferred", { exact: true })).toHaveCount(0);
    await capture("01-360-raw-en-light");
    await page.evaluate(() => { localStorage.setItem("secfabric-language", "zh-CN"); localStorage.setItem("secfabric-theme", "dark"); });
    await page.reload();
    await page.getByLabel("搜索包目录", { exact: true }).fill("chaitin");
    await expect(page.locator(".catalog-card")).not.toHaveCount(0);
    await expect(page.getByText("暂缓", { exact: true })).toHaveCount(0);
    await capture("02-chaitin-raw-zh-dark");
    await page.evaluate(() => { localStorage.setItem("secfabric-language", "en"); localStorage.setItem("secfabric-theme", "light"); });
    await page.reload();
    const huawei = catalog.items.find((item) => item.name === "huaweicloud-waf")!;
    expect(huawei.classification.confirmed).toBeGreaterThanOrEqual(26);
    expect(huawei.datasets.length).toBeGreaterThanOrEqual(3);
    expect(huawei.capabilities.length).toBeGreaterThanOrEqual(6);
    // S1 keeps the strict cross-second signature difference visible in its evidence grade.
    expect(huawei.verification).toBe("octobus-impl");
    const packageID = await install(page, huawei);
    await capture("03-huawei-installed");
    await page.keyboard.press("Escape");
    const mock = await startMock(huawei.mock, mocks);
    const device = await createDevice(page, packageID, mock);
    await capture("04-huawei-device-created");
    const config = await post<Search>(page, "/data/searches", { kind: "config", selector: { deviceIds: [device.id] }, limit: 5000 });
    expect(config.sources).toHaveLength(3);
    for (const source of config.sources) { expect(source.status, source.dataset).toBe("ok"); expect(source.mappingErrors).toBe(0); expect(source.matched).toBeGreaterThan(0); }
    evidence.push({ config: config.sources });
    for (const capability of ["waf.site.read", "waf.rule.read", "blocklist.read", "allowlist.read"]) {
      const result = await post<{ summary: { ok: number; failed: number }; results: { data: { items: unknown[] } }[] }>(page, "/query/capability", { capability, selector: { deviceIds: [device.id] }, input: capability === "waf.rule.read" ? { siteId: "fake-site-00" } : {}, limit: 1000 });
      expect(result.summary).toMatchObject({ ok: 1, failed: 0 });
      if (capability === "allowlist.read") expect(result.results[0].data.items).toEqual([]);
      else expect(result.results[0].data.items.length).toBeGreaterThan(0);
      evidence.push({ capability, summary: result.summary });
    }
    await page.goto("/data-search");
    await page.getByRole("button", { name: "New query", exact: true }).click();
    await page.getByRole("combobox", { name: "Kind", exact: true }).selectOption("config");
    await page.getByRole("combobox", { name: "Subtype", exact: true }).selectOption("object");
    await page.getByRole("textbox", { name: "Search expression", exact: true }).fill("linux-node-00");
    await page.getByRole("button", { name: /^All devices ·/ }).click();
    await page.getByRole("dialog").getByRole("checkbox", { name: "Select secfabric 防火墙 1（模拟）", exact: true }).check();
    await page.getByRole("dialog").getByRole("checkbox", { name: "Select r12b-huawei", exact: true }).check();
    await page.getByRole("dialog").getByRole("button", { name: "Confirm", exact: true }).click();
    const searched = page.waitForResponse((r) => r.url().endsWith("/data/searches") && r.request().method() === "POST");
    await page.getByRole("button", { name: "Search", exact: true }).click();
    const cross = await (await searched).json() as Search;
    for (const name of ["secfabric 防火墙 1（模拟）", "r12b-huawei"]) expect(cross.sources.some((s) => s.deviceName === name && s.status === "ok" && s.matched > 0), name).toBe(true);
    expect(cross.sources.every((s) => s.mappingErrors === 0)).toBe(true);
    evidence.push({ cross: cross.sources });
    await expect(page.locator(".ds-table tbody")).toContainText("linux-node-00");
    await page.getByRole("button", { name: "Collapse query", exact: true }).click();
    await page.locator(".ds-source").filter({ hasText: "r12b-huawei" }).first().evaluate((element) => {
      const strip = element.parentElement;
      if (strip) strip.scrollTo({ left: strip.scrollWidth, behavior: "instant" });
    });
    await page.setViewportSize({ width: 1440, height: 1500 });
    await capture("05-shared-configuration-inventory");
    await page.setViewportSize({ width: 1440, height: 1000 });
    await page.goto("/query");
    await page.locator("#query-capability").selectOption("blocklist.read");
    await page.getByRole("checkbox", { name: "Select r12b-huawei", exact: true }).check();
    await page.getByLabel("Target", { exact: true }).fill("10.20.0.10");
    await page.getByRole("button", { name: "Run query", exact: true }).click();
    await expect(page.locator(".summary-ok strong")).toHaveText("1");
    await expect(page.getByRole("table")).toContainText("10.20.0.10");
    await capture("06-standard-blocklist-query");
    await page.goto("/response");
    await page.getByRole("button", { name: "Next", exact: true }).click();
    await page.getByRole("checkbox", { name: "Select r12b-huawei", exact: true }).check();
    await page.getByRole("button", { name: "Next", exact: true }).click();
    await page.getByLabel("IP address or CIDR", { exact: true }).fill("192.0.2.222");
    await page.getByLabel("Reason", { exact: true }).fill("Fake R12b incident validation");
    await page.getByRole("button", { name: "Next", exact: true }).click();
    await expect(page.getByText("Guardrails passed", { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Execute now", exact: true }).click();
    await expect(page).toHaveURL(/\/changes\/\d+$/);
    await expect(page.locator(".page-header")).toContainText("Succeeded");
    const summary = page.locator(".governance-summary > div");
    const reasonBox = await summary.nth(1).boundingBox();
    const expiryBox = await summary.nth(2).boundingBox();
    expect(reasonBox).not.toBeNull();
    expect(expiryBox).not.toBeNull();
    expect(expiryBox!.x - reasonBox!.x - reasonBox!.width).toBeGreaterThanOrEqual(16);
    evidence.push({ governedChange: page.url().split("/").at(-1) });
    await capture("07-governed-block-succeeded");
    await page.getByRole("button", { name: "Roll back", exact: true }).click();
    await page.getByRole("dialog").getByLabel("Rollback reason", { exact: true }).fill("Restore mock configuration");
    await page.getByRole("dialog").getByRole("button", { name: "Confirm", exact: true }).click();
    await expect(page.locator(".page-header")).toContainText("Rolled back");
    await capture("08-governed-block-rolled-back");
    const absent = await post<{ results: { data: { items: unknown[] } }[] }>(page, "/query/capability", { capability: "blocklist.read", selector: { deviceIds: [device.id] }, input: { target: "192.0.2.222" } });
    expect(absent.results[0].data.items).toHaveLength(0);
    for (const capability of ["network.block_ip", "network.unblock_ip"]) {
      const change = await post<{ id: number; status: string }>(page, "/changes", { capability, selector: { deviceIds: [device.id] }, input: { ip: "192.0.2.223" }, reason: "Fake R12b lifecycle", ttl: "1h" });
      expect(change.status).toBe("succeeded");
      evidence.push({ capability, status: change.status, changeID: change.id });
      if (capability === "network.unblock_ip") {
        const rolled = await post<{ status: string }>(page, `/changes/${change.id}/rollback`, { reason: "Restore deleted managed mock rule" });
        expect(rolled.status).toBe("rolled_back");
      }
    }
    await page.evaluate(() => { localStorage.setItem("secfabric-language", "zh-CN"); localStorage.setItem("secfabric-theme", "dark"); });
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto("/packages?tab=catalog");
    await page.getByLabel("搜索包目录", { exact: true }).fill("huaweicloud");
    await page.locator(".catalog-card").getByRole("button").first().click();
    await expect(page.getByRole("dialog")).toBeVisible();
    await capture("09-huawei-mobile-detail");
  } finally {
    await Promise.all(mocks.map(stopMock));
    await writeFile(resolve(directory, "manifest.json"), JSON.stringify({ shots, errors, evidence, mocks: mocks.map((m) => ({ id: m.id, url: m.url, pid: m.process.pid, stopped: m.process.exitCode !== null || m.process.signalCode !== null })) }, null, 2) + "\n");
  }
});
