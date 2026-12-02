import { beforeEach, expect, it, vi } from "vitest";
import { createClient } from "./api";

beforeEach(() => {
  sessionStorage.clear();
  localStorage.clear();
  vi.resetModules();
});

it("review P2-2 isolates tab sessions per user, survives reload, and never stores rows or IDs in localStorage", async () => {
  const store = await import("./data-search-sessions");
  const entry = {
    result: {
      id: "opaque-server-session",
      sources: [],
      status: "complete",
      partial: false,
      rows: [{ private: "not-persisted" }],
      basis: { fetched: 500, matched: 40, truncated: false },
      latencyMs: 1,
      time: { from: "from", to: "to" },
    },
    spec: { kind: "event" },
    page: 2,
    pageSize: 100,
    sort: [{ field: "pname", desc: true }],
  };
  store.saveSearchSessions(7, { tab1: entry });
  expect(store.loadSearchSessions(7).tab1.page).toBe(2);
  expect(store.loadSearchSessions(8)).toEqual({});
  expect(JSON.stringify(localStorage)).not.toContain("opaque-server-session");
  expect(JSON.stringify(sessionStorage)).not.toContain("not-persisted");
  vi.resetModules();
  const reloaded = await import("./data-search-sessions");
  expect(reloaded.loadSearchSessions(7).tab1.sort).toEqual(entry.sort);
  reloaded.clearSearchSessions();
  expect(reloaded.loadSearchSessions(7)).toEqual({});
  expect(JSON.stringify(sessionStorage)).not.toContain("opaque-server-session");
});

it("review P2-2 logout and authentication expiry clear sessionStorage", async () => {
  sessionStorage.setItem("secfabric-data-sessions:7", "private");
  const client = createClient({
    fetch: vi.fn(async () => Response.json({ success: true })),
    pathname: () => "/data-search",
    redirect: vi.fn(),
  });
  await client("/auth/logout", "POST");
  expect(sessionStorage.getItem("secfabric-data-sessions:7")).toBeNull();
  sessionStorage.setItem("secfabric-data-sessions:7", "private");
  const expired = createClient({
    fetch: vi.fn(async () =>
      Response.json({ code: "SF_UNAUTHENTICATED" }, { status: 401 }),
    ),
    pathname: () => "/data-search",
    redirect: vi.fn(),
  });
  await expect(expired("/auth/me")).rejects.toThrow();
  expect(sessionStorage.getItem("secfabric-data-sessions:7")).toBeNull();
});
