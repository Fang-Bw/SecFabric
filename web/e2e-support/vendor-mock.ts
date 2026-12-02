import { expect } from "@playwright/test";
import { spawn, type ChildProcess } from "node:child_process";
import { resolve } from "node:path";

export type MockProcess = { process: ChildProcess; exited: Promise<void>; id: string; url: string; credential: string; diagnostics: string };

export async function startMock(id: string, live: MockProcess[]): Promise<MockProcess> {
  const child = spawn(resolve(process.env.SF_E2E_BINARY || "../bin/secfabric"), ["mock", id, "--listen", "127.0.0.1:0", "--seed", "42"], { stdio: ["ignore", "pipe", "pipe"] });
  const mock: MockProcess = { process: child, exited: new Promise<void>((done) => child.once("close", () => done())), id, url: "", credential: "", diagnostics: "" };
  live.push(mock);
  await new Promise<void>((done, reject) => {
    const output = { stdout: "", stderr: "" };
    const failure = (reason: string) => new Error(`Mock ${id}: ${reason}\n${mock.diagnostics}`);
    const timer = setTimeout(() => reject(failure("did not become ready")), 15_000);
    child.once("error", (error) => { clearTimeout(timer); reject(failure(error.message)); });
    child.once("exit", (code) => { clearTimeout(timer); if (!mock.url) reject(failure(`exited before readiness: ${code}`)); });
    const consume = (stream: keyof typeof output, chunk: Buffer) => {
      output[stream] += chunk.toString();
      const combined = `stdout:\n${output.stdout}\nstderr:\n${output.stderr}`;
      const url = combined.match(/Mock [^\n]+: (http:\/\/127\.0\.0\.1:\d+)\r?\n/)?.[1];
      const credential = combined.match(/Credential \(shown once\): ([^\s]+)\r?\n/)?.[1];
      let safe = combined.replace(/Credential \(shown once\):[^\r\n]*/g, "Credential (shown once): [REDACTED]");
      if (credential) safe = safe.replaceAll(credential, "[REDACTED]");
      mock.diagnostics = safe.slice(-4096);
      if (url && credential) { mock.url = url; mock.credential = credential; clearTimeout(timer); done(); }
    };
    child.stdout?.on("data", (chunk: Buffer) => consume("stdout", chunk));
    child.stderr?.on("data", (chunk: Buffer) => consume("stderr", chunk));
  });
  expect([8080, 8081, 8082, 8083]).not.toContain(Number(new URL(mock.url).port));
  return mock;
}
export async function stopMock(mock: MockProcess): Promise<void> {
  if (mock.process.exitCode !== null || mock.process.signalCode !== null) return;
  mock.process.kill("SIGTERM");
  const force = setTimeout(() => mock.process.kill("SIGKILL"), 5_000);
  await mock.exited;
  clearTimeout(force);
}
