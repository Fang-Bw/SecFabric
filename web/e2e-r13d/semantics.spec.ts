import { test, expect } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import { resolve } from "node:path";

test("R13d current state, discovery filtering, device conditions and request evidence", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", e => errors.push(e.message));
  await page.addInitScript(() => {
    if (!localStorage.getItem("secfabric-language")) localStorage.setItem("secfabric-language", "en");
    if (!localStorage.getItem("secfabric-theme")) localStorage.setItem("secfabric-theme", "light");
  });
  for (const [route, body] of [
    ["login", { username: "admin", password: "fake-e2e-bootstrap-password" }],
    ["change-password", { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-r13d-changed-password" }],
  ] as const) expect((await page.request.post("/api/v1/auth/" + route, { data: body })).ok()).toBeTruthy();
  const devices = await (await page.request.get("/api/v1/devices?pageSize=100")).json();
  const device = devices.items.find((d: {packageName:string})=>d.packageName==="qingteng-hids-v5");
  expect(device).toBeTruthy();
  expect((await page.request.patch("/api/v1/devices/"+device.id,{data:{config:{...device.config,baseline_task_id:"",baseline_id:""}}})).ok()).toBeTruthy();
  await mkdir(resolve("../.cache/r13d/screenshots"), { recursive: true });
  async function capture(name: string) {
    expect(errors).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    await page.screenshot({path:resolve("../.cache/r13d/screenshots/"+name+".png"),fullPage:true,animations:"disabled"});
  }
  await page.goto("/data-search");
  await page.getByRole("button", { name: "New query", exact:true }).click();
  await page.getByRole("combobox", {name:"Kind",exact:true}).selectOption("risk");
  await expect(page.getByText("Current state (collection time)", {exact:true})).toBeVisible();
  await expect(page.getByRole("option", {name:"Last 1 hour"})).toHaveCount(0);
  const pending = page.waitForResponse(r=>r.url().endsWith("/data/searches") && r.request().method()==="POST");
  await page.getByRole("button",{name:"Search",exact:true}).click();
  const result = await (await pending).json();
  expect(result.rows.length).toBeGreaterThan(0);
  expect(result.sources.every((s: {mappingErrors:number})=>s.mappingErrors===0)).toBeTruthy();
  await expect(page.locator(".ds-table tbody tr").first()).toBeVisible();
  await capture("01-current-state-en");
  await page.getByRole("button", {name:"Filter discovery time"}).click();
  await page.getByRole("dialog").getByRole("combobox", {name:"Field",exact:true}).selectOption("last_seen");
  await page.getByRole("dialog").getByLabel("From", {exact:true}).fill("2020-01-01T00:00");
  await page.getByRole("dialog").getByLabel("To", {exact:true}).fill("2030-01-01T00:00");
  expect(await page.getByRole("dialog").evaluate(dialog => [...dialog.querySelectorAll("input")].every(input => input.getBoundingClientRect().right <= dialog.getBoundingClientRect().right - 16))).toBe(true);
  await capture("02-discovery-range-en");
  await page.getByRole("dialog").getByRole("button",{name:"Confirm",exact:true}).click();
  await expect(page.locator(".ds-chips")).toContainText("Last seen");
  await page.getByRole("combobox",{name:"Kind",exact:true}).selectOption("event");
  await expect(page.getByRole("option",{name:"Last 1 hour"})).toHaveCount(1);
  await page.getByRole("combobox",{name:"Kind",exact:true}).selectOption("baseline");
  const baseline = page.waitForResponse(r=>r.url().endsWith("/data/searches") && r.request().method()==="POST");
  await page.getByRole("button",{name:"Search",exact:true}).click();
  const data = await (await baseline).json();
  expect(data.sources.some((s:{status:string})=>s.status==="unconfigured")).toBeTruthy();
  const unconfigured = page.locator(".ds-source").filter({hasText:"baseline_task_id"}).first();
  await expect(unconfigured).toBeVisible();
  await unconfigured.click();
  await expect(page.getByRole("dialog")).toContainText("Not configured");
  await expect(page.getByRole("dialog")).toContainText("baseline_task_id");
  await capture("03-unconfigured-detail-en");
  await page.keyboard.press("Escape");
  await page.evaluate(()=>{localStorage.setItem("secfabric-language","zh-CN");localStorage.setItem("secfabric-theme","dark");});
  await page.reload();
  await expect(page.getByText("当前状态（采集时刻）",{exact:true})).toBeVisible();
  await capture("04-current-state-zh-dark");
  await page.evaluate(()=>localStorage.setItem("secfabric-language","en"));
  await page.goto("/packages?tab=catalog");
  await page.getByLabel("Search catalog",{exact:true}).fill("dptech-fw-v4-6-10");
  await expect(page.locator(".catalog-card")).toHaveCount(1);
  await expect(page.locator(".catalog-card")).toContainText("OctoBus requests verified");
  await capture("05-request-verification");
});
