import { beforeEach, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import App from "../App";
import { clearSearchSessions } from "../lib/data-search-sessions";
import i18n from "../lib/i18n";
import { createTab, saveTabs } from "./model";
let permissions: string[],
  requests: { url: string; body: Record<string, unknown> }[];
const fields = [
  {
    key: "event_time",
    title: { en: "Time" },
    type: "TIME",
    tier: "common",
    operators: ["between"],
    facet: false,
    default_column: true,
  },
  {
    key: "pname",
    title: { en: "Process" },
    type: "STRING",
    tier: "core",
    operators: ["eq", "ne"],
    facet: true,
    default_column: true,
  },
];
beforeEach(() => {
  permissions = ["data:search"];
  requests = [];
  localStorage.clear();
  clearSearchSessions();
  sessionStorage.clear();
  void i18n.changeLanguage("en");
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url, init) => {
      const path = String(url),
        body = JSON.parse(init?.body ?? "{}");
      requests.push({ url: path, body });
      const me = {
        user: {
          id: 7,
          username: "tester",
          displayName: "Tester",
          mustChangePassword: false,
        },
        permissions,
        scope: { all: true },
      };
      if (path.endsWith("/auth/me")) return Response.json(me);
      if (path.endsWith("/data/kinds"))
        return Response.json({
          items: [
            {
              key: "event",
              title: { en: "Event" },
              reserved: false,
              data_types: [
                { key: "process_start", title: { en: "Process Start" } },
              ],
              fields,
            },
          ],
        });
      if (path.endsWith("/data/parse"))
        return Response.json({
          filter: body.filter ?? {},
          q: "",
          representable: true,
          diagnostics: [],
        });
      if (path.endsWith("/data/queries") && init?.method === "POST")
        return Response.json({ id: 2, ...body, ownerId: 7 });
      if (path.endsWith("/data/queries"))
        return Response.json({
          items: [
            {
              id: 1,
              ownerId: 8,
              name: "Shared investigation",
              shared: true,
              spec: { kind: "event", dataTypes: ["process_start"], filter: {} },
              createdAt: "2026-10-06T00:00:00Z",
            },
          ],
        });
      if (path.endsWith("/data/history"))
        return Response.json({
          items: [
            {
              id: 3,
              spec: { kind: "event", dataTypes: ["process_start"], filter: {} },
              createdAt: "2026-10-06T00:00:00Z",
            },
          ],
        });
      return Response.json({ items: [] });
    }),
  );
});
function open(
  path = "/data-search",
  state?: unknown,
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } }),
) {
  return render(
    <MemoryRouter initialEntries={[{ pathname: path, state }]}>
      <QueryClientProvider client={client}>
        <App />
      </QueryClientProvider>
    </MemoryRouter>,
  );
}
it("R10 hides navigation and command entry without data:search and guards direct routes", async () => {
  permissions = [];
  open();
  expect(
    await screen.findByRole("heading", { name: "Access denied", level: 1 }),
  ).toBeVisible();
  expect(
    screen.queryByRole("link", { name: "Data search" }),
  ).not.toBeInTheDocument();
  await userEvent.keyboard("{Control>}k{/Control}");
  expect(
    screen.queryByRole("option", { name: "Data search" }),
  ).not.toBeInTheDocument();
});
it("R10 lazy workspace works with data-only permission, restores shared queries read-only and history in new tabs", async () => {
  const user = userEvent.setup();
  open();
  expect(
    await screen.findByRole("heading", { name: "Data search" }),
  ).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Saved queries" }));
  expect(await screen.findByText("Shared investigation")).toBeVisible();
  expect(
    screen.getByText("Shared, read-only · restore as your own query"),
  ).toBeVisible();
  expect(
    screen.queryByRole("button", { name: "Delete" }),
  ).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Restore in new tab" }));
  expect(
    screen.getByRole("tab", { name: "Shared investigation" }),
  ).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Query history" }));
  await user.click(
    await screen.findByRole("button", { name: "Restore in new tab" }),
  );
  await waitFor(() => expect(screen.getAllByRole("tab")).toHaveLength(5));
  expect(requests.some((r) => /\/packages|\/devices/.test(r.url))).toBe(false);
});
it("R10 saves query spec with personal or shared visibility", async () => {
  const user = userEvent.setup();
  open();
  await user.click(await screen.findByRole("button", { name: "Save query" }));
  await user.clear(screen.getByLabelText("Name"));
  await user.type(screen.getByLabelText("Name"), "Incident research");
  await user.click(screen.getByLabelText("Shared"));
  await user.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() =>
    expect(
      requests.some(
        (r) => r.body.name === "Incident research" && r.body.shared === true,
      ),
    ).toBe(true),
  );
  expect(await screen.findByText("Query saved.")).toBeVisible();
});
it("R10 response wizard receives target and reason but still starts at capability selection", async () => {
  permissions = ["change:create"];
  const original = fetch;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url, init) => {
      if (String(url).endsWith("/changes/capabilities"))
        return Response.json({
          items: [
            {
              id: "network.block_ip",
              kind: "mutation",
              risk: "L1",
              title: { en: "Block IP" },
              deviceCount: 1,
              devices: ["fw"],
              input: {
                type: "object",
                properties: {
                  ip: {
                    type: "string",
                    title: "IP address",
                    "x-sf-target": "ip-or-cidr",
                  },
                },
                required: ["ip"],
              },
            },
          ],
        });
      if (String(url).endsWith("/changes/devices"))
        return Response.json({
          items: [
            {
              id: 1,
              name: "fw",
              labels: {},
              enabled: true,
              healthStatus: "healthy",
            },
          ],
        });
      return original(url, init);
    }),
  );
  open("/response", {
    dataSearch: {
      capability: "network.block_ip",
      input: { ip: "203.0.113.66" },
      reason: "From data search: Process Start host_ip=10.20.0.10",
    },
  });
  expect(
    await screen.findByRole("combobox", { name: "Capability" }),
  ).toBeVisible();
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  await userEvent.click(screen.getByRole("checkbox", { name: "Select fw" }));
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByLabelText("IP address")).toHaveValue("203.0.113.66");
  expect(screen.getByLabelText("Reason")).toHaveValue(
    "From data search: Process Start host_ip=10.20.0.10",
  );
  expect(requests.some((r) => r.url.endsWith("/changes"))).toBe(false);
});
it("R10 package details expose dataset kinds, pushdown operators and limits", async () => {
  permissions = ["package:read"];
  const original = fetch;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url, init) =>
      String(url).endsWith("/packages/9")
        ? Response.json({
            id: 9,
            name: "demo-hids",
            version: "1",
            displayName: { en: "Demo HIDS" },
            vendor: "demo",
            product: "hids",
            deviceTypes: ["hids"],
            status: "active",
            redistributable: true,
            source: {},
            operations: [],
            bindings: [],
            credentials: {},
            tests: { cases: [] },
            datasets: [
              {
                id: "process",
                kind: "event",
                dataTypes: ["process_start"],
                pushdown: { host_ip: ["eq", "in"] },
                maxRows: 5000,
                timePushdown: true,
              },
            ],
          })
        : original(url, init),
    ),
  );
  open("/packages/9");
  await userEvent.click(await screen.findByRole("tab", { name: "Datasets" }));
  expect(screen.getByText("event / process_start")).toBeVisible();
  expect(screen.getByText("host_ip: eq, in")).toBeVisible();
  expect(screen.getByText(/5000/)).toBeVisible();
});

function searchBackend() {
  const original = fetch;
  let count = 0;
  const posts: Record<string, unknown>[] = [];
  const reads: string[] = [];
  let expired = false;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url, init) => {
      const path = String(url);
      const basis = { fetched: 500, matched: 150, truncated: false };
      const rows = [
        {
          event_time: "2026-10-06T09:00:00Z",
          pname: "curl",
          host_ip: "10.20.0.10",
        },
      ];
      if (path.endsWith("/data/searches") && init?.method === "POST") {
        posts.push(JSON.parse(String(init.body)));
        count++;
        return Response.json({
          id: "review-session-" + count,
          status: "complete",
          partial: false,
          sources: [],
          rows,
          basis,
          time: { from: "2026-10-06T09:00:00Z", to: "2026-10-06T10:00:00Z" },
          latencyMs: 1,
        });
      }
      if (/\/data\/searches\/.+\/(events|timeline)/.test(path)) {
        reads.push(path);
        if (expired)
          return Response.json({ code: "SF_NOT_FOUND" }, { status: 404 });
        return Response.json(
          path.includes("/events")
            ? { rows, total: 150, page: 1, pageSize: 50, basis }
            : { span: "1m", buckets: [], basis },
        );
      }
      if (path.endsWith("/data/kinds"))
        return Response.json({
          items: [
            {
              key: "event",
              title: { en: "Event" },
              data_types: [
                { key: "process_start", title: { en: "Process Start" } },
              ],
              fields,
              default_columns: ["pname", "event_time"],
            },
            { key: "alert", title: { en: "Alert" }, data_types: [], fields },
          ],
        });
      return original(url, init);
    }),
  );
  return {
    posts,
    reads,
    expire: () => {
      expired = true;
    },
    renew: () => {
      expired = false;
    },
  };
}
it("review P2-1 investigations execute in the current or newly opened tab without another search click", async () => {
  const backend = searchBackend();
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Search" }));
  await userEvent.click(
    await screen.findByRole("button", { name: "Investigate" }),
  );
  await userEvent.click(
    screen.getByRole("menuitem", { name: "Filter by Process: curl" }),
  );
  await waitFor(() => expect(backend.posts).toHaveLength(2));
  expect(backend.posts[1].filter).toEqual({
    field: "pname",
    op: "eq",
    value: "curl",
  });
  await userEvent.click(
    await screen.findByRole("button", { name: "Investigate" }),
  );
  await userEvent.click(
    screen.getByRole("menuitem", { name: "View related alerts" }),
  );
  await waitFor(() => expect(backend.posts).toHaveLength(3));
  expect(backend.posts[2]).toMatchObject({
    kind: "alert",
    filter: { field: "host_ip", op: "eq", value: "10.20.0.10" },
  });
});
it("review P2-2 restores server sessions with page and sort after remount and offers rerun on expiry", async () => {
  const backend = searchBackend();
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  let view = open("/data-search", undefined, client);
  await userEvent.click(await screen.findByRole("button", { name: "Search" }));
  const table = await screen.findByRole("table");
  await userEvent.click(within(table).getByRole("button", { name: "Process" }));
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  await waitFor(() =>
    expect(
      backend.reads.filter((path) => path.includes("/events")).at(-1),
    ).toContain("page=2"),
  );
  view.unmount();
  view = open("/data-search", undefined, client);
  expect(await screen.findByRole("table")).toBeVisible();
  await waitFor(() =>
    expect(
      backend.reads.filter((path) => path.includes("/events")).at(-1),
    ).toContain("page=2"),
  );
  expect(
    backend.reads.filter((path) => path.includes("/events")).at(-1),
  ).toContain("pname");
  expect(backend.posts).toHaveLength(1);
  expect(JSON.stringify(localStorage)).not.toContain("review-session-");
  expect(JSON.stringify(sessionStorage)).toContain("review-session-1");
  view.unmount();
  backend.expire();
  open("/data-search", undefined, client);
  expect(
    (await screen.findAllByText("Search results have expired")).length,
  ).toBeGreaterThan(0);
  expect(screen.queryByRole("table")).not.toBeInTheDocument();
  backend.renew();
  await userEvent.click(
    screen.getAllByRole("button", { name: "Search again" })[0],
  );
  await waitFor(() => expect(backend.posts).toHaveLength(2));
  expect(await screen.findByRole("table")).toBeVisible();
});

it("review P2-3 honors kind defaults in order over legacy field flags", async () => {
  searchBackend();
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Search" }));
  expect(
    within(await screen.findByRole("table")).getAllByRole("columnheader")[1],
  ).toHaveTextContent("Process");
});


function auditBackend() {
  searchBackend();
  const original = globalThis.fetch;
  const auditFields = [
    ["operator", "Operator"],
    ["operator_ip", "Operator IP"],
    ["action", "Action"],
    ["object", "Object"],
    ["result", "Result"],
    ["source_device", "Source device"],
  ];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url, init) => {
      if (!String(url).endsWith("/data/kinds")) return original(url, init);
      return Response.json({
        items: [{
          key: "event",
          title: { en: "Event" },
          reserved: false,
          data_types: [
            { key: "process_start", title: { en: "Process Start" } },
            {
              key: "audit",
              title: { en: "Audit" },
              default_columns: ["event_time", "operator", "operator_ip", "action", "object", "result", "source_device"],
            },
          ],
          default_columns: ["pname", "event_time"],
          fields: [
            ...fields,
            ...auditFields.map(([key, title]) => ({
              key,
              title: { en: title },
              type: key === "operator_ip" ? "IP" : "STRING",
              tier: key === "source_device" ? "common" : "core",
              facet: true,
              default_column: false,
              operators: ["eq"],
              data_types: key === "source_device" ? undefined : ["audit"],
            })),
          ],
        }],
      });
    }),
  );
}
function selectedHeaders() {
  return within(screen.getByRole("table"))
    .getAllByRole("columnheader")
    .slice(1, -1)
    .map((header) => header.textContent);
}
it("R11b uses audit subtype defaults and restores kind defaults when selecting all or process events", async () => {
  auditBackend();
  open();
  await userEvent.selectOptions(
    await screen.findByRole("combobox", { name: "Subtype" }),
    "audit",
  );
  await userEvent.click(screen.getByRole("button", { name: "Search" }));
  await screen.findByRole("table");
  expect(selectedHeaders()).toEqual(["Time", "Operator", "Operator IP", "Action", "Object", "Result", "Source device"]);
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Subtype" }), "");
  expect(selectedHeaders()).toEqual(["Process", "Time"]);
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Subtype" }), "process_start");
  expect(selectedHeaders()).toEqual(["Process", "Time"]);
});
it.each([
  { name: "duplicate subtype", dataTypes: ["audit", "audit"], columns: [], want: ["Time", "Operator", "Operator IP", "Action", "Object", "Result", "Source device"] },
  { name: "mixed subtypes", dataTypes: ["audit", "process_start"], columns: [], want: ["Process", "Time"] },
  { name: "explicit columns", dataTypes: ["audit"], columns: ["result", "operator"], want: ["Result", "Operator"] },
])("R11b restores $name column selection consistently", async ({ dataTypes, columns, want }) => {
  auditBackend();
  const tab = createTab({ dataTypes });
  tab.columns = columns;
  saveTabs(localStorage, 7, [tab], tab.id);
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Search" }));
  await screen.findByRole("table");
  expect(selectedHeaders()).toEqual(want);
});
