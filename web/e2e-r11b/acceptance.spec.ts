import { expectCatalogPages, sourceCatalog } from "../e2e-support/catalog-fleet";
import { test, expect, type Page } from "@playwright/test";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import { tmpdir } from "node:os";
import { archive } from "../e2e-r4/fixture";
const directory = resolve("../.cache/r11b-review/screenshots");
const shots: string[] = [];
const errors: string[] = [];
async function post(page: Page, path: string, data: unknown) {
  const response = await page.request.post("/api/v1" + path, { data });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json();
}
async function capture(page: Page, name: string, selector?: string) {
  await expect(page.locator(".loading")).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), name + " overflow").toBe(false);
  expect(errors).toEqual([]);
  await page.evaluate(() => scrollTo({top:0,behavior:"instant"}));
  await expect.poll(() => page.evaluate(() => scrollY)).toBe(0);
  await page.evaluate(() => new Promise<void>((resolveFrame) => requestAnimationFrame(() => requestAnimationFrame(() => resolveFrame()))));
  const dialogOpen = await page.getByRole("dialog").count() > 0;
  const options = { path: resolve(directory,name+".png"), animations: "disabled" as const };
  if (selector) await page.locator(selector).screenshot(options);
  else await page.screenshot({ ...options, fullPage: !dialogOpen });
  shots.push(name+".png");
}
async function appearance(page: Page, language: string, theme: string) {
  await page.evaluate(({language,theme}) => { localStorage.setItem("secfabric-language",language); localStorage.setItem("secfabric-theme",theme); }, {language,theme});
  await page.reload();
}

test.afterEach(async () => { await writeFile(resolve(directory,"page-errors.json"),JSON.stringify(errors,null,2)+"\n"); });

test("R11b directory, operational status and new data kinds", async ({page}) => {
  await mkdir(directory,{recursive:true});
  page.on("pageerror",error => errors.push(error.message));
  await post(page,"/auth/login",{username:"admin",password:"fake-e2e-bootstrap-password"});
  await post(page,"/auth/change-password",{currentPassword:"fake-e2e-bootstrap-password",newPassword:"fake-r11b-changed-password"});
  await page.addInitScript(() => { if (!localStorage.getItem("secfabric-language")) localStorage.setItem("secfabric-language","en"); });
  await legacyImport(page);
  // The first catalog request validates the entire bundled inventory.
  const catalogLoaded = page.waitForResponse(response => {
    const address = new URL(response.url());
    return address.pathname === "/api/v1/catalog" && address.searchParams.get("pageSize") === "20";
  }, { timeout: 60_000 });
  await page.goto("/packages?tab=catalog");
  const catalogResponse = await catalogLoaded;
  expect(catalogResponse.ok(), await catalogResponse.text()).toBe(true);
  await expectCatalogPages(page);
  await page.getByRole("combobox", { name: "Vendor", exact: true }).selectOption("sangfor");
  for (const version of ["8.0.85", "8.0.48"]) {
    await page.getByRole("combobox", { name: "Product version", exact: true }).selectOption(version);
    await expect(page.getByRole("heading", { name: "AF v" + version, exact: true })).toBeVisible();
  }
  await page.getByRole("combobox", { name: "Vendor", exact: true }).selectOption("");
  await page.getByRole("combobox", { name: "Product version", exact: true }).selectOption("");
  await page.getByRole("combobox", { name: "Tier", exact: true }).selectOption("builtin");
  const builtin = sourceCatalog.filter(entry => entry.tier === "builtin");
  await expectCatalogPages(page, builtin);
  await capture(page,"catalog-en-light");
  await expect(page.getByText("Verification: First-party contract", {exact:true})).toHaveCount(builtin.slice(0, 20).filter(entry => entry.verification === "first-party").length);
  await page.locator(".catalog-card").filter({has: page.getByRole("heading", {name: /Demo FIREWALL/})}).getByRole("button").first().click();
  await expect(page.getByRole("dialog").getByRole("heading", {name:"Datasets", exact:true})).toBeVisible();
  await expect(page.getByRole("dialog").getByText(/^(config|metric|event)-[^:]+: First-party contract$/)).toHaveCount(6);
  await capture(page,"catalog-first-party-detail-en-light");
  await page.keyboard.press("Escape");
  await page.getByRole("combobox", { name: "Tier", exact: true }).selectOption("");
  await page.getByRole("combobox",{name:"Vendor",exact:true}).selectOption("sangfor");
  await page.getByRole("combobox",{name:"Product version",exact:true}).selectOption("8.0.48");
  await expect(page.locator(".catalog-card")).toHaveCount(1);
  await capture(page,"catalog-product-version-en-light");
  await page.getByRole("button",{name:"View AF v8.0.48",exact:true}).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await capture(page,"catalog-detail-en-light");
  await page.getByRole("dialog").getByRole("button",{name:"Install",exact:true}).click();
  await expect(page.getByRole("dialog").getByText("Installed",{exact:true})).toBeVisible();
  await capture(page,"catalog-installed-en-light");
  await page.keyboard.press("Escape");
  const devices = await (await page.request.get("/api/v1/devices?pageSize=200")).json();
  const firewall = devices.items.find((device:{packageName:string}) => device.packageName === "demo-firewall");
  expect(firewall).toBeTruthy();
  await page.goto("/devices/" + firewall.id);
  await page.getByRole("tab",{name:"Operational status",exact:true}).click();
  await expect(page.locator(".device-status-grid")).toBeVisible();
  await expect(page.locator(".device-status-grid dd")).toHaveCount(4);
  await capture(page,"device-status-en-light");
  await page.getByRole("button",{name:"Refresh status"}).click();
  await expect(page.getByRole("button",{name:"Refresh status"})).toBeEnabled();
  const hids = devices.items.find((device:{packageName:string}) => device.packageName === "demo-hids");
  await page.goto("/devices/" + hids.id);
  await page.getByRole("tab",{name:"Operational status",exact:true}).click();
  await expect(page.getByText("This package does not provide device.status.read.")).toBeVisible();
  await capture(page,"device-status-unsupported-en-light");
  await page.goto("/data-search");
  for (const [kind, subtype, column] of [["config","","Configuration type"],["metric","","Metric name"],["event","audit","Time"]]) {
    await page.getByRole("combobox",{name:"Kind",exact:true}).selectOption(kind);
    await page.getByRole("combobox",{name:"Subtype",exact:true}).selectOption(subtype);
    if (["alert", "event", "metric"].includes(kind)) await page.getByRole("combobox",{name:"Time range",exact:true}).selectOption("-24h");
    else await expect(page.getByText("Current state (collection time)", {exact:true})).toBeVisible();
    const done = page.waitForResponse(response => response.url().endsWith("/data/searches") && response.request().method() === "POST");
    await page.getByRole("button",{name:"Search",exact:true}).click();
    const response = await done;
    expect(response.ok(),await response.text()).toBeTruthy();
    const result = await response.json();
    expect(result.basis.matched).toBeGreaterThan(0);
    await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
    await expect(page.getByRole("columnheader",{name:column,exact:false}).first()).toBeVisible();
    if (kind === "event" && subtype === "audit") {
      await expect(page.locator(".ds-table thead .ds-sort")).toHaveText(["Event time", "Operator", "Operator IP", "Action", "Object", "Result", "Source device"]);
    }
    await capture(page,"search-"+kind+(subtype?"-"+subtype:"")+"-en-light");
    if (kind === "event" && subtype === "audit") {
      await page.getByRole("button", {name:"Hide fields", exact:true}).click();
      await expect(page.getByRole("columnheader", {name:"Source device", exact:false})).toBeInViewport();
      await capture(page,"search-event-audit-columns-en-light", ".ds-result-card");
    }
    const exported = await page.request.get(`/api/v1/data/searches/${result.id}/export?format=json`);
    expect(exported.ok(),await exported.text()).toBeTruthy();
    if (kind === "event" && subtype === "audit") {
      const rows = (await exported.json()).rows as Record<string, unknown>[];
      expect(rows.length).toBeGreaterThan(0);
      expect(Object.keys(rows[0]).sort()).toEqual(["action", "event_time", "object", "operator", "operator_ip", "result", "source_device"]);
    }
  }
  await page.goto("/packages?tab=catalog");
  await appearance(page,"zh-CN","dark");
  await page.getByRole("combobox",{name:"厂商",exact:true}).selectOption("sangfor");
  await page.getByRole("combobox",{name:"产品版本",exact:true}).selectOption("8.0.48");
  await expect(page.getByRole("heading",{name:"下一代防火墙 AF v8.0.48"})).toBeVisible();
  await capture(page,"catalog-zh-dark");
  await page.goto("/devices/"+firewall.id);
  await page.getByRole("tab",{name:"运行状态",exact:true}).click();
  await expect(page.locator(".device-status-grid")).toBeVisible();
  await capture(page,"device-status-zh-dark");
  await page.setViewportSize({width:390,height:844});
  const captionFits = await page.locator(".table-scroll caption").evaluate((caption) => {
    const text = document.createRange();
    text.selectNodeContents(caption);
    return text.getBoundingClientRect().right <= caption.closest(".table-scroll")!.getBoundingClientRect().right;
  });
  expect(captionFits, "network interface caption must remain readable on mobile").toBe(true);
  await capture(page,"device-status-mobile-zh-dark");
  await page.goto("/packages?tab=catalog");
  await page.getByRole("combobox",{name:"厂商",exact:true}).selectOption("sangfor");
  await page.getByRole("combobox",{name:"产品版本",exact:true}).selectOption("8.0.85");
  await expect(page.locator(".catalog-card")).toHaveCount(1);
  await capture(page,"catalog-mobile-zh-dark");
  await page.locator(".catalog-card button").first().click();
  await capture(page,"catalog-detail-mobile-zh-dark");
  await writeFile(resolve(directory,"manifest.json"),JSON.stringify({shots,errors},null,2)+"\n");
});

async function legacyImport(page: Page) {
  const temporary = await mkdtemp(join(tmpdir(), "secfabric-r11b-review-import-"));
  try {
    const buffer = await archive(temporary, false);
    await page.goto("/packages");
    await page.getByRole("button", {name:"Import package", exact:true}).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Select package file").setInputFiles({name:"legacy-v1.sfpkg", mimeType:"application/gzip", buffer});
    const imported = page.waitForResponse(response => response.url().endsWith("/packages/import") && response.request().method() === "POST");
    await dialog.getByRole("button", {name:"Import package", exact:true}).click();
    const response = await imported;
    expect(response.ok(), await response.text()).toBeTruthy();
    const result = await response.json();
    expect(result.unclassifiedCount).toBe(1);
    const warning = "1 readonly operation is unclassified and remains available as a raw operation.";
    await expect(dialog.getByText(warning, {exact:true})).toBeVisible();
    await capture(page,"legacy-import-en-light");
    await page.keyboard.press("Escape");
    await page.goto("/packages/" + result.package.id);
    await expect(page.getByText(warning, {exact:true})).toBeVisible();
    await capture(page,"legacy-package-en-light");
    await appearance(page,"zh-CN","dark");
    await expect(page.getByText("1 个只读操作尚未归类，仍可作为原始操作使用。", {exact:true})).toBeVisible();
    await capture(page,"legacy-package-zh-dark");
    await appearance(page,"en","light");
  } finally {
    await rm(temporary, {recursive:true, force:true});
  }
}
