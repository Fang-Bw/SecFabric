import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, afterEach, expect, it, vi } from "vitest";
import App from "../App";
import i18n from "../lib/i18n";
import { ResponseIntent } from "../components/response-intent";
import { ChangeTable } from "../pages/changes";
import type { Change } from "../lib/governance";

let requests: { path: string; body: Record<string, unknown> }[];
let status: string;
let unavailable: boolean;
let completedAt: string;
let systemRollback: boolean;
let irreversible: boolean;
let recoveredRollback: boolean;
const at = "2026-10-06T08:00:00Z";
const devices = [
  {
    id: 1,
    name: "edge-a",
    labels: { zone: "edge" },
    enabled: true,
    healthStatus: "healthy",
    packageName: "demo",
    packageVersion: "1",
  },
  {
    id: 2,
    name: "edge-b",
    labels: { zone: "edge" },
    enabled: true,
    healthStatus: "down",
    packageName: "demo",
    packageVersion: "1",
  },
  {
    id: 3,
    name: "core-c",
    labels: { zone: "core" },
    enabled: true,
    healthStatus: "healthy",
    packageName: "other",
    packageVersion: "1",
  },
];
const capability = {
  id: "network.block_ip",
  kind: "mutation",
  title: { en: "Block IP", zh: "封禁 IP" },
  risk: "L1",
  deviceCount: 2,
  devices: ["edge-a", "edge-b"],
  packages: ["demo@1"],
  input: {
    type: "object",
    required: ["ip"],
    properties: {
      ip: { type: "string", title: "IP address" },
      ttl: { type: "string" },
    },
  },
};
const detail = (): Change => ({
  id: 7,
  status,
  risk: "L2",
  capability: "network.block_ip",
  requesterUserId: 2,
  requesterName: "operator",
  canApprove: true,
  reason: "Investigate incident",
  input: { ip: "64.1.0.0/20", ttl: "1h0m0s" },
  ttl: "1h0m0s",
  createdAt: at,
  updatedAt: at,
  approvedBy: "",
  drift: false,
  error: "",
  dryRun: false,
  idempotent: false,
  expireAt: "2026-10-06T09:00:00Z",
  approvalsRequired: 1,
  approvals: [],
  guards: [],
  targets: recoveredRollback ? [{id:1,deviceId:1,deviceName:"recovered-edge",status:"rolled_back",drift:false,errorCode:"",before:{},after:{},steps:[],attempts:2,rollbackSteps:[{id:"remove",operation:"blocklist.remove",phase:"rollback",status:"failed",startedAt:at,finishedAt:at,errorCode:"SF_UPSTREAM_HTTP",result:{}},{id:"remove",operation:"blocklist.remove",phase:"rollback",status:"succeeded",startedAt:at,finishedAt:at,errorCode:"",result:{}}]}] : [],
  timeline:
    status === "rolled_back"
      ? [{ status: "rolled_back", at: completedAt }]
      : [],
  targetValues: [{ kind: "ip-or-cidr", value: "64.1.0.0/20" }],
  rollbacks:
    status === "rolled_back"
      ? [
          {
            actorKind: systemRollback ? "system" : "session",
            actorName: systemRollback ? "system" : "reviewer",
            at: "2026-10-06T08:30:00Z",
            reason: systemRollback ? "automatic_recovery" : "Incident resolved",
            retry: false,
          },
        ]
      : [],
  plan: [
    {
      deviceId: 1,
      deviceName: "edge-a",
      packageName: "demo",
      packageVersion: "1",
      risk: "L2",
      riskReasons: ["broad_prefix"],
      status: "planned",
      steps: [{ id: "add", operation: "blocklist.add" }],
      rollbackSteps: [{ id: "remove", operation: "blocklist.remove" }],
      before: {},
      irreversible: irreversible ? {en:"Submission cannot be undone",zh:"提交不可撤销"} : undefined,
    },
  ],
});
beforeEach(async () => {
  await i18n.changeLanguage("en");
  requests = [];
  status = "pending_approval";
  unavailable = false;
  systemRollback = false;
  irreversible = false;
  recoveredRollback = false;
  completedAt = "2026-10-06T08:30:00Z";
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input).replace("/api/v1", "").split("?")[0];
      const body = JSON.parse(String(init?.body ?? "{}"));
      requests.push({ path, body });
      if (path === "/auth/me")
        return Response.json({
          user: { id: 1, username: "reviewer", mustChangePassword: false },
          permissions: [
            "change:create",
            "change:read",
            "change:approve",
            "change:rollback",
            "device:read",
            "device:write",
            "package:read",
            "query:execute",
            "protected:manage",
          ],
          scope: { all: true, selectors: [] },
        });
      if (path === "/changes/capabilities")
        return Response.json({ items: [capability] });
      if (path === "/capabilities")
        return Response.json({
          items: [
            {
              ...capability,
              id: "blocklist.read",
              kind: "readonly",
              input: {},
            },
          ],
        });
      if (path === "/changes/devices" || path === "/devices")
        return Response.json({
          items: devices.map((d) =>
            unavailable ? { ...d, enabled: false } : d,
          ),
          total: 3,
        });
      if (path === "/packages")
        return Response.json({
          items: [
            {
              id: 1,
              name: "demo",
              version: "1",
              status: "active",
              deviceTypes: ["firewall"],
            },
          ],
          total: 1,
        });
      if (path === "/changes/7" || path === "/changes")
        return Response.json({ ...detail(), dryRun: body.dryRun === true });
      return Response.json({ items: [] });
    }),
  );
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});
function mount(path: string) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return client;
}

it("R7-5 requires explicit write devices and sends only chosen IDs after a label filter", async () => {
  const user = userEvent.setup();
  mount("/response");
  await user.click(await screen.findByRole("button", { name: "Next" }));
  await user.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByRole("alert")).toHaveTextContent("Select at least one available device to continue.");
  expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
  expect(
    screen.getByRole("checkbox", { name: "Select edge-a" }),
  ).not.toBeChecked();
  expect(
    screen.getByRole("checkbox", { name: "Select core-c" }),
  ).toBeDisabled();
  expect(screen.getByText("This installed package has no binding for this capability.")).toBeVisible();
  await user.type(screen.getByLabelText("Label key"), "zone");
  await user.type(screen.getByLabelText("Label value"), "edge");
  await user.click(screen.getByRole("button", { name: "Add label" }));
  await user.click(screen.getByRole("checkbox", { name: "Select edge-a" }));
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.type(screen.getByLabelText("IP address"), "64.1.0.0/20");
  await user.type(screen.getByLabelText("Reason"), "Investigate incident");
  await user.click(screen.getByRole("button", { name: "Next" }));
  await screen.findByText("Guardrails passed");
  expect(
    requests.filter((r) => r.path === "/changes").at(-1)?.body.selector,
  ).toEqual({ deviceIds: [1] });
});
it("R7-5 select all is explicit and constrained to available filtered write devices", async () => {
  const user = userEvent.setup();
  mount("/response");
  await user.click(await screen.findByRole("button", { name: "Next" }));
  await user.click(screen.getByRole("button", { name: "Select all matching" }));
  expect(screen.getByRole("checkbox", { name: "Select edge-a" })).toBeChecked();
  expect(
    screen.getByRole("checkbox", { name: "Select edge-b" }),
  ).not.toBeChecked();
  expect(
    screen.getByRole("checkbox", { name: "Select core-c" }),
  ).not.toBeChecked();
});
it("R7-5 query devices use checkboxes and explain the empty selection", async () => {
  mount("/query");
  expect(
    await screen.findByRole("checkbox", { name: "Select edge-a" }),
  ).not.toBeChecked();
  expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
  expect(screen.getByText(/Leave empty to/)).toBeVisible();
});
it("R7-6 approval detail shows intent risk evidence and recovery before device details", async () => {
  mount("/changes/7");
  const intent = await screen.findByRole("heading", {
    name: "Response intent",
  });
  expect(screen.getByText("broad_prefix")).toBeVisible();
  expect(screen.getByText("blocklist.remove")).toBeVisible();
  const parameters = screen.getByRole("heading", { name: "Parameters" });
  expect(
    intent.compareDocumentPosition(parameters) &
      Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  expect(screen.getByText("1 hour", { selector: "dd span" })).toBeVisible();
});
it("R7-13 rollback action is in the page header and its dialog asks for a rollback reason", async () => {
  status = "succeeded";
  const user = userEvent.setup();
  mount("/changes/7");
  const title = await screen.findByRole("heading", { name: "Change #7" });
  const header = title.closest(".page-header")!;
  await user.click(
    within(header as HTMLElement).getByRole("button", { name: "Roll back" }),
  );
  expect(
    within(screen.getByRole("dialog")).getByLabelText("Rollback reason"),
  ).toBeVisible();
});
it("R12c does not offer rollback for an explicitly irreversible plan", async () => {
  status = "succeeded";
  irreversible = true;
  mount("/changes/7");
  await screen.findByRole("heading", { name: "Change #7" });
  expect(screen.queryByRole("button", { name: "Roll back" })).not.toBeInTheDocument();
  expect(screen.getAllByText("Submission cannot be undone")[0]).toBeVisible();
});
it("R12c summarizes a recovered rollback as succeeded while retaining failed history", async () => {
  status = "rolled_back";
  recoveredRollback = true;
  mount("/changes/7");
  const table = await screen.findByRole("table", {name:"Device summary"});
  const row = within(table).getByRole("row", {name:/recovered-edge/});
  expect(within(row).getAllByRole("cell")[3]).toHaveTextContent("Succeeded");
});
it("R7-13 shows the recorded rollback actor time reason and early expiry annotation", async () => {
  status = "rolled_back";
  mount("/changes/7");
  expect(await screen.findByText("Incident resolved")).toBeVisible();
  expect(screen.getByText("reviewer", { selector: "strong" })).toBeVisible();
  expect(screen.getByText("Rolled back early")).toBeVisible();
  expect(
    screen.getAllByText(new Date("2026-10-06T08:30:00Z").toLocaleString("en")),
  ).toHaveLength(2);
});
it("R7-13 protected target form labels its explanation rather than change reason", async () => {
  const user = userEvent.setup();
  mount("/protected");
  await user.click(
    await screen.findByRole("button", { name: "Protect a target" }),
  );
  expect(
    within(screen.getByRole("dialog")).getByLabelText("Description"),
  ).toBeVisible();
});

it("R7-review keeps explicit IDs when health changes after preview", async () => {
  const user = userEvent.setup();
  const client = mount("/response");
  await user.click(await screen.findByRole("button", { name: "Next" }));
  await user.click(screen.getByRole("checkbox", { name: "Select edge-a" }));
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.type(screen.getByLabelText("IP address"), "64.1.0.0/20");
  await user.type(screen.getByLabelText("Reason"), "Investigate incident");
  await user.click(screen.getByRole("button", { name: "Next" }));
  await screen.findByText("Guardrails passed");
  unavailable = true;
  await act(() => client.invalidateQueries({ queryKey: ["change-devices"] }));
  await user.click(screen.getByRole("button", { name: "Submit for approval" }));
  expect(
    requests.filter((r) => r.path === "/changes").at(-1)?.body.selector,
  ).toEqual({ deviceIds: [1] });
});
it("R7-review changing the query device type clears hidden selected IDs", async () => {
  const user = userEvent.setup();
  mount("/query");
  await user.click(
    await screen.findByRole("checkbox", { name: "Select edge-a" }),
  );
  await user.selectOptions(screen.getByLabelText("Device types"), "waf");
  expect(screen.getByText("0 device(s) selected")).toBeVisible();
});
it("R7-review an early failed request does not mark a late completed rollback early", async () => {
  status = "rolled_back";
  completedAt = "2026-10-06T09:01:00Z";
  mount("/changes/7");
  await screen.findByText("Incident resolved");
  expect(screen.queryByText("Rolled back early")).not.toBeInTheDocument();
});

it("R7-review localizes automatic rollback audit context", async () => {
  status = "rolled_back";
  systemRollback = true;
  mount("/changes/7");
  expect(await screen.findByText("Automatic recovery")).toBeVisible();
  expect(screen.getByText("System", { selector: "strong" })).toBeVisible();
});

it("R7-visual persisted pending expiry is fixed and has no resubmission hint", async () => {
  mount("/changes/7");
  expect(
    await screen.findByText(
      "Automatic rollback after 1 hour. Expires at (local time):",
      { exact: false },
    ),
  ).toBeVisible();
  expect(
    screen.queryByText("The expiry is calculated again when submitted."),
  ).not.toBeInTheDocument();
  expect(screen.queryByText(/Preview expiry/)).not.toBeInTheDocument();
});
it("R7-visual dry-run plan retains preview expiry and recalculation hint", () => {
  render(<ResponseIntent plan={{ ...detail(), dryRun: true }} />);
  expect(screen.getByText(/Preview expiry/)).toBeVisible();
  expect(
    screen.getByText("The expiry is calculated again when submitted."),
  ).toBeVisible();
});
function emulateEnglishBrowserLocale() {
  const original = Date.prototype.toLocaleString;
  vi.spyOn(Date.prototype, "toLocaleString").mockImplementation(function (
    this: Date,
    locales?: Intl.LocalesArgument,
    options?: Intl.DateTimeFormatOptions,
  ) {
    return original.call(this, locales ?? "en", options);
  });
}
it("R7-visual Chinese change detail localizes both expiry and timeline dates", async () => {
  emulateEnglishBrowserLocale();
  await i18n.changeLanguage("zh-CN");
  status = "rolled_back";
  mount("/changes/7");
  expect(
    await screen.findByText(
      new Date("2026-10-06T09:00:00Z").toLocaleString("zh-CN"),
    ),
  ).toBeVisible();
  const dates = screen.getAllByText(
    new Date(completedAt).toLocaleString("zh-CN"),
  );
  expect(dates).toHaveLength(2);
  expect(
    screen.queryByText(new Date(completedAt).toLocaleString("en")),
  ).not.toBeInTheDocument();
});
it("R7-visual Chinese change lists localize the expiry column", async () => {
  emulateEnglishBrowserLocale();
  await i18n.changeLanguage("zh-CN");
  render(
    <MemoryRouter>
      <ChangeTable rows={[detail()]} />
    </MemoryRouter>,
  );
  expect(
    screen.getByText(new Date("2026-10-06T09:00:00Z").toLocaleString("zh-CN")),
  ).toBeVisible();
});

it.each(["/response", "/devices/new"])(
  "R7-14 Chinese wizard %s uses step wording instead of pagination wording",
  async (path) => {
    await i18n.changeLanguage("zh-CN");
    mount(path);
    expect(await screen.findByRole("button", { name: /^下一步$/ })).toBeVisible();
    expect(screen.queryByRole("button", { name: /^下一页$/ })).not.toBeInTheDocument();
  },
);
