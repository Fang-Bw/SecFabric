import { test, expect } from "@playwright/test";
import { readFile, mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { allItems } from "../e2e-support/catalog-fleet";
import { startMock, stopMock, type MockProcess } from "../e2e-support/vendor-mock";

const packages = [
  "wazuh-siem", "elastic-elasticsearch-v7-10-0", "elastic-kibana-v7-10-0", "elastic-kibana-v7-17-26",
  "prometheus-alertmanager-v0-27-0", "prometheus-prometheus-v3-0-1", "ailpha-platform", "chaitin-cosmos",
  "openobserve-openobserve-v0-15-1", "apache-apisix-v3-17", "api7-enterprise-v3-10-2", "kubernetes-kubernetes-api-v1",
  "openinfra-openstack-yoga-v2022-1", "huawei-ccm-v3", "huawei-dns-v2", "tencent-ssl-v2019-12-05", "ctyun-accessone-v2", "hermes-gateway-v1",
];
type Entry = { id: string; name: string; version: string; path: string; mock: string };
type Profile = { config: Record<string, unknown>; secret: Record<string, unknown>; operation: string; input: Record<string, unknown>; dataset?: string; kind?: string; time?: { earliest: string; latest: string } };

function substitute<T>(value: T, credential: string, url: string): T {
  return JSON.parse(JSON.stringify(value).replaceAll("$credential", credential).replaceAll("$upstream", url)) as T;
}

test("B5 catalog install, device creation and readonly query against isolated vendor mocks", async ({ page }) => {
  const errors: string[] = [];
  const evidence: unknown[] = [];
  page.on("pageerror", error => errors.push(error.message));
  await page.addInitScript(() => {
    localStorage.setItem("secfabric-language", "en");
    localStorage.setItem("secfabric-theme", "light");
  });
  for (const [route, body] of [
    ["login", { username: "admin", password: "fake-e2e-bootstrap-password" }],
    ["change-password", { currentPassword: "fake-e2e-bootstrap-password", newPassword: "fake-b5-observe-changed-password" }],
  ] as const) expect((await page.request.post("/api/v1/auth/" + route, { data: body })).ok()).toBeTruthy();
  const entries = await allItems<Entry>(page.request, "/api/v1/catalog");
  for (const name of packages) expect(entries.some(entry => entry.name === name), name + " is in catalog").toBe(true);
  const directory = resolve("../.cache/b5-observe/screenshots");
  await mkdir(directory, { recursive: true });
  for (const name of packages) {
    await test.step(name, async () => {
      const entry = entries.find(item => item.name === name)!;
      const profile = JSON.parse(await readFile(resolve("../packages", entry.path, "tests/smoke.json"), "utf8")) as Profile;
      await page.goto("/packages?tab=catalog");
      await page.getByLabel("Search catalog", { exact: true }).fill(name);
      const card = page.locator(".catalog-card");
      await expect(card).toHaveCount(1);
      const installed = page.waitForResponse(r => r.url().includes("/catalog/") && r.url().endsWith("/install") && r.request().method() === "POST");
      await card.getByRole("button", { name: "Install", exact: true }).click();
      expect((await installed).ok(), name + " catalog install").toBe(true);
      const live: MockProcess[] = [];
      try {
        const mock = await startMock(entry.mock, live);
        const config = substitute(profile.config, mock.credential, mock.url);
        for (const key of ["base_url", "manager_url", "indexer_url"]) if (key in config) config[key] = mock.url;
        const created = await page.request.post("/api/v1/devices", { data: {
          name: "B5 " + name, packageName: name, packageVersion: entry.version,
          config, secrets: substitute(profile.secret, mock.credential, mock.url), labels: { batch: "b5-observe" },
        } });
        expect(created.ok(), name + " device creation: " + (created.ok() ? "ok" : await created.text())).toBe(true);
        const device = await created.json();
        const queried = await page.request.post(`/api/v1/devices/${device.id}/operations/${profile.operation}/invoke`, { data: { input: profile.input ?? {} } });
        expect(queried.ok(), name + " query: " + (queried.ok() ? "ok" : await queried.text())).toBe(true);
        const result = await queried.json();
        expect(result.status).toBeGreaterThanOrEqual(200);
        expect(result.status).toBeLessThan(300);
        if (profile.dataset && profile.kind) {
          const response = await page.request.post("/api/v1/data/searches", { data: { kind: profile.kind, selector: { deviceIds: [device.id] }, time: profile.time ?? { earliest: "-1d", latest: "now" } } });
          expect(response.ok()).toBe(true);
          const data = await response.json();
          const source = data.sources.find((s: { dataset: string }) => s.dataset === profile.dataset);
          expect(source, name + " dataset source").toBeTruthy();
          expect(source.status).toBe("ok");
          expect(source.mappingErrors).toBe(0);
          expect(source.matched).toBeGreaterThan(0);
        }
        await page.goto("/devices/" + device.id);
        await expect(page.locator(".page-header")).toContainText("B5 " + name);
        expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
        await page.screenshot({ path: resolve(directory, name + ".png"), fullPage: true, animations: "disabled" });
        evidence.push({ package: name, installed: true, deviceCreated: true, operation: profile.operation, status: result.status, dataset: profile.dataset });
      } finally { await Promise.all(live.map(stopMock)); }
    });
  }
  expect(errors).toEqual([]);
  await writeFile(resolve(directory, "evidence.json"), JSON.stringify({ evidence, errors }, null, 2) + "\n");
});
