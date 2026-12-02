import { test, expect } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import { resolve } from "node:path";

test("metadata-only deferred services are excluded from the public catalog", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", error => errors.push(error.message));
  const login = await page.request.post("/api/v1/auth/login", { data: { username: "admin", password: "fake-e2e-bootstrap-password" } });
  expect(login.ok()).toBe(true);
  const password = await page.request.post("/api/v1/auth/change-password", { data: { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-r13g-catalog-password" } });
  expect(password.ok()).toBe(true);
  await mkdir(resolve("../.cache/r13g/catalog-screenshots"), { recursive: true });
  const install = await page.request.post("/api/v1/catalog/geyecloud__atd_v2-3-6/install", { data: {} });
  expect(install.status()).toBe(404);
  expect((await install.json()).code).toBe("SF_NOT_FOUND");
  for (const [language, theme, search] of [
    ["en", "light", "Search catalog"],
    ["zh-CN", "dark", "搜索包目录"],
  ]) {
    await page.goto("/packages?tab=catalog");
    await page.evaluate(({ language, theme }) => { localStorage.setItem("secfabric-language", language); localStorage.setItem("secfabric-theme", theme); }, { language, theme });
    await page.reload();
    await page.getByLabel(search, { exact: true }).fill("geyecloud__atd_v2-3-6");
    const card = page.locator(".catalog-card");
    await expect(card).toHaveCount(0);
    const response = await page.request.get('/api/v1/catalog?keyword=geyecloud__atd_v2-3-6');
    expect((await response.json()).total).toBe(0);
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    await page.screenshot({ path: resolve(`../.cache/r13g/catalog-screenshots/${language}-${theme}.png`), animations: "disabled" });
    await page.keyboard.press("Escape");
  }
  expect(errors).toEqual([]);
});
