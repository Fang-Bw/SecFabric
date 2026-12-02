import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import App from "../App";
import i18n from "../lib/i18n";
import type { Change, ChangeTarget, StepRecord } from "../lib/governance";

const step = (status: string, phase = "apply"): StepRecord => ({
  id: phase === "verify" ? "verify" : "add",
  operation: "blocklist.add",
  phase,
  status,
  startedAt: "2026-10-06T08:00:00Z",
  finishedAt: "2026-10-06T08:00:00.125Z",
  result: {
    data: { applied: true, target: "192.0.2.8" },
    items: [],
    insecureTLS: false,
    latencyMs: 125,
  },
});
const target = (id: number, status: string, drift = false): ChangeTarget => ({
  id,
  deviceId: id,
  deviceName: ["healthy-a", "healthy-b", "failed-c", "drift-d"][id - 1],
  status,
  drift,
  errorCode: drift
    ? "SF_ROLLBACK_FAILED"
    : status === "failed"
      ? "SF_VERIFY_FAILED"
      : "",
  before: {},
  after: {},
  attempts: 1,
  steps: [
    step("succeeded"),
    step(status === "succeeded" ? "succeeded" : "failed", "verify"),
  ],
  rollbackSteps:
    status === "succeeded"
      ? []
      : [step(drift ? "failed" : "succeeded", "rollback")],
});
let detail: Change;
let previewRisk: string;
let saved: Record<string, unknown>;
beforeEach(async () => {
  await i18n.changeLanguage("en");
  previewRisk = "L2";
  saved = {};
  detail = {
    id: 1,
    capability: "network.block_ip",
    input: { ip: "192.0.2.8" },
    reason: "Investigate incident",
    risk: "L2",
    status: "partially_failed",
    requesterName: "operator",
    requesterUserId: 2,
    canApprove: false,
    approvalsRequired: 2,
    approvedBy: "",
    expireAt: "2026-10-07T08:00:00Z",
    createdAt: "2026-10-06T08:00:00Z",
    updatedAt: "2026-10-06T08:00:01Z",
    drift: true,
    error: "",
    plan: [],
    targets: [
      target(1, "succeeded"),
      target(2, "succeeded"),
      target(3, "failed"),
      target(4, "rollback_failed", true),
    ],
    timeline: [],
    approvals: [],
    guards: [],
    dryRun: false,
    idempotent: false,
  };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input).replace("/api/v1", "").split("?")[0];
      if (path === "/auth/me")
        return Response.json({
          user: { id: 1, username: "reviewer", mustChangePassword: false },
          permissions: [
            "change:read",
            "change:create",
            "change:rollback",
            "settings:manage",
          ],
          scope: { all: true, selectors: [] },
        });
      if (path === "/changes/1") return Response.json(detail);
      if (path === "/changes/capabilities")
        return Response.json({
          items: [
            {
              id: "network.block_ip",
              title: { en: "Block IP" },
              kind: "mutation",
              risk: "L1",
              deviceCount: 3,
              devices: ["healthy-a"],
              input: {
                type: "object",
                properties: {
                  ip: {
                    type: "string",
                    title: "IP address",
                    "x-sf-target": "ip-or-cidr",
                  },
                  ttl: { type: "string" },
                },
                required: ["ip"],
              },
            },
          ],
        });
      if (path === "/changes/devices")
        return Response.json({
          items: [
            {
              id: 1,
              name: "healthy-a",
              labels: {},
              healthStatus: "healthy",
              enabled: true,
            },
          ],
        });
      if (path === "/changes")
        return Response.json({
          ...detail,
          risk: previewRisk,
          dryRun: true,
          ttl: "24h0m0s",
          targetValues: [{ kind: "ip-or-cidr", value: "192.0.2.8" }],
          excludedScope: 3,
          plan: [
            {
              deviceId: 1,
              deviceName: "healthy-a",
              risk: previewRisk,
              riskReasons:
                previewRisk === "L2"
                  ? [
                      "batch_size",
                      "broad_prefix",
                      "opaque_target",
                      "missing_verify",
                      "missing_rollback",
                    ]
                  : [],
              status: "planned",
              steps: [{ id: "add", operation: "blocklist.add" }],
              rollbackSteps: [{ id: "remove", operation: "blocklist.remove" }],
            },
            {
              deviceId: 2,
              deviceName: "offline-b",
              risk: "L2",
              status: "planned",
              excluded: "health_down",
              steps: [],
            },
            {
              deviceId: 3,
              deviceName: "unsupported-c",
              risk: "L2",
              status: "planned",
              excluded: "unsupported",
              steps: [],
            },
          ],
        });
      if (path === "/settings/guardrails") {
        if (init?.method === "PUT") {
          saved = JSON.parse(String(init.body));
          return Response.json({ success: true });
        }
        return Response.json({
          maxTTLHours: 720,
          rateLimit: 30,
          rateWindowSeconds: 3600,
          dispatchRateLimit: 300,
          dispatchRateWindowSeconds: 3600,
          batchThreshold: 20,
          approvalsRequired: 1,
          concurrency: 4,
          allowSelfApproval: false,
          guards: {
            escalatePrefixV4: 24,
            rejectPrefixV4: 16,
            escalatePrefixV6: 64,
            rejectPrefixV6: 48,
          },
        });
      }
      return Response.json({ items: [] });
    }),
  );
});
afterEach(() => vi.unstubAllGlobals());
function mount(path: string) {
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}
it("P3-1 prioritizes failed devices and collapses successful details and raw JSON", async () => {
  const user = userEvent.setup();
  mount("/changes/1");
  const summary = await screen.findByRole("table", { name: "Device summary" });
  const rows = within(summary).getAllByRole("row").slice(1);
  expect(
    rows.map((row) => within(row).getAllByRole("cell")[0].textContent),
  ).toEqual(["drift-d", "failed-c", "healthy-a", "healthy-b"]);
  expect(rows[0]).toHaveTextContent("SF_ROLLBACK_FAILED");
  expect(
    within(summary).getByRole("columnheader", { name: "Verify" }),
  ).toBeVisible();
  for (const name of ["healthy-a", "healthy-b", "failed-c", "drift-d"]) {
    const device = screen
      .getByText(name, { selector: "summary strong" })
      .closest("details")!;
    expect(device.open).toBe(name === "failed-c" || name === "drift-d");
  }
  const failure = screen
    .getByText("failed-c", { selector: "summary strong" })
    .closest("details")!;
  expect(within(failure).getAllByText("125 ms")[0]).toBeVisible();
  const raw = within(failure).getAllByText("Raw result", {
    selector: "summary",
  })[0];
  expect(raw.closest("details")).not.toHaveAttribute("open");
  expect(within(failure).getAllByText(/applied: true/)[0]).toBeVisible();
  await user.click(raw);
  expect(raw.closest("details")).toHaveAttribute("open");
  expect(raw.closest("details")).toHaveTextContent("insecureTLS");
});
async function preview() {
  const user = userEvent.setup();
  mount("/response");
  await screen.findByRole("heading", { name: "Respond to an incident" });
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.click(screen.getByRole("checkbox", { name: "Select healthy-a" }));
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.type(screen.getByLabelText("IP address"), "192.0.2.8");
  await user.type(screen.getByLabelText("Reason"), "Investigate incident");
  await user.click(screen.getByRole("button", { name: "Next" }));
  await screen.findByText("Guardrails passed");
}
it("P3-2 explains intent, local expiry, risk, exclusions and rollback before approval", async () => {
  await preview();
  expect(
    screen.getByRole("heading", { name: "Response intent" }),
  ).toBeVisible();
  expect(screen.getByText("Block IP · 192.0.2.8 · 1 device(s)")).toBeVisible();
  expect(screen.getByText(/24 hours/)).toBeVisible();
  expect(
    screen.getByText(new Date("2026-10-07T08:00:00Z").toLocaleString("en")),
  ).toBeVisible();
  expect(screen.getByText("Investigate incident")).toBeVisible();
  expect(
    screen.getByText("Independent approval required: 2 reviewer(s)."),
  ).toBeVisible();
  expect(
    screen.getByText("3 matching device(s) excluded by your scope."),
  ).toBeVisible();
  for (const code of [
    "batch_size",
    "broad_prefix",
    "opaque_target",
    "missing_verify",
    "missing_rollback",
  ])
    expect(screen.getByText(code)).toBeVisible();
  expect(screen.getByText("offline-b")).toBeVisible();
  expect(screen.getByText("unsupported-c")).toBeVisible();
  expect(screen.getByText("blocklist.remove")).toBeVisible();
  expect(
    screen.getByRole("button", { name: "Submit for approval" }),
  ).toBeVisible();
});
it("P3-2 offers immediate execution for L1", async () => {
  previewRisk = "L1";
  await preview();
  expect(screen.getByRole("button", { name: "Execute now" })).toBeVisible();
});
it("P2-2 edits IPv4 and IPv6 guard thresholds", async () => {
  const user = userEvent.setup();
  mount("/guardrails");
  const threshold = await screen.findByLabelText(
    "IPv4: require approval below /",
  );
  await user.clear(threshold);
  await user.type(threshold, "28");
  expect(screen.getByLabelText("IPv6: reject below /")).toHaveValue(48);
  await user.click(screen.getByRole("button", { name: "Save" }));
  await screen.findByText("Changes saved.");
  expect(saved.guards).toEqual({
    escalatePrefixV4: 28,
    rejectPrefixV4: 16,
    escalatePrefixV6: 64,
    rejectPrefixV6: 48,
  });
});

it("R7-review localizes change step and target failures through the global error view", async () => {
  mount("/changes/1");
  await screen.findByRole("heading", { name: "Change #1" });
  expect(screen.getAllByText("Device verification failed.").length).toBeGreaterThan(0);
  expect(screen.getAllByText("Device rollback failed.").length).toBeGreaterThan(0);
});

it.each(["en", "zh-CN"])("R12e explains skipped writes per device and in the summary in %s", async (language) => {
  await i18n.changeLanguage(language);
  detail.targets = [target(1, "succeeded"), target(2, "succeeded")];
  detail.targets[0].steps = [step("skipped"), step("succeeded", "verify")];
  detail.plan = [{ deviceId: 1, deviceName: "healthy-a", packageName: "demo-firewall", packageVersion: "1.0.0", risk: "L1", status: "planned", before: {}, steps: [{ id: "add", operation: "blocklist.add", skipIf: "steps.current.data.exists" }] }];
  mount("/changes/1");
  const table = await screen.findByRole("table", { name: language === "en" ? "Device summary" : "设备汇总" });
  const skipped = within(table).getAllByRole("row")[1];
  expect(skipped).toHaveTextContent(language === "en" ? "The target is already blocked; the write was skipped." : "目标已存在于设备封禁列表，幂等跳过。");
  expect(skipped).toHaveTextContent("steps.current.data.exists");
  expect(screen.getByText(language === "en" ? "1 device(s) skipped because the target was already blocked." : "1 台设备因目标已存在于封禁列表而跳过。")).toBeVisible();
  expect(within(table).getAllByRole("row")[2]).not.toHaveTextContent("steps.current.data.exists");
});

it("R12e gives the saved skip condition for other capabilities without claiming the target is blocked", async () => {
  detail.capability = "custom.respond";
  detail.targets = [target(1, "succeeded")];
  detail.targets[0].steps = [step("skipped")];
  detail.plan = [{ deviceId: 1, deviceName: "healthy-a", packageName: "custom", packageVersion: "1.0.0", risk: "L1", status: "planned", before: {}, steps: [{ id: "add", operation: "blocklist.add", skipIf: "steps.current.data.ready == false" }] }];
  mount("/changes/1");
  const table = await screen.findByRole("table", { name: "Device summary" });
  expect(table).toHaveTextContent("The saved skip condition matched; no write was sent.");
  expect(table).toHaveTextContent("steps.current.data.ready == false");
  expect(table).not.toHaveTextContent("already blocked");
});

it("R12e does not invent a skip reason for historical changes without saved conditions", async () => {
  detail.targets = [target(1, "succeeded")];
  detail.targets[0].steps = [step("skipped")];
  detail.plan = [];
  mount("/changes/1");
  const table = await screen.findByRole("table", { name: "Device summary" });
  expect(table).toHaveTextContent("Recorded as skipped; this change has no saved condition details.");
  expect(screen.getByText("1 device(s) skipped; see each device's explanation.")).toBeVisible();
  expect(table).not.toHaveTextContent("already blocked");
});

it("R12e shows device validation only after an empty Next attempt and clears it on selection", async () => {
  const user = userEvent.setup();
  mount("/response");
  await screen.findByRole("heading", { name: "Respond to an incident" });
  await user.click(screen.getByRole("button", { name: "Next" }));
  const hint = "Select at least one available device to continue.";
  expect(screen.queryByText(hint)).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByRole("alert")).toHaveTextContent(hint);
  await user.click(screen.getByRole("checkbox", { name: "Select healthy-a" }));
  expect(screen.queryByText(hint)).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Clear selection" }));
  expect(screen.queryByText(hint)).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByRole("alert")).toHaveTextContent(hint);
  await user.click(screen.getByRole("button", { name: "Select all matching" }));
  expect(screen.queryByText(hint)).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByLabelText("IP address")).toBeVisible();
});

it.each(["en", "zh-CN"])("R28a saves independent dispatch quota and window in %s", async (language) => {
  await i18n.changeLanguage(language);
  const user = userEvent.setup();
  mount("/guardrails");
  const quota = await screen.findByLabelText(language === "en" ? "Dispatch changes per window" : "派单额度");
  const window = screen.getByLabelText(language === "en" ? "Dispatch window (seconds)" : "派单窗口（秒）");
  expect(quota).toHaveValue(300);
  expect(window).toHaveValue(3600);
  expect(screen.getByText(language === "en" ? "Ticket changes from data search dispatch, OAPI dispatch and L2 linkage are counted separately and do not consume the manual change quota." : "数据检索派单、开放接口派单与 L2 联动产生的工单变更单独计数，不占用手工变更额度。")).toBeVisible();
  expect(quota).toHaveAttribute("max", "10000");
  expect(window).toHaveAttribute("max", "86400");
  await user.clear(quota); await user.type(quota, "450");
  await user.clear(window); await user.type(window, "120");
  await user.click(screen.getByRole("button", { name: language === "en" ? "Save" : "保存" }));
  await screen.findByText(language === "en" ? "Changes saved." : "更改已保存。");
  expect(saved).toMatchObject({ dispatchRateLimit: 450, dispatchRateWindowSeconds: 120, rateLimit: 30, rateWindowSeconds: 3600 });
});
