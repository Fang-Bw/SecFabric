import { test, expect } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { cp, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

test("catalog conflict preserves installed content and explains the next step in both languages", async ({ page }) => {
  for (const [route, data] of [
    ["login", { username: "admin", password: "fake-e2e-bootstrap-password" }],
    ["change-password", { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-r13e-changed-password" }],
  ] as const) expect((await page.request.post("/api/v1/auth/" + route, { data })).ok()).toBeTruthy();
  await page.goto("/packages?tab=catalog");
  const work = await mkdtemp(join(tmpdir(), "secfabric-r13e-conflict-"));
  try {
    for (const [language, name, search, install, message] of [
      ["en", "demo-firewall", "Search catalog", "Install", "Package content has changed for this version. Ask the package author to publish a new version, then install it."],
      ["zh-CN", "demo-hids", "搜索包目录", "安装", "此版本的包内容已变化。请联系包作者发布新版本后再安装。"],
    ]) {
      await page.evaluate(lang => localStorage.setItem("secfabric-language", lang), language);
      await page.reload();
      await page.getByLabel(search, { exact: true }).fill(name);
      const action = page.getByRole("button", { name: install, exact: true });
      await expect(page.locator(".catalog-card")).toHaveCount(1);
      await expect(action).toBeEnabled();
      const source = join(work, name), archive = join(work, name + ".sfpkg");
      await cp(resolve("../packages/demo", name), source, { recursive: true });
      await writeFile(join(source, "README.md"), "Previously installed content for the same package version.");
      execFileSync(resolve(process.env.SF_E2E_BINARY || "../bin/secfabric"), ["pkg", "pack", source, "-o", archive]);
      // A concurrent import makes the already-rendered catalog card stale.
      const imported = await page.request.post("/api/v1/packages/import", {
        headers: { "X-SF-CSRF": "1" },
        multipart: { file: { name: name + ".sfpkg", mimeType: "application/gzip", buffer: await readFile(archive) } },
      });
      expect(imported.ok(), await imported.text()).toBeTruthy();
      const previous = (await imported.json()).package;
      const response = page.waitForResponse(r => r.url().endsWith(`/catalog/${name}/install`) && r.request().method() === "POST");
      await action.click();
      const failed = await response;
      expect(failed.status()).toBe(409);
      expect((await failed.json()).code).toBe("SF_PACKAGE_CONFLICT");
      await expect(page.getByRole("alert")).toContainText(message);
      const retained = await (await page.request.get(`/api/v1/packages/${previous.id}`)).json();
      expect(retained.digest).toBe(previous.digest);
      await mkdir(resolve("../.cache/r13e/screenshots"), { recursive: true });
      await page.screenshot({ path: resolve(`../.cache/r13e/screenshots/conflict-${language}.png`), fullPage: true });
    }
  } finally {
    await rm(work, { recursive: true, force: true });
  }
});
