import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import App from "../App";
import i18n from "../lib/i18n";
let requests: { path: string; body: Record<string, unknown> }[];
let permissions: string[];
const change = {
  id: 1,
  capability: "network.block_ip",
  risk: "L2",
  status: "pending_approval",
  reason: "test incident",
  requesterUserId: 1,
  canApprove: false,
  requesterName: "requester",
  plan: [],
  targets: [],
  timeline: [],
  approvals: [],
  guards: [],
  input: { ip: "192.0.2.8" },
};
beforeEach(async () => {
  await i18n.changeLanguage("en");
  requests = [];
  change.canApprove = false;
  permissions = [
    "change:read",
    "change:create",
    "change:approve",
    "change:rollback",
    "settings:manage",
    "protected:manage",
  ];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input).replace("/api/v1", "").split("?")[0],
        body = JSON.parse(String(init?.body ?? "{}"));
      requests.push({ path, body });
      if (path === "/auth/me")
        return Response.json({
          user: { id: 1, username: "requester", mustChangePassword: false },
          permissions,
          scope: { all: true, selectors: [] },
        });
      if (path === "/changes/capabilities")
        return Response.json({
          items: [
            {
              id: "network.block_ip",
              title: { en: "Block IP" },
              kind: "mutation",
              risk: "L1",
              deviceCount: 1,
              devices: ["demo-fw-1"],
              input: {
                type: "object",
                properties: {
                  ip: { type: "string", title: "IP address", minLength: 1 },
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
              name: "demo-fw-1",
              labels: {},
              enabled: true,
              healthStatus: "healthy",
            },
          ],
        });
      if (path === "/changes" && init?.method === "POST")
        return Response.json({
          ...change,
          risk: "L1",
          status: body.dryRun ? "planned" : "succeeded",
          id: body.dryRun ? 0 : 1,
          dryRun: body.dryRun,
        });
      if (path === "/changes/1") return Response.json(change);
      if (path === "/changes/1/rollback")
        return Response.json({ ...change, status: "rolled_back" });
      if (path === "/changes" || path === "/approvals")
        return Response.json({
          items: [change],
          total: 1,
          page: 1,
          pageSize: 20,
        });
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
it("requires a preview before submitting a response and sends the reason", async () => {
  const user = userEvent.setup();
  mount("/response");
  await screen.findByRole("heading", { name: "Respond to an incident" });
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.click(screen.getByRole("checkbox", { name: "Select demo-fw-1" }));
  await user.click(screen.getByRole("button", { name: "Next" }));
  await user.type(screen.getByLabelText("IP address"), "192.0.2.8");
  await user.type(screen.getByLabelText("Reason"), "test incident");
  await user.click(screen.getByRole("button", { name: "Next" }));
  await screen.findByText("Guardrails passed");
  expect(
    requests.filter((r) => r.path === "/changes").at(-1)?.body.dryRun,
  ).toBe(true);
  await user.click(screen.getByRole("button", { name: "Execute now" }));
  await waitFor(() =>
    expect(
      requests.some(
        (r) =>
          r.path === "/changes" &&
          r.body.dryRun === false &&
          r.body.reason === "test incident",
      ),
    ).toBe(true),
  );
});
it("does not expose approval buttons to the requester", async () => {
  mount("/changes/1");
  await screen.findByRole("heading", { name: "Change #1" });
  expect(
    screen.queryByRole("button", { name: "Approve" }),
  ).not.toBeInTheDocument();
  expect(
    screen.getByText("You cannot approve your own change."),
  ).toBeInTheDocument();
});
it("hides governance settings from a caller without permissions", async () => {
  permissions = ["change:read"];
  mount("/guardrails");
  await screen.findByRole("heading", { name: "Access denied", level: 1 });
  expect(requests.some((r) => r.path === "/settings/guardrails")).toBe(false);
});

it("uses the server eligibility for an explicitly enabled self approval", async () => {
  change.canApprove = true;
  mount("/changes/1");
  await screen.findByRole("heading", { name: "Change #1" });
  expect(screen.getByRole("button", { name: "Approve" })).toBeInTheDocument();
  expect(screen.getByText("192.0.2.8", { selector: "dd" })).toBeInTheDocument();
  expect(
    screen.queryByText("You cannot approve your own change."),
  ).not.toBeInTheDocument();
});
