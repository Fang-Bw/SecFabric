import { test, expect, type Page } from "@playwright/test";
import { mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { faultDevice } from "./fault-device";
async function login(
  page: Page,
  username = "admin",
  password = "fake-e2e-bootstrap-password",
) {
  await page.addInitScript(() => {
    if (!localStorage.getItem("secfabric-language"))
      localStorage.setItem("secfabric-language", "en");
  });
  await page.goto("/login");
  await page.getByLabel("Username", { exact: true }).fill(username);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/change-password$/);
  await page.getByLabel("Current password", { exact: true }).fill(password);
  await page
    .getByLabel("New password", { exact: true })
    .fill("fake-r5-changed-password");
  await page
    .getByLabel("Confirm password", { exact: true })
    .fill("fake-r5-changed-password");
  await page
    .getByRole("button", { name: "Change password", exact: true })
    .click();
  await expect(page).toHaveURL(/\/$/);
}
async function selectDevice(page: Page, id: string) {
  const result = await page.request.get("/api/v1/devices/" + id);
  const device = await result.json();
  await page.getByRole("checkbox", { name: "Select " + device.name, exact: true }).check();
}
async function response(page: Page, ids: string[], ip: string) {
  await page.goto("/response");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  for (const id of ids) await selectDevice(page, id);
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByLabel("IP address or CIDR", { exact: true }).fill(ip);
  await page
    .getByLabel("Reason", { exact: true })
    .fill("Investigate test incident");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(
    page.getByText("Guardrails passed", { exact: true }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: /^(Execute now|Submit for approval)$/ })
    .click();
  await expect(page).toHaveURL(/\/changes\/\d+$/);
  return page.url().split("/").at(-1)!;
}
async function query(page: Page, id: string, ip: string, present: boolean) {
  await page.goto("/query");
  await selectDevice(page, id);
  await page.getByRole("button", { name: "Run query", exact: true }).click();
  await expect(page.locator(".summary-ok strong")).toHaveText("1");
  if (present) await expect(page.getByRole("table")).toContainText(ip);
  else await expect(page.getByRole("table")).not.toContainText(ip);
}
async function post(page: Page, path: string, data: unknown) {
  const r = await page.request.post("/api/v1" + path, { data });
  expect(r.ok(), await r.text()).toBeTruthy();
  return r.json();
}

test("governed demo response, independent approval, rollback and visual review", async ({
  page,
  browser,
}) => {
  const errors: string[] = [];
  const observe = (target: Page) => {
    target.on("pageerror", (e) => errors.push(e.message));
    target.on("console", (message) => {
      if (message.type() === "error") errors.push(message.text());
    });
    target.on("response", (response) => {
      if (response.status() >= 400)
        errors.push(`${response.status()} ${response.url()}`);
    });
  };
  observe(page);
  await login(page);
  const devices = (await (await page.request.get("/api/v1/devices")).json())
    .items;
  const ids = devices
    .filter((d: { name: string }) =>
      ["secfabric 防火墙 1（模拟）", "secfabric 防火墙 2（模拟）"].includes(d.name),
    )
    .map((d: { id: number }) => String(d.id));
  expect(ids).toHaveLength(2);
  const first = await response(page, [ids[0]], "192.0.2.150");
  await expect(page.locator(".page-header")).toContainText("Succeeded");
  await query(page, ids[0], "192.0.2.150", true);
  await page.goto("/changes/" + first);
  await page.getByRole("button", { name: "Roll back", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByLabel("Rollback reason", { exact: true })
    .fill("Restore previous configuration");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Confirm", exact: true })
    .click();
  await expect(page.locator(".page-header")).toContainText("Rolled back");
  await query(page, ids[0], "192.0.2.150", false);
  const settings = await (
    await page.request.get("/api/v1/settings/guardrails")
  ).json();
  const updated = await page.request.put("/api/v1/settings/guardrails", {
    data: { ...settings, batchThreshold: 1 },
  });
  expect(updated.ok()).toBeTruthy();
  const created = await post(page, "/users", {
    username: "r5.requester",
    displayName: "Incident operator",
    password: "fake-r5-operator-password",
  });
  const roles = (await (await page.request.get("/api/v1/roles")).json()).items;
  const role = roles.find((r: { name: string }) => r.name === "operator");
  await post(page, "/users/" + created.user.id + "/bindings", {
    roleId: role.id,
  });
  const actor = await browser.newContext({ baseURL: `http://127.0.0.1:${process.env.SF_E2E_PORT ?? 18765}` });
  const requester = await actor.newPage();
  observe(requester);
  try {
    await login(requester, "r5.requester", "fake-r5-operator-password");
    const second = await response(requester, ids, "192.0.2.151");
    await expect(requester.locator(".page-header")).toContainText(
      "Awaiting approval",
    );
    await expect(
      requester.getByRole("button", { name: "Approve", exact: true }),
    ).toHaveCount(0);
    await page.goto("/approvals");
    await page.getByRole("link", { name: "#" + second, exact: true }).click();
    await expect(page.locator("main")).toContainText("192.0.2.151");
    await page.getByRole("button", { name: "Approve", exact: true }).click();
    await page
      .getByLabel("Review comment", { exact: true })
      .fill("Independent review completed");
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Confirm", exact: true })
      .click();
    await expect(page.locator(".page-header")).toContainText("Succeeded");
    // L2 rollback requires an exact change ID before confirmation is available.
    await page.getByRole("button", { name: "Roll back", exact: true }).click();
    await page
      .getByRole("dialog")
      .getByLabel("Rollback reason", { exact: true })
      .fill("Restore approved test");
    await expect(
      page
        .getByRole("dialog")
        .getByRole("button", { name: "Confirm", exact: true }),
    ).toBeDisabled();
    await page
      .getByLabel("Enter change ID " + second + " to confirm")
      .fill(second);
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Confirm", exact: true })
      .click();
    await expect(page.locator(".page-header")).toContainText("Rolled back");
    const pending = await post(requester, "/changes", {
      capability: "network.block_ip",
      selector: { deviceIds: ids.map(Number) },
      input: { ip: "192.0.2.152" },
      reason: "Review demonstration",
      ttl: "24h",
    });
    await post(page, "/protected-targets", {
      kind: "cidr",
      value: "203.0.113.0/24",
      reason: "Critical service subnet",
    });
    const hook = await post(page, "/webhooks", {
      name: "Local incident receiver",
      url: "http://127.0.0.1:1/events",
      events: ["change.succeeded", "change.rollback_failed"],
      secret: "fake-r5-hook-secret",
      enabled: true,
    });
    await post(page, "/webhooks/" + hook.id + "/test", {});
    const installedPackages = await (await page.request.get("/api/v1/packages")).json();
    const firewallPackage = installedPackages.items.find((item: { name: string }) => item.name === "demo-firewall");
    expect(firewallPackage).toBeDefined();
    const failing = await faultDevice(false);
    const drifting = await faultDevice(true);
    try {
      const faultIDs = [];
      for (const [name, fixture] of [
        ["review-failed", failing],
        ["review-drift", drifting],
      ] as const) {
        const device = await post(page, "/devices", {
          name,
          packageName: "demo-firewall",
          packageVersion: firewallPackage.version,
          config: { base_url: fixture.url, username: "demo" },
          secrets: { password: "fake-review-device-password" },
        });
        faultIDs.push(device.id);
      }
      const mixed = await post(requester, "/changes", {
        capability: "network.block_ip",
        selector: { deviceIds: [...ids.map(Number), ...faultIDs] },
        input: { ip: "192.0.2.171" },
        reason: "Mixed recovery review",
        ttl: "24h",
      });
      const applied = await post(page, "/changes/" + mixed.id + "/approve", {
        comment: "Review two healthy and two fault devices",
      });
      expect(applied.status).toBe("rollback_failed");
      expect(
        applied.targets.map((target: { status: string }) => target.status),
      ).toEqual(["succeeded", "succeeded", "failed", "rollback_failed"]);
      await page.goto("/changes/" + mixed.id);
      const summary = page.getByRole("table", { name: "Device summary" });
      await expect(summary.locator("tbody tr").first()).toContainText(
        "review-drift",
      );
      await expect(page.locator(".device-detail[open]")).toHaveCount(2);
      await expect(page.locator(".step-raw[open]")).toHaveCount(0);
      await capture(page, ids[0], String(mixed.id), String(pending.id));
    } finally {
      await failing.close();
      await drifting.close();
    }
  } finally {
    await actor.close();
  }
  const audit = await (await page.request.get("/api/v1/audit/verify")).json();
  expect(audit.ok).toBe(true);
  expect(errors).toEqual([]);
});
async function capture(
  page: Page,
  deviceID: string,
  completed: string,
  pending: string,
) {
  const root = resolve("../.cache/r5/screenshots");
  await mkdir(root, { recursive: true });
  const manifest: {
    file: string;
    view: string;
    language: string;
    theme: string;
    width: number;
  }[] = [];
  for (const language of ["en", "zh-CN"])
    for (const theme of ["light", "dark"])
      for (const width of [1440, 1024]) {
        await page.setViewportSize({ width, height: 1000 });
        await page.evaluate(
          ({ language, theme }) => {
            localStorage.setItem("secfabric-language", language);
            localStorage.setItem("secfabric-theme", theme);
          },
          { language, theme },
        );
        const snap = async (view: string) => {
          await page.evaluate(() => window.scrollTo(0, 0));
          await expect
            .poll(() =>
              page.evaluate(
                () => document.documentElement.scrollWidth <= innerWidth,
              ),
            )
            .toBe(true);
          await page.screenshot({
            path: resolve(root, `${view}-${language}-${theme}-${width}.png`),
            fullPage: true,
          });
          manifest.push({
            file: `${view}-${language}-${theme}-${width}.png`,
            view,
            language,
            theme,
            width,
          });
        };
        for (const [view, path] of [
          ["overview", "/"],
          ["changes", "/changes?tab=all"],
          ["change-detail", "/changes/" + completed],
          ["approvals", "/approvals"],
          ["approval-detail", "/changes/" + pending],
          ["protected", "/protected"],
          ["guardrails", "/guardrails"],
          ["webhooks", "/webhooks"],
        ]) {
          await page.goto(path);
          await expect(page.locator("main h1")).toBeVisible();
          await expect(page.locator("main .loading")).toHaveCount(0);
          await snap(view);
        }
        await page.goto("/response");
        await expect(page.locator("main h1")).toBeVisible();
        await snap("response-capability");
        await page
          .getByRole("button", {
            name: language === "en" ? "Next" : "下一步",
            exact: true,
          })
          .click();
        const selectedDevice = await (await page.request.get("/api/v1/devices/" + deviceID)).json();
        await page.getByRole("checkbox", { name: (language === "en" ? "Select " : "选择 ") + selectedDevice.name, exact: true }).check();
        await snap("response-targets");
        await page
          .getByRole("button", {
            name: language === "en" ? "Next" : "下一步",
            exact: true,
          })
          .click();
        await page
          .getByLabel(
            language === "en" ? "IP address or CIDR" : "IP 地址或网段",
            { exact: true },
          )
          .fill("192.0.2.170");
        await page
          .getByLabel(language === "en" ? "Reason" : "变更原因", {
            exact: true,
          })
          .fill(
            language === "en"
              ? "Investigate suspicious traffic"
              : "调查可疑访问行为",
          );
        await snap("response-parameters");
        await page
          .getByRole("button", {
            name: language === "en" ? "Next" : "下一步",
            exact: true,
          })
          .click();
        await expect(
          page.getByText(
            language === "en" ? "Guardrails passed" : "护栏检查通过",
            { exact: true },
          ),
        ).toBeVisible();
        await snap("response-plan");
      }
  await writeFile(
    resolve(root, "manifest.json"),
    JSON.stringify(manifest, null, 2) + "\n",
  );
}
