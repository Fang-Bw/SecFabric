// Run from the repository root after `make build` and `npm ci` in web/.
// Owns a temporary demo --vendors instance; no existing service is contacted.
import assert from 'node:assert/strict';
import { randomInt } from 'node:crypto';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { access, mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const { chromium, expect } = createRequire(resolve('web/package.json'))('@playwright/test');
const evidence = resolve('.cache/r27b/demo-pages');
const deniedPorts = new Set([8080, 8081, 8082, 8083, 18780]);
async function randomPort() {
  // Stay outside the OS ephemeral range used by the many vendor mock listeners.
  const port = randomInt(20000, 40000);
  const server = createServer();
  server.listen(port, '127.0.0.1');
  try { await once(server, 'listening'); } catch (error) {
    if (error.code === 'EADDRINUSE') return randomPort();
    throw error;
  }
  await new Promise((done, reject) => server.close(error => error ? reject(error) : done()));
  return port;
}
function localURL(value) {
  const url = new URL(value);
  assert.equal(url.protocol, 'http:');
  assert.equal(url.hostname, '127.0.0.1');
  assert.ok(Number(url.port) > 1024 && !deniedPorts.has(Number(url.port)));
  return url;
}
async function allItems(api, path) {
  const items = [];
  for (let page = 1; ; page++) {
    const result = await api('GET', `${path}?page=${page}&pageSize=17`);
    items.push(...result.items);
    if (items.length >= result.total) { assert.equal(items.length, result.total); return items; }
    assert.ok(result.items.length > 0);
  }
}
async function stop(child, closed) {
  if (child.exitCode !== null || child.signalCode !== null) return;
  child.kill('SIGTERM');
  const force = setTimeout(() => child.kill('SIGKILL'), 5000);
  try { await closed; } finally { clearTimeout(force); }
}

await access(resolve('bin/secfabric'));
await mkdir(evidence, { recursive: true });
const work = await mkdtemp(join(tmpdir(), 'secfabric-r27b-demo-'));
const port = await randomPort();
const origin = `http://127.0.0.1:${port}`;
const config = join(work, 'config.yaml');
await writeFile(config, `Name: r27b-demo-pages\nHost: 127.0.0.1\nPort: ${port}\nDataDir: ${JSON.stringify(work)}\nCatalog:\n  AutoInstallBuiltin: false\nMetadata:\n  Dialect: sqlite\n  DSN: ""\nSecurity:\n  CookieSecure: false\nLog:\n  Level: error\n`);
const child = spawn(resolve('bin/secfabric'), ['demo', '--vendors', '--config', config], {
  env: { ...process.env, SF_META_DSN: '', SF_BOOTSTRAP_ADMIN_PASSWORD: 'fake-r27b-bootstrap-password' },
  stdio: ['ignore', 'pipe', 'pipe'],
});
const closed = new Promise(done => child.once('close', done));
let startupError;
child.once('error', error => { startupError = error; });
const interrupt = () => child.kill('SIGTERM');
process.on('SIGTERM', interrupt);
process.on('SIGINT', interrupt);
let diagnostics = '';
for (const stream of [child.stdout, child.stderr]) stream.on('data', chunk => { diagnostics = (diagnostics + chunk).slice(-16384); });
let browser;
const summary = [];
try {
  let ready = false;
  for (let attempt = 0; attempt < 240; attempt++) {
    if (startupError) throw startupError;
    if (child.exitCode !== null) throw new Error(`Demo exited with ${child.exitCode}`);
    try { ready = (await fetch(origin + '/readyz', { signal: AbortSignal.timeout(1000) })).ok; } catch { /* Starting. */ }
    if (ready) break;
    await delay(500);
  }
  assert.ok(ready, 'Owned demo must become ready');
  browser = await chromium.launch({ headless: true });
  const context = await browser.newContext({ baseURL: origin, viewport: { width: 1440, height: 1100 } });
  const api = async (method, path, data) => {
    const response = await context.request.fetch('/api/v1' + path, { method, data, maxRedirects: 0 });
    assert.ok(response.ok(), `${method} ${path}: ${await response.text()}`);
    return response.json();
  };
  await api('POST', '/auth/login', { username: 'admin', password: 'fake-r27b-bootstrap-password' });
  await api('POST', '/auth/change-password', { currentPassword: 'fake-r27b-bootstrap-password', newPassword: 'fake-r27b-changed-password' });
  const devices = await allItems(api, '/devices');
  const allowed = new Set([origin]);
  const failures = [];
  await context.route('**/*', route => {
    const requestOrigin = new URL(route.request().url()).origin;
    if (allowed.has(requestOrigin)) return route.continue();
    failures.push(`Unexpected origin: ${requestOrigin}`);
    return route.abort();
  });
  await context.addInitScript(() => { globalThis.localStorage.setItem('secfabric-language', 'en'); globalThis.localStorage.setItem('secfabric-theme', 'light'); });
  const page = await context.newPage();
  page.on('pageerror', error => failures.push(error.message));
  const packages = ['servicenow-itsm', 'jira-cloud-v3', 'jira-dc-v2', 'glpi-v11', 'blueking-itsm'];
  for (const [index, name] of packages.entries()) {
    const device = devices.find(device => device.packageName === name);
    assert.ok(device, `${name} demo device missing`);
    const mockOrigin = localURL(device.config.base_url).origin;
    allowed.add(mockOrigin);
    const title = `R27b ${name} <script>title()</script>`;
    const comment = `Follow-up ${name} <script>comment()</script>`;
    const rule = await api('POST', '/dispatch-rules', {
      name: `R27b ${name}`, enabled: true, type: 'event', kind: 'alert',
      filter: { field: 'host_name', op: 'eq', value: name }, target: { deviceIds: [device.id] }, cmdb: {},
      ticketType: name === 'blueking-itsm' ? 'service_request' : 'incident',
      template: { title, description: '${alert_name}', priority: 'p2', priorityMap: {}, assignmentGroup: '', category: '', assignee: '' },
      dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 10, suppressionSeconds: 0, continueMatching: false,
    });
    const dispatch = async (suffix, alert) => {
      const result = await api('POST', '/dispatches', { kind: 'alert', event: { host_name: name, host_ip: `192.0.2.${index + 10}`, alert_name: alert }, reason: 'R27b isolated demo acceptance', idempotencyKey: `r27b-${name}-${suffix}` });
      assert.equal(result.matches.length, 1);
      return result.matches[0];
    };
    const created = await dispatch('create', 'Original evidence <script>description()</script>');
    assert.equal(created.result, 'created', JSON.stringify(created));
    assert.equal(localURL(created.ticketUrl).origin, mockOrigin);
    let expectedLog = comment;
    if (name === 'blueking-itsm') {
      const rolled = await api('POST', `/changes/${created.changeId}/rollback`, { reason: 'R27b withdraw demo ticket' });
      assert.equal(rolled.status, 'rolled_back');
      expectedLog = 'WITHDRAW';
    } else {
      const appended = await dispatch('comment', comment);
      assert.equal(appended.result, 'commented', JSON.stringify(appended));
      assert.equal(appended.ticketId, created.ticketId);
    }
    const anonymous = await fetch(created.ticketUrl, { redirect: 'error' });
    assert.equal(anonymous.status, 200);
    assert.match(anonymous.headers.get('content-type'), /text\/html/);
    const html = await anonymous.text();
    assert.ok(!html.includes('<script>'));
    assert.ok(html.includes('&lt;script&gt;title()&lt;/script&gt;'));
    await page.goto('/dispatch-records');
    await page.getByRole('combobox', { name: 'Rule', exact: true }).selectOption(String(rule.id));
    const link = page.locator(`a[href="${created.ticketUrl}"]`).first();
    await expect(link).toBeVisible();
    await page.screenshot({ path: join(evidence, `${index + 1}-${name}-records.png`), fullPage: true });
    const popupPromise = context.waitForEvent('page');
    await link.click();
    const ticket = await popupPromise;
    await ticket.waitForLoadState('domcontentloaded');
    await expect(ticket.getByRole('heading', { level: 1 })).toHaveText(title);
    await expect(ticket.locator('main')).toContainText(expectedLog);
    await expect(ticket.locator('header')).toContainText('secfabric 演示 mock，非真实 ITSM');
    assert.equal(await ticket.locator('script, link, iframe, form').count(), 0);
    assert.equal(await ticket.evaluate(() => globalThis.document.documentElement.scrollWidth <= globalThis.innerWidth), true);
    await ticket.screenshot({ path: join(evidence, `${index + 1}-${name}-ticket.png`), fullPage: true });
    if (name === 'servicenow-itsm') {
      await ticket.emulateMedia({ colorScheme: 'dark' });
      await ticket.setViewportSize({ width: 390, height: 844 });
      assert.equal(await ticket.evaluate(() => globalThis.document.documentElement.scrollWidth <= globalThis.innerWidth), true);
      await ticket.screenshot({ path: join(evidence, 'servicenow-mobile-dark.png'), fullPage: true });
    }
    await ticket.close();
    summary.push({ package: name, ticketNumber: created.ticketNumber, ticketUrl: created.ticketUrl, status: anonymous.status, log: name === 'blueking-itsm' ? 'withdraw operation' : 'dispatch comment' });
    console.log(`PASS ${name}: dispatch link, anonymous HTML, ${summary.at(-1).log}, Chromium screenshot`);
  }
  assert.deepEqual(failures, []);
  await writeFile(join(evidence, 'summary.json'), JSON.stringify(summary, null, 2) + '\n');
} catch (error) {
  await writeFile(join(evidence, 'failure.txt'), String(error) + '\n');
  throw error;
} finally {
  await browser?.close();
  await stop(child, closed);
  process.off('SIGTERM', interrupt);
  process.off('SIGINT', interrupt);
  await writeFile(join(evidence, 'demo.log'), diagnostics);
  await rm(work, { recursive: true, force: true });
}
