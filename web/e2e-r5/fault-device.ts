import { createServer } from "node:http";
import type { AddressInfo } from "node:net";

// Local device protocol fixture: apply succeeds, verification observes no rule;
// one variant additionally refuses compensation. No platform API is mocked.
export async function faultDevice(failRollback: boolean) {
  const server = createServer((request, response) => {
    response.setHeader("Content-Type", "application/json");
    const path = request.url ?? "";
    if (request.method === "DELETE" && failRollback) {
      response.writeHead(503);
      response.end(
        JSON.stringify({
          code: 503,
          message: "fixture compensation unavailable",
        }),
      );
      return;
    }
    let data: unknown = { applied: true };
    if (path.endsWith("/login")) data = { token: "fake-e2e-device-session" };
    else if (path.endsWith("/system/info"))
      data = { version: "1.0.0-fixture", hostname: "fault-fixture" };
    else if (request.method === "GET")
      data = {
        exists: false,
        ip: decodeURIComponent(path.split("/").at(-1)!),
        expireAt: "",
        comment: "",
      };
    response.end(JSON.stringify({ code: 0, message: "", data }));
  });
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  return {
    url: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
    close: () =>
      new Promise<void>((resolve, reject) => {
        server.close((error) => (error ? reject(error) : resolve()));
        server.closeAllConnections();
      }),
  };
}
