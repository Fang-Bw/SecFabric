import { beforeEach, expect, it, vi } from "vitest";
import { readFileSync } from "node:fs";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import i18n from "../lib/i18n";
import "./i18n";
import {
  Facet,
  SessionError,
  Histogram,
  SourceBar,
  BasisNotice,
} from "./results";
import { ApiError } from "../lib/api";
import { ExportDialog } from "./drawers";
import { InvestigationMenu, ResultsTable } from "./table";
import { downloadExport } from "./api";
import type { DataField, Source } from "./types";
const basis = { fetched: 5000, matched: 20, truncated: true };
const field: DataField = {
  key: "pname",
  title: { en: "Process name" },
  type: "STRING",
  operators: ["eq", "ne"],
  facet: true,
  tier: "core",
  default_column: true,
};
beforeEach(() => {
  void i18n.changeLanguage("en");
  vi.restoreAllMocks();
});
function wrapper({ children }: { children: React.ReactNode }) {
  return (
    <MemoryRouter>
      <QueryClientProvider
        client={
          new QueryClient({ defaultOptions: { queries: { retry: false } } })
        }
      >
        {children}
      </QueryClientProvider>
    </MemoryRouter>
  );
}
it("R10 top values display basis and percentage, include and exclude create typed filters", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(
      async () =>
        new Response(
          JSON.stringify({
            basis,
            items: [{ value: "curl", count: 10, percent: 50 }],
          }),
        ),
    ),
  );
  const add = vi.fn(),
    user = userEvent.setup();
  render(
    <Facet
      id="session"
      field={field}
      onFilter={add}
      onClose={() => {}}
      onExpired={() => {}}
    />,
    { wrapper },
  );
  expect(
    await screen.findByText("Based on 20 matched records (5000 fetched)"),
  ).toBeVisible();
  expect(screen.getByText("50.0%")).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Include curl" }));
  expect(add).toHaveBeenCalledWith({ field: "pname", op: "eq", value: "curl" });
  await user.click(screen.getByRole("button", { name: "Exclude curl" }));
  expect(add).toHaveBeenLastCalledWith({
    field: "pname",
    op: "ne",
    value: "curl",
  });
});
it("R10 expired sessions have a dedicated retry action", async () => {
  const retry = vi.fn();
  render(
    <SessionError
      error={new ApiError("SF_NOT_FOUND", "", "")}
      onRetry={retry}
    />,
  );
  expect(screen.getByText("Search results have expired")).toBeVisible();
  await userEvent.click(screen.getByRole("button", { name: "Search again" }));
  expect(retry).toHaveBeenCalled();
});
it("R10 histogram keyboard selection emits an absolute RFC3339 range", async () => {
  const select = vi.fn();
  render(
    <Histogram
      timeline={{
        basis,
        span: "1m0s",
        buckets: [
          { time: "2026-10-06T01:00:00Z", count: 2 },
          { time: "2026-10-06T01:01:00Z", count: 3 },
        ],
      }}
      onSelect={select}
    />,
  );
  await userEvent.selectOptions(screen.getByLabelText("To"), "1");
  await userEvent.click(
    screen.getByRole("button", { name: "Apply range and search" }),
  );
  expect(select).toHaveBeenCalledWith({
    earliest: "2026-10-06T01:00:00.000Z",
    latest: "2026-10-06T01:02:00.000Z",
  });
});
it("R10 source status includes pushed and complete local validation counts", () => {
  render(
    <SourceBar
      sources={[
        {
          deviceId: 1,
          deviceName: "demo-hids",
          dataset: "process",
          status: "ok",
          pushed: [{ field: "host_ip", op: "eq" }],
          local: {
            logic: "and",
            children: [
              { field: "host_ip", op: "eq" },
              { field: "pname", op: "eq" },
            ],
          },
          timePushed: true,
          fetched: 20,
          matched: 3,
          truncated: false,
          latencyMs: 9,
          errors: [],
          mappingErrors: 0,
        } as Source,
      ]}
      onDetail={() => {}}
    />,
  );
  expect(screen.getByText("Pushdown 1 · Local verification 2")).toBeVisible();
});
it("R10 CSV export uses independent truncation headers and the current columns", async () => {
  const fetcher = vi.fn(async (url: string) => {
    expect(url).toContain("/export?");
    return new Response("event_time,pname\nnow,curl\n", {
      headers: {
        "X-Data-Basis": JSON.stringify(basis),
        "X-Export-Truncated": "true",
      },
    });
  });
  vi.stubGlobal("fetch", fetcher);
  const result = await downloadExport("session", "csv", [
    "event_time",
    "pname",
  ]);
  expect(fetcher.mock.calls[0][0]).toContain("columns=event_time%2Cpname");
  expect(result.truncated).toBe(true);
  expect(result.basis).toEqual(basis);
});
it("R10 export truncation can differ from the search basis", async () => {
  const fetcher = vi.fn(async () =>
    Response.json({
      rows: [{ pname: "curl" }],
      basis: { fetched: 100, matched: 100, truncated: false },
      exportTruncated: true,
    }),
  );
  vi.stubGlobal("fetch", fetcher);
  const result = await downloadExport("session", "json", ["pname"]);
  expect(result.basis.truncated).toBe(false);
  expect(result.truncated).toBe(true);
  expect(result.rows).toBe(1);
});

it("review P2-4 uses matched and fetched counts in both languages", async () => {
  const view = render(<BasisNotice basis={basis} />);
  expect(
    screen.getByText("Based on 20 matched records (5000 fetched)"),
  ).toBeVisible();
  await i18n.changeLanguage("zh-CN");
  view.rerender(<BasisNotice basis={basis} />);
  expect(
    await screen.findByText("基于命中的 20 条（共获取 5000 条）"),
  ).toBeVisible();
});
it("review P3-8 failed sources show a localized reason instead of zero counts", () => {
  render(
    <SourceBar
      sources={[
        {
          deviceId: 2,
          deviceName: "fault",
          dataset: "alert",
          status: "error",
          errorCode: "SF_UPSTREAM_TIMEOUT",
          fetched: 0,
          matched: 0,
          pushed: [],
          local: {},
          errors: ["raw timeout"],
          mappingErrors: 0,
          truncated: false,
          timePushed: true,
          latencyMs: 1000,
        },
      ]}
      onDetail={() => {}}
    />,
  );
  expect(screen.queryByText(/0 fetched/)).not.toBeInTheDocument();
  expect(
    screen.getByText(i18n.t("queryErrors.SF_UPSTREAM_TIMEOUT")),
  ).toBeVisible();
  expect(screen.queryByText("raw timeout")).not.toBeInTheDocument();
});
it("review P3-9 export uses the server filename and localized column labels", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(
      async () =>
        new Response("pname\ncurl\n", {
          headers: {
            "Content-Disposition":
              'attachment; filename="secfabric-event-20261006T090000Z.csv"',
          },
        }),
    ),
  );
  expect((await downloadExport("session", "csv", ["pname"])).filename).toBe(
    "secfabric-event-20261006T090000Z.csv",
  );
  render(
    <ExportDialog
      id="session"
      columns={["pname"]}
      fields={[field]}
      basis={basis}
      onClose={() => {}}
      onRetry={() => {}}
    />,
  );
  expect(screen.getByText("Process name")).toHaveAttribute("title", "pname");
});
it("review P3-6 identical targets yield one menu item per capability or investigation", async () => {
  render(
    <InvestigationMenu
      row={{ host_ip: "10.20.0.10", dst_ip: "10.20.0.10" }}
      fields={[
        { ...field, key: "host_ip", type: "IP" },
        { ...field, key: "dst_ip", type: "IP" },
      ]}
      capabilities={[
        {
          id: "network.block_ip",
          kind: "mutation",
          title: { en: "Block IP" },
          risk: "L1",
          deviceCount: 1,
          devices: ["fw"],
          output: {},
          packageCount: 1,
          packages: ["demo"],
          input: {
            type: "object",
            properties: { ip: { type: "string", "x-sf-target": "ip" } },
          },
        },
      ]}
      permissions={["change:create"]}
      reason="test"
      onInvestigate={() => {}}
    />,
    { wrapper },
  );
  await userEvent.click(screen.getByRole("button", { name: "Investigate" }));
  expect(
    screen.getAllByRole("menuitem", { name: "Block IP · 10.20.0.10" }),
  ).toHaveLength(1);
  expect(
    screen.getAllByRole("menuitem", {
      name: "Look up intelligence: 10.20.0.10",
    }),
  ).toHaveLength(1);
});

it("R10c investigation menus constrain scrolling to Radix available height", () => {
  const workspaceStyles = readFileSync("src/data-search/style.css", "utf8");
  const styles = workspaceStyles.match(
    /\.ds-investigation-menu\s*\{([^}]+)\}/,
  )?.[1];
  expect(styles).toMatch(
    /max-height:\s*min\([^;]*var\(--radix-dropdown-menu-content-available-height\)/,
  );
  expect(styles).toMatch(/overflow(?:-y)?:\s*auto/);
});

it.each([
  ["linux", "lucide-terminal"],
  ["windows", "lucide-monitor"],
  [undefined, undefined],
])(
  "R10c only host IP uses the %s OS icon; all IPs retain full tooltips",
  (os, icon) => {
    const row = {
      host_ip: "255.255.255.255",
      src_ip: "192.0.2.123",
      dst_ip: "2001:db8:1234:5678:90ab:cdef:1234:5678",
      os_type: os,
    };
    const columns = ["host_ip", "src_ip", "dst_ip"];
    render(
      <ResultsTable
        rows={[row]}
        fields={columns.map((key) => ({ ...field, key, type: "IP" }))}
        columns={columns}
        sort={[]}
        onSort={() => {}}
        capabilities={[]}
        permissions={[]}
        reason="test"
        onInvestigate={() => {}}
      />,
      { wrapper },
    );
    const host = screen.getByRole("button", { name: row.host_ip });
    if (icon) expect(host.querySelector("svg")).toHaveClass(icon);
    else expect(host.querySelector("svg")).toBeNull();
    for (const value of [row.src_ip, row.dst_ip]) {
      const button = screen.getByRole("button", { name: value });
      expect(button.querySelector("svg")).toBeNull();
      expect(button).toHaveAttribute("title", value);
    }
  },
);
