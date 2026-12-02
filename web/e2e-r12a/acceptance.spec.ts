import { expectCatalogPages, sourceCatalog } from "../e2e-support/catalog-fleet";
import { test, expect, type Page } from "@playwright/test";
import { startMock, stopMock, type MockProcess } from "../e2e-support/vendor-mock";
import { mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";

const screenshots = resolve("../.cache/r12a/screenshots");
const targets = [
  { path: "waf/chaitin-safeline-v1-0-0", name: "r12a-safeline" },
  { path: "firewall/sangfor-af-v8-0-85", name: "r12a-af85" },
  { path: "firewall/sangfor-af-v8-0-48", name: "r12a-af48" },
  { path: "firewall/qianxin-secgate3600-v3-6-6-0", name: "r12a-secgate" },
  { path: "edr/huorong-edr-v1-0", name: "r12a-huorong" },
  { path: "identity/sangfor-atrust-v3", name: "r12a-atrust" },
  { path: "firewall/threatbook-onesig-v2-5-3-20250710", name: "r12a-onesig-20250710" },
  { path: "firewall/threatbook-onesig-v2-5-3-20260321", name: "r12a-onesig-20260321" },
];
const standardReadonly = new Set([
  "device.health", "device.status.read", "blocklist.read", "allowlist.read",
  "network.address_group.read", "network.policy.read", "waf.site.read", "waf.rule.read", "host.isolation.read",
]);
type ObjectValue = Record<string, unknown>;
type CatalogEntry = {
  id: string; name: string; version: string; path: string; mock: string;
  productVersions: string; vendor: { title: Record<string, string> }; product: { title: Record<string, string> };
  capabilities: string[]; datasets: { id: string; kind: string; dataTypes: string[] }[];
  classification: { suggested: number; confirmed: number; totalReadonly: number };
};
type Device = { id: number; name: string; packageName: string; packageVersion: string };
type Source = { deviceName: string; dataset: string; status: string; matched: number; mappingErrors: number };
type Search = { id: string; sources: Source[]; rows: ObjectValue[]; basis: { matched: number } };
type CapabilityResult = {
  summary: { ok: number; failed: number; timeout: number; unsupported: number };
  results: { status: string; data?: ObjectValue }[];
};
type Provisioned = { entry: CatalogEntry; device: Device; mock: MockProcess };
type Evidence = { shots: string[]; errors: string[]; datasets: ObjectValue[]; capabilities: ObjectValue[] };

async function post<T>(page: Page, path: string, data: unknown): Promise<T> {
  const response = await page.request.post("/api/v1" + path, { data });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json() as Promise<T>;
}
async function get<T>(page: Page, path: string): Promise<T> {
  const response = await page.request.get("/api/v1" + path);
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json() as Promise<T>;
}


function catalogTitle(entry: CatalogEntry) {
  const version = entry.productVersions.replace(/^=/, "").replace(/ D(\d{4})(\d{2})(\d{2})$/, " ($1-$2-$3)");
  return `${entry.product.title.en} ${/^\d/.test(version) ? "v" + version : version}`;
}
async function capture(page: Page, evidence: Evidence, name: string, fullPage = false) {
  await expect(page.locator(".loading")).toHaveCount(0);
  expect(evidence.errors).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), `${name}: page overflow`).toBe(false);
  const viewport = page.viewportSize();
  try {
    // Chromium's fullPage protocol capture can displace fixed elements after a
    // preceding scrolled query. Capture the actual taller viewport instead.
    if (fullPage && viewport) {
      const height = await page.evaluate(() => document.documentElement.scrollHeight);
      await page.setViewportSize({ ...viewport, height });
    }
    await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
    await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(0);
    await page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
    await page.screenshot({ path: resolve(screenshots, name + ".png"), fullPage: false, animations: "disabled" });
    evidence.shots.push(name + ".png");
  } finally {
    if (fullPage && viewport) await page.setViewportSize(viewport);
  }
}
async function appearance(page: Page, language: string, theme: string) {
  await page.evaluate(({ language, theme }) => {
    localStorage.setItem("secfabric-language", language);
    localStorage.setItem("secfabric-theme", theme);
  }, { language, theme });
  await page.reload();
}

async function installFromCatalog(page: Page, entry: CatalogEntry) {
  const title = catalogTitle(entry);
  await page.goto("/packages?tab=catalog");
  await page.getByLabel("Search catalog", { exact: true }).fill(entry.name);
  const card = page.locator(".catalog-card").filter({ has: page.getByRole("heading", { name: title, exact: true }) });
  await expect(card).toHaveCount(1);
  await card.getByRole("button", { name: `View ${title}`, exact: true }).click();
  const drawer = page.getByRole("dialog");
  await expect(drawer).toBeVisible();
  const completed = page.waitForResponse((response) => response.url().includes("/catalog/") && response.url().endsWith("/install") && response.request().method() === "POST");
  await drawer.getByRole("button", { name: "Install", exact: true }).click();
  const response = await completed;
  expect(response.ok(), await response.text()).toBeTruthy();
  const installed = await response.json() as { package: { id: number }; unclassifiedCount: number };
  expect(installed.unclassifiedCount).toBe(0);
  await expect(drawer.getByText("Installed", { exact: true })).toBeVisible();
  return installed.package.id;
}
function credentials(entry: CatalogEntry, mock: MockProcess) {
  const config: ObjectValue = { base_url: mock.url, tls_verify: true };
  let secrets: ObjectValue;
  if (entry.path.includes("safeline")) { config.block_group_id = "17"; secrets = { api_token: mock.credential }; }
  else if (entry.path.includes("sangfor-af")) { config.username = "demo"; config.block_group_uuid = "story-deny"; secrets = { password: mock.credential }; }
  else if (entry.path.includes("secgate")) secrets = { username: "demo", password: mock.credential };
  else if (entry.path.includes("huorong")) secrets = { secret_id: "demo", secret_key: mock.credential };
  else if (entry.path.includes("atrust")) { config.lang = "zh-CN"; secrets = { app_id: "fake-mock-api-id", app_secret: mock.credential }; }
  else { config.username = "demo"; config.api_prefix = ""; config.oaep_hash = entry.path.includes("20260321") ? "sha256" : "sha1"; secrets = { password: mock.credential, api_key: "fake-mock-api-key", api_secret: mock.credential }; }
  return { config, secrets };
}
async function createSafelineInUI(page: Page, packageID: number, mock: MockProcess): Promise<Device> {
  await page.goto("/devices/new");
  await page.getByLabel("Name", { exact: true }).fill("r12a-safeline");
  await page.getByLabel("Choose a package", { exact: true }).selectOption(String(packageID));
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByLabel("Appliance service URL", { exact: true }).fill(mock.url);
  await page.getByLabel("API access credential", { exact: true }).fill(mock.credential);
  await page.getByLabel("Block group id parameter", { exact: true }).fill("17");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Test connection", exact: true }).click();
  await expect(page.locator(".probe-notice")).toContainText("Connection successful");
  const saved = page.waitForResponse((response) => response.url().endsWith("/devices") && response.request().method() === "POST");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  const response = await saved;
  expect(response.ok(), await response.text()).toBeTruthy();
  await expect(page.getByRole("heading", { name: "r12a-safeline", exact: true })).toBeVisible();
  return response.json() as Promise<Device>;
}
async function provision(page: Page, live: MockProcess[], evidence: Evidence) {
  const catalog = await get<{ items: CatalogEntry[] }>(page, "/catalog?pageSize=200");
  const entries: Provisioned[] = [];
  for (const target of targets) {
    const entry = catalog.items.find((item) => item.path.replace(/^packages\//, "") === target.path);
    expect(entry, target.path).toBeTruthy();
    if (!entry) throw new Error(`Catalog entry missing: ${target.path}`);
    expect(entry.classification.suggested, target.path).toBe(0);
    expect(entry.classification.confirmed).toBe(entry.classification.totalReadonly);
    expect(entry.datasets.length, target.path).toBeGreaterThan(0);
    const mock = await startMock(entry.mock, live);
    const packageID = await installFromCatalog(page, entry);
    if (target.name === "r12a-safeline") await capture(page, evidence, "02-safeline-installed-en-light");
    await page.keyboard.press("Escape");
    const device = target.name === "r12a-safeline" ? await createSafelineInUI(page, packageID, mock) : await post<Device>(page, "/devices", {
      name: target.name, packageName: entry.name, packageVersion: entry.version, enabled: true,
      labels: { round: "r12a" }, ...credentials(entry, mock),
    });
    expect(device.packageVersion).toBe(entry.version);
    entries.push({ entry, device, mock });
    if (target.name === "r12a-safeline") await capture(page, evidence, "03-device-created-en-light");
  }
  return entries;
}

async function verifyDataAndCapabilities(page: Page, entries: Provisioned[], evidence: Evidence) {
  for (const { entry, device } of entries) {
    const kinds = [...new Set(entry.datasets.map((dataset) => dataset.kind))];
    for (const kind of kinds) {
      const result = await post<Search>(page, "/data/searches", { kind, selector: { deviceIds: [device.id] }, time: { earliest: "-24h", latest: "now" }, limit: 5000 });
      expect(result.basis.matched, `${device.name}/${kind}`).toBeGreaterThan(0);
      for (const source of result.sources) {
        expect(source.status, `${device.name}/${source.dataset}`).toBe("ok");
        expect(source.mappingErrors, `${device.name}/${source.dataset}`).toBe(0);
        const populatedNeutralBlacklist = ["r12a-af85", "r12a-af48"].includes(device.name) && source.dataset === "config-blacklist";
        if (populatedNeutralBlacklist) expect(source.matched, `${device.name}/${source.dataset}`).toBeGreaterThanOrEqual(2);
        else expect(source.matched, `${device.name}/${source.dataset}`).toBeGreaterThan(0);
      }
      evidence.datasets.push({ device: device.name, kind, sources: result.sources });
    }
    if (["r12a-af85", "r12a-af48"].includes(device.name)) {
      const story = await post<CapabilityResult>(page, "/query/capability", { capability: "blocklist.read", selector: { deviceIds: [device.id] }, input: { target: "203.0.113.66" } });
      expect(story.summary).toMatchObject({ ok: 1, failed: 0, timeout: 0, unsupported: 0 });
      expect(story.results[0].data?.items).toHaveLength(0);
    }
    for (const capability of entry.capabilities.filter((id) => standardReadonly.has(id))) {
      const result = await post<CapabilityResult>(page, "/query/capability", { capability, selector: { deviceIds: [device.id] }, input: {}, limit: 1000 });
      expect(result.summary, `${device.name}/${capability}`).toMatchObject({ ok: 1, failed: 0, timeout: 0, unsupported: 0 });
      if (capability.endsWith(".read") && capability !== "device.status.read") expect(Array.isArray(result.results[0].data?.items)).toBe(true);
      if (capability === "device.health") expect(result.results[0].data?.status).toBe("ok");
      evidence.capabilities.push({ device: device.name, capability, summary: result.summary });
    }
  }
  const result = await post<CapabilityResult>(page, "/query/capability", { capability: "device.status.read", selector: { deviceIds: entries.map(({ device }) => device.id) }, input: {} });
  expect(result.summary).toMatchObject({ unsupported: 8, failed: 0, timeout: 0 });
}
async function searchInUI(page: Page, kind: string, subtype: string, expression: string): Promise<Search> {
  await page.goto("/data-search");
  await page.getByRole("button", { name: "New query", exact: true }).click();
  await page.getByRole("combobox", { name: "Kind", exact: true }).selectOption(kind);
  await page.getByRole("combobox", { name: "Subtype", exact: true }).selectOption(subtype);
  if (["alert", "event", "metric"].includes(kind)) await page.getByRole("combobox", { name: "Time range", exact: true }).selectOption("-24h");
  else await expect(page.getByText("Current state (collection time)", {exact:true})).toBeVisible();
  await page.getByRole("textbox", { name: "Search expression", exact: true }).fill(expression);
  const completed = page.waitForResponse((response) => response.url().endsWith("/data/searches") && response.request().method() === "POST");
  await page.getByRole("button", { name: "Search", exact: true }).click();
  const response = await completed;
  expect(response.ok(), await response.text()).toBeTruthy();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  await page.getByRole("button", { name: "Collapse query", exact: true }).click();
  return response.json() as Promise<Search>;
}
function expectMatchedSources(result: Search, names: string[]) {
  for (const name of names) expect(result.sources.some((source) => source.deviceName === name && source.status === "ok" && source.matched > 0), name).toBe(true);
}
async function captureSearch(page: Page, evidence: Evidence, name: string, vendor: string, address: string) {
  await expect(page.locator(".ds-table tbody")).toContainText(address);
  await page.locator(".ds-source").filter({ hasText: vendor }).first().evaluate((element) => {
    const strip = element.parentElement;
    if (strip) strip.scrollTo({ left: strip.scrollLeft + element.getBoundingClientRect().left - strip.getBoundingClientRect().left, behavior: "instant" });
  });
  await capture(page, evidence, name, true);
}
async function crossSourceUI(page: Page, evidence: Evidence) {
  const alerts = await searchInUI(page, "alert", "", "host_ip=10.20.0.10");
  expectMatchedSources(alerts, ["secfabric HIDS（模拟）", "secfabric EDR（模拟）", "r12a-safeline"]);
  await captureSearch(page, evidence, "04-shared-victim-alerts-en-light", "r12a-safeline", "10.20.0.10");
  const config = await searchInUI(page, "config", "", "");
  expectMatchedSources(config, ["r12a-af85", "r12a-af48"]);
  expect(config.sources.some((source) => source.deviceName.startsWith("secfabric 防火墙 ") && source.matched > 0)).toBe(true);
  const legacyObjects = await searchInUI(page, "config", "object", "");
  expect(legacyObjects.sources.some((source) => ["r12a-af85", "r12a-af48"].includes(source.deviceName) && ["config-policy", "config-address-group"].includes(source.dataset))).toBe(false);
  const inventory = await searchInUI(page, "config", "address_group", "linux-node-00");
  expectMatchedSources(inventory, ["r12a-af85", "r12a-af48"]);
  await captureSearch(page, evidence, "05-federated-configuration-en-light", "r12a-af85", "linux-node-00");
  const assets = await searchInUI(page, "asset", "host", "host_ip=10.20.0.10");
  expectMatchedSources(assets, ["secfabric HIDS（模拟）", "r12a-huorong"]);
  await captureSearch(page, evidence, "06-shared-victim-assets-en-light", "r12a-huorong", "10.20.0.10");
  for (const [scenario, result] of [["shared victim alerts", alerts], ["federated configuration", config], ["legacy objects exclude migrated configuration", legacyObjects], ["shared victim assets", assets], ["shared host configuration", inventory]] as const) {
    for (const source of result.sources.filter((source) => source.deviceName.startsWith("r12a-"))) expect(source.status, `${scenario}/${source.deviceName}/${source.dataset}`).toBe("ok");
    evidence.datasets.push({ scenario, sources: result.sources });
  }
}
async function capabilityAndStatusUI(page: Page, entries: Provisioned[], evidence: Evidence) {
  await page.goto("/query");
  await page.locator("#query-capability").selectOption("blocklist.read");
  for (const name of ["r12a-safeline", "r12a-af85", "r12a-af48"]) await page.getByRole("checkbox", { name: `Select ${name}`, exact: true }).check();
  await page.getByRole("button", { name: "Run query", exact: true }).click();
  await expect(page.locator(".summary-ok strong")).toHaveText("3");
  await expect(page.getByRole("table")).not.toContainText("203.0.113.66");
  await capture(page, evidence, "07-empty-managed-blocklists-en-light");
  const devices = await get<{ items: Device[] }>(page, "/devices?pageSize=200");
  const demo = devices.items.find((device) => device.packageName === "demo-firewall");
  expect(demo).toBeTruthy();
  await page.goto(`/devices/${demo!.id}`);
  await page.getByRole("tab", { name: "Operational status", exact: true }).click();
  await expect(page.locator(".device-status-grid")).toBeVisible();
  await capture(page, evidence, "08-demo-operational-status-en-light");
  await page.goto(`/devices/${entries[0].device.id}`);
  await page.getByRole("tab", { name: "Operational status", exact: true }).click();
  await expect(page.getByText("This package does not provide device.status.read.", { exact: true })).toBeVisible();
  await capture(page, evidence, "09-vendor-status-unsupported-en-light");
}

 test("R12a installs eight catalog packages, joins seeded vendor data and checks standard readonly capabilities", async ({ page }) => {
  const evidence: Evidence = { shots: [], errors: [], datasets: [], capabilities: [] };
  const live: MockProcess[] = [];
  await mkdir(screenshots, { recursive: true });
  page.on("pageerror", (error) => evidence.errors.push(error.message));
  try {
    await post(page, "/auth/login", { username: "admin", password: "fake-e2e-bootstrap-password" });
    await post(page, "/auth/change-password", { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-r12a-changed-password" });
    await page.addInitScript(() => {
      if (!localStorage.getItem("secfabric-language")) localStorage.setItem("secfabric-language", "en");
      if (!localStorage.getItem("secfabric-theme")) localStorage.setItem("secfabric-theme", "light");
    });
    const entries = await provision(page, live, evidence);
    await page.goto("/packages?tab=catalog");
    await expectCatalogPages(page);
    await page.getByRole("combobox", { name: "Verification", exact: true }).selectOption("octobus-impl");
    await expectCatalogPages(page, sourceCatalog.filter(entry => entry.verification === "octobus-impl"));
    await capture(page, evidence, "01-eight-packages-installed-en-light");
    await verifyDataAndCapabilities(page, entries, evidence);
    await crossSourceUI(page, evidence);
    await capabilityAndStatusUI(page, entries, evidence);
    await page.goto("/packages?tab=catalog");
    await appearance(page, "zh-CN", "dark");
    await page.getByRole("combobox", { name: "验证级别", exact: true }).selectOption("octobus-impl");
    await expectCatalogPages(page, sourceCatalog.filter(entry => entry.verification === "octobus-impl"), "zh");
    await page.getByRole("combobox", { name: "厂商", exact: true }).selectOption("sangfor");
    await page.getByRole("combobox", { name: "产品版本", exact: true }).selectOption("8.0.85");
    await expect(page.getByRole("heading", { name: "下一代防火墙 AF v8.0.85", exact: true })).toBeVisible();
    await capture(page, evidence, "10-catalog-zh-dark");
    await page.setViewportSize({ width: 390, height: 844 });
    await page.getByRole("combobox", { name: "厂商", exact: true }).selectOption("sangfor");
    await page.getByRole("combobox", { name: "产品版本", exact: true }).selectOption("8.0.85");
    await expect(page.locator(".catalog-card")).toHaveCount(1);
    await page.locator(".catalog-card").getByRole("button").first().click();
    await expect(page.getByRole("dialog")).toBeVisible();
    await capture(page, evidence, "11-af-detail-mobile-zh-dark");
    await page.keyboard.press("Escape");
    await page.goto(`/devices/${entries[0].device.id}`);
    await page.getByRole("tab", { name: "运行状态", exact: true }).click();
    await expect(page.locator(".device-status-grid")).toHaveCount(0);
    await capture(page, evidence, "12-vendor-unsupported-mobile-zh-dark");
    await page.setViewportSize({ width: 1440, height: 1000 });
    await page.goto("/packages?tab=catalog");
    await appearance(page, "en", "light");
    await page.getByRole("combobox", { name: "Verification", exact: true }).selectOption("octobus-parity");
    await expectCatalogPages(page, sourceCatalog.filter(entry => entry.verification === "octobus-parity"));
    await page.getByLabel("Search catalog", { exact: true }).fill("OneSIG");
    await expectCatalogPages(page, sourceCatalog.filter(entry => entry.verification === "octobus-parity" && entry.product.id === "onesig"));
    await capture(page, evidence, "13-onesig-parity-en-light");
    expect(evidence.errors).toEqual([]);
  } finally {
    await Promise.all(live.map(stopMock));
    await writeFile(resolve(screenshots, "manifest.json"), JSON.stringify({ ...evidence, mocks: live.map((mock) => ({ id: mock.id, url: mock.url, pid: mock.process.pid, diagnostics: mock.diagnostics, stopped: mock.process.exitCode !== null || mock.process.signalCode !== null })) }, null, 2) + "\n");
    await writeFile(resolve(screenshots, "page-errors.json"), JSON.stringify(evidence.errors, null, 2) + "\n");
  }
});
