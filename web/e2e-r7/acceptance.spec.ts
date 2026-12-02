import { tmpdir } from "node:os";
import { test, expect, type Page } from "@playwright/test";
import { cp, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import { execFile } from "node:child_process";
import { promisify } from "node:util";

const directory = resolve("../.cache/r7/screenshots");
async function importFixture() {
  const temporary = await mkdtemp(join(tmpdir(), "secfabric-r7-package-"));
  const output = resolve(temporary, "r7-demo.sfpkg");
  try {
    const source = resolve(temporary, "package");
    await cp(resolve("../packages/demo/demo-firewall"), source, {
      recursive: true,
    });
    const manifest = resolve(source, "package.yaml");
    const content = await readFile(manifest, "utf8");
    expect(content).toContain("name: demo-firewall");
    await writeFile(
      manifest,
      content.replace("name: demo-firewall", "name: r7-demo-firewall"),
    );
    await promisify(execFile)(resolve("../bin/secfabric"), [
      "pkg",
      "pack",
      source,
      "-o",
      output,
    ]);
    return await readFile(output);
  } finally {
    await rm(temporary, { recursive: true, force: true });
  }
}
async function post(page: Page, path: string, data: unknown) {
  const response = await page.request.post("/api/v1" + path, { data });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json();
}
async function authenticate(
  page: Page,
  username = "admin",
  password = "fake-e2e-bootstrap-password",
) {
  await post(page, "/auth/login", { username, password });
  await post(page, "/auth/change-password", {
    currentPassword: password,
    newPassword: "fake-r7-changed-password",
  });
}

test("R7 browser acceptance: explicit targets, approval context, rollback, errors, import and responsive UI", async ({
  page,
  browser,
}) => {
  await mkdir(directory, { recursive: true });
  const archive = await importFixture();
  const manifest: { file: string; route: string }[] = [];
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await authenticate(page);
  await page.addInitScript(() => {
    if (!localStorage.getItem("secfabric-language"))
      localStorage.setItem("secfabric-language", "en");
  });
  const shot = async (name: string, target = page) => {
    await expect(target.locator("main .loading")).toHaveCount(0);
    await target.evaluate(() => window.scrollTo(0, 0));
    expect(
      await target.evaluate(
        () => document.documentElement.scrollWidth > innerWidth,
      ),
      name + " overflow",
    ).toBe(false);
    const file = "r7-" + name + ".png";
    await target.screenshot({
      path: resolve(directory, file),
      fullPage: true,
      animations: "disabled",
    });
    manifest.push({ file, route: new URL(target.url()).pathname });
  };
  await page.goto("/");
  await expect(
    page.getByText("Unified queries and governed responses"),
  ).toBeVisible();
  await shot("overview-en");

  await page.goto("/query");
  await expect(
    page.getByRole("checkbox", { name: "Select secfabric 防火墙 1（模拟）", exact: true }),
  ).not.toBeChecked();
  await page.getByRole("button", { name: "Run query", exact: true }).click();
  await expect(page.locator(".summary-ok strong")).toHaveText("2");
  await expect(page.locator(".summary-failed strong")).toHaveText("1");
  await expect(page.locator(".device-failure")).toContainText(
    "SF_UPSTREAM_HTTP",
  );
  await shot("query-partial-en");
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: /CSV/ }).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/blocklist.read.*\.csv$/);
  const file = await download.path();
  const csv = await readFile(file!, "utf8");
  expect(csv.split("\n")[0]).toMatch(/^"?Device"?,/);
  expect(csv.split("\n")[0]).toContain("Source");
  await writeFile(resolve("../.cache/r7/query-export.csv"), csv);

  await page.goto("/response?capability=network.block_ip");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("Select at least one available device to continue.");
  await shot("response-empty-en");
  await page
    .getByRole("button", { name: "Select all matching", exact: true })
    .click();
  await expect(
    page.getByRole("checkbox", { name: "Select secfabric 防火墙 1（模拟）", exact: true }),
  ).toBeChecked();
  await expect(
    page.getByRole("checkbox", { name: "Select secfabric 防火墙 2（模拟）", exact: true }),
  ).toBeChecked();
  await expect(
    page.getByRole("checkbox", { name: "Select secfabric 防火墙 3（模拟）", exact: true }),
  ).not.toBeChecked();
  await shot("response-selected-en");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  const ip = page.getByLabel("IP address or CIDR", { exact: true });
  await ip.fill("203.0.113.7");
  await page
    .getByLabel("Reason", { exact: true })
    .fill("Investigate browser acceptance incident");
  await post(page, "/protected-targets", {
    kind: "ip",
    value: "203.0.113.7",
    reason: "Core DNS resolver",
  });
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("203.0.113.7");
  await expect(page.getByRole("alert")).toContainText("Core DNS resolver");
  await shot("protected-rejection-en");
  await ip.fill("64.0.0.0/8");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("/16");
  await expect(page.getByRole("alert")).toContainText(
    "An administrator can adjust",
  );
  await shot("prefix-rejection-en");
  await ip.fill("64.1.0.0/20");
  await page.getByLabel("Time to live", { exact: true }).fill("1h");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(page.getByText("Guardrails passed")).toBeVisible();
  await expect(page.getByText("broad_prefix")).toBeVisible();
  await expect(page.getByText("The expiry is calculated again when submitted.")).toBeVisible();
  await shot("response-plan-en");
  await page
    .getByRole("button", { name: "Submit for approval", exact: true })
    .click();
  await expect(page).toHaveURL(/\/changes\/\d+$/);
  const changePath = new URL(page.url()).pathname;
  const changeID = changePath.split("/").at(-1)!;
  await expect(page.getByText("The expiry is calculated again when submitted.")).toHaveCount(0);
  await expect(page.getByText("Automatic rollback after 1 hour. Expires at (local time):", { exact: false })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Response intent", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Approve", exact: true }),
  ).toHaveCount(0);
  await shot("approval-requester-en");
  const roles = (await (await page.request.get("/api/v1/roles")).json()).items;
  await post(page, "/users", {
    username: "r7.approver",
    displayName: "R7 approver",
    password: "fake-r7-initial-password",
    roleIds: [roles.find((r: { name: string }) => r.name === "approver").id],
  });
  const reviewer = await browser.newContext({
    baseURL: `http://127.0.0.1:${process.env.SF_E2E_PORT ?? 18765}`,
    viewport: { width: 1440, height: 1000 },
  });
  try {
    const approval = await reviewer.newPage();
    approval.on("pageerror", (error) => errors.push(error.message));
    await authenticate(approval, "r7.approver", "fake-r7-initial-password");
    await approval.addInitScript(() => {
      localStorage.setItem("secfabric-language", "zh-CN");
      localStorage.setItem("secfabric-theme", "dark");
    });
    await approval.goto(changePath);
    await expect(
      approval.getByRole("heading", { name: "响应意图", exact: true }),
    ).toBeVisible();
    await expect(approval.getByText("broad_prefix")).toBeVisible();
    await shot("approval-zh-dark", approval);
    await approval.getByRole("button", { name: "批准", exact: true }).click();
    await approval
      .getByRole("dialog")
      .getByRole("textbox")
      .fill("Independent browser review");
    await approval
      .getByRole("dialog")
      .getByRole("button", { name: "确认", exact: true })
      .click();
    await expect(approval.locator(".page-header")).toContainText("成功");
  } finally {
    await reviewer.close();
  }
  await page.reload();
  await expect(page.locator(".page-header")).toContainText("Succeeded");
  await page
    .locator(".page-header")
    .getByRole("button", { name: "Roll back", exact: true })
    .click();
  await page
    .getByRole("dialog")
    .getByLabel("Rollback reason", { exact: true })
    .fill("Browser incident resolved");
  await page.getByRole("dialog").getByRole("textbox").last().fill(changeID);
  await shot("rollback-dialog-en");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Confirm", exact: true })
    .click();
  await expect(page.locator(".page-header")).toContainText("Rolled back");
  await expect(page.getByText("Rolled back early")).toBeVisible();
  await expect(page.getByText("Browser incident resolved")).toBeVisible();
  await shot("rollback-complete-en");

  const publishedPackages = await (await page.request.get("/api/v1/packages")).json();
  const firewallPackage = publishedPackages.items.find((item: { name: string }) => item.name === "demo-firewall");
  expect(firewallPackage).toBeDefined();
  await page.goto("/devices/new");
  await page.getByLabel("Name", { exact: true }).fill("r7-failed-connection");
  await page
    .getByLabel("Choose a package", { exact: true })
    .selectOption({ label: `demo-firewall @ ${firewallPackage.version}` });
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await expect(page.getByLabel("Username", { exact: true })).toBeVisible();
  const labels = await page.locator(".schema-fields label").allTextContents();
  expect(labels.findIndex((v) => v.startsWith("Username"))).toBeLessThan(
    labels.findIndex((v) => v.startsWith("Password")),
  );
  await page
    .getByLabel("Device URL", { exact: true })
    .fill("http://127.0.0.1:1");
  await page.getByLabel("Username", { exact: true }).fill("demo");
  await page
    .getByLabel("Password", { exact: true })
    .fill("env:SF_DEVICE_SECRET_DEMO_PASSWORD");
  await shot("credentials-en");
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  await page
    .getByRole("button", { name: "Test connection", exact: true })
    .click();
  await expect(page.getByText("SF_UPSTREAM_HTTP")).toBeVisible();
  await shot("probe-failure-en");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText(
    "The connection test failed. Save anyway?",
  );
  await shot("probe-save-confirm-en");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Cancel", exact: true })
    .click();

  await page.goto("/packages/import");
  await shot("import-empty-en");
  await page
    .getByLabel("Select package file", { exact: true })
    .setInputFiles({ name: "r7-demo.sfpkg", mimeType: "application/gzip", buffer: archive });
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Import package", exact: true })
    .click();
  await expect(
    page.getByText("Package imported", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Done", exact: true }),
  ).toBeVisible();
  await expect(page.getByText(/Tests: .* passed/)).toBeVisible();
  await shot("import-report-en");
  await page.getByRole("button", { name: "Done", exact: true }).click();

  await page.goto("/audit");
  await page.getByLabel("Username", { exact: true }).fill("ADMI");
  await page
    .getByRole("button", { name: "Apply filters", exact: true })
    .click();
  await expect(page.getByRole("table")).toContainText("admin");
  await page.getByRole("button", { name: "Verify chain", exact: true }).click();
  await expect(page.getByRole("status")).toContainText("Chain intact");
  await shot("audit-search-en");
  await page.keyboard.press("Meta+k");
  await expect(page.getByRole("dialog")).toContainText("Block an IP");
  await shot("command-actions-en");
  await page.keyboard.press("Escape");

  await page.evaluate(() => {
    localStorage.setItem("secfabric-language", "zh-CN");
    localStorage.setItem("secfabric-theme", "dark");
  });
  for (const [name, path] of [
    ["overview-zh-dark", "/"],
    ["rollback-zh-dark", changePath],
    ["protected-zh-dark", "/protected"],
    ["audit-zh-dark", "/audit"],
  ]) {
    await page.goto(path);
    await shot(name);
  }
  const demoDevices = (await (await page.request.get("/api/v1/devices")).json())
    .items;
  const timed = await post(page, "/changes", {
    capability: "network.block_ip",
    selector: {
      deviceIds: [
        demoDevices.find((d: { name: string }) => d.name === "secfabric 防火墙 1（模拟）").id,
      ],
    },
    input: { ip: "192.0.2.209" },
    reason: "Verify local query date rendering",
    ttl: "1h",
  });
  await page.goto("/query");
  await page.getByRole("button", { name: "执行查询", exact: true }).click();
  await expect(page.locator(".summary-ok strong")).toHaveText("2");
  await expect(page.getByRole("table").locator("time")).not.toHaveCount(0);
  const dateCell = page.getByRole("table").locator("time").first();
  await expect(dateCell).toHaveAttribute("title", /T.*Z$/);
  await shot("query-zh-dark");
  await post(page, "/changes/" + timed.id + "/rollback", {
    reason: "Restore date formatting fixture",
  });
  await page.goto("/response");
  await page.getByRole("button", { name: "下一步", exact: true }).click();
  await shot("response-targets-zh-dark");
  await page.setViewportSize({ width: 390, height: 844 });
  await shot("response-mobile-zh-dark");
  await page.goto("/");
  await shot("overview-mobile-zh-dark");
  expect(errors).toEqual([]);
  await writeFile(
    resolve(directory, "r7-manifest.json"),
    JSON.stringify({ screenshots: manifest, pageErrors: errors }, null, 2),
  );
});
