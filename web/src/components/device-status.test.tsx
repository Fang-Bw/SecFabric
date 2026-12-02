import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { afterEach, expect, it, vi } from "vitest";
import { DeviceStatus } from "./device-status";
import type { Device, PackageDetail } from "../lib/resources";
import i18n from "../lib/i18n";

afterEach(() => vi.unstubAllGlobals());
it("does not query with a cached package after package-read permission is removed", async () => {
  await i18n.changeLanguage("en");
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url) => {
    calls.push(String(url));
    return Response.json({ results: [] });
  }));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><DeviceStatus
    device={{id:1,enabled:true,packageName:"demo-firewall",packageVersion:"1.0.4"} as Device}
    pkg={{bindings:[{capability:"device.status.read"}]} as PackageDetail}
    canQuery={true} canReadPackage={false}
  /></QueryClientProvider>);
  expect(screen.getByText("Reading operational status requires package read and query permissions.")).toBeVisible();
  await waitFor(() => expect(client.isFetching()).toBe(0));
  expect(calls).toEqual([]);
});

it("shows the unsupported state when a package has no capability bindings", async () => {
  await i18n.changeLanguage("en");
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><DeviceStatus
    device={{id:2,enabled:true,packageName:"demo-hids",packageVersion:"1.0.3"} as Device}
    pkg={{bindings:null} as unknown as PackageDetail}
    canQuery={true} canReadPackage={true}
  /></QueryClientProvider>);
  expect(screen.getByText("This package does not provide device.status.read.")).toBeVisible();
});
