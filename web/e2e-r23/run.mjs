import { createServer } from 'node:net';
import { spawn } from 'node:child_process';

async function freePort() {
  const server = createServer();
  await new Promise((resolve, reject) => { server.once('error', reject); server.listen(0, '127.0.0.1', resolve); });
  const port = server.address().port;
  await new Promise((resolve, reject) => server.close(error => error ? reject(error) : resolve()));
  return [8080, 8081, 8082, 8083].includes(port) ? freePort() : port;
}
const port = await freePort();
const child = spawn(process.execPath, ['node_modules/@playwright/test/cli.js', 'test', '--config', 'playwright.r23.config.ts', '--project=chromium', ...process.argv.slice(2)], {
  stdio: 'inherit', env: { ...process.env, SF_E2E_PORT: String(port) },
});
for (const signal of ['SIGINT', 'SIGTERM']) process.on(signal, () => child.kill(signal));
child.once('error', error => { console.error(error.message); process.exitCode = 1; });
child.once('exit', code => { process.exitCode = code ?? 1; });
