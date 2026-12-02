import { storyFleet, storyBlockers } from '../e2e-support/catalog-fleet';
import { test, expect, type Page } from '@playwright/test';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { post, launchRow, preview, submit, approve, rollback } from '../e2e-support/response-flow';

type DataRow = Record<string, unknown> & { source_device_id: number; source_vendor: string; host_ip?: string };
type Search = { id: string; rows: DataRow[] };
type Change = { id: number; risk: string; status: string; expireAt: string | null; requesterUserId: number; approvals: { approverId: number; decision: string }[]; input: Record<string, unknown>; plan: { irreversible?: Record<string, string>; rollbackSteps: unknown[] }[]; targets: { deviceId: number; verified: boolean; steps: { phase: string; status: string }[] }[] };
type Query = { summary: { ok: number; failed: number }; results: { status: string; data?: { items: unknown[] } }[] };
const directory = resolve('../.cache/r13b/screenshots');
const packages = ['hillstone-waf-v5-5-r12', 'dbappsecurity-mingyu-waf', 'nsfocus-waf-v6-0-7', 'f5-awaf', 'qingteng-hids-v3-4', 'qingteng-hids-v5'];

async function search(page: Page, kind: string, expression: string, subtype = '', unionAgent = ''): Promise<Search> {
  await page.goto('/data-search');
  await page.getByRole('button', { name: 'New query', exact: true }).click();
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption(kind);
  if (subtype) await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption(subtype);
  await page.getByRole('textbox', { name: 'Search expression', exact: true }).fill(expression);
  if (unionAgent) {
    await page.getByRole('button', { name: 'Add filter', exact: true }).click();
    const dialog = page.getByRole('dialog');
    await dialog.getByRole('textbox', { name: 'Search fields', exact: true }).fill('host_ip');
    await dialog.getByRole('option', { name: /^host_ip/ }).click();
    await dialog.getByRole('combobox', { name: 'Operator', exact: true }).selectOption('eq');
    await dialog.getByRole('textbox', { name: 'Value', exact: true }).fill('192.0.2.41');
    await dialog.getByRole('button', { name: 'Add to group', exact: true }).click();
    await dialog.getByRole('combobox', { name: 'Group logic', exact: true }).selectOption('or');
    await dialog.getByRole('textbox', { name: 'Search fields', exact: true }).fill('x-qingteng.agent_id');
    await dialog.getByRole('option', { name: /^x-qingteng\.agent_id/ }).click();
    await dialog.getByRole('combobox', { name: 'Operator', exact: true }).selectOption('eq');
    await dialog.getByRole('textbox', { name: 'Value', exact: true }).fill(unionAgent);
    await dialog.getByRole('button', { name: 'Confirm', exact: true }).click();
  }
  const pending = page.waitForResponse(response => response.url().endsWith('/data/searches') && response.request().method() === 'POST');
  await page.getByRole('button', { name: 'Search', exact: true }).click();
  const response = await pending;
  expect(response.ok(), await response.text()).toBe(true);
  await expect(page.locator('.ds-table tbody tr').first()).toBeVisible();
  return response.json() as Promise<Search>;
}

function initializeLanguage(page: Page, errors: string[]) {
  page.on('pageerror', error => errors.push(error.message));
  return page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en');
    localStorage.setItem('secfabric-theme', 'light');
  });
}

test('R13b native WAF and HIDS catalog, factual searches and governed incident response', async ({ page, browser }) => {
  const errors: string[] = [], shots: string[] = [], evidence: unknown[] = [];
  await mkdir(directory, { recursive: true });
  await initializeLanguage(page, errors);
  const capture = async (name: string, target = page) => {
    await expect(target.locator('.loading')).toHaveCount(0);
    expect(errors).toEqual([]);
    expect(await target.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    const original = target.viewportSize()!;
    const height = await target.evaluate(() => Math.ceil(document.documentElement.scrollHeight));
    expect(height).toBeLessThan(10000);
    try {
      await target.setViewportSize({ width: original.width, height: Math.max(original.height, height) });
      await target.evaluate(() => {
        if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
        scrollTo({ top: 0, behavior: 'instant' });
      });
      await expect.poll(() => target.evaluate(() => scrollY)).toBe(0);
      await target.evaluate(() => new Promise<void>(done => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
      expect((await target.locator('.topbar').boundingBox())?.y).toBe(0);
      expect((await target.locator('.sidebar').boundingBox())?.y).toBe(0);
      await target.screenshot({ path: resolve(directory, name + '.png'), fullPage: false, animations: 'disabled' });
      shots.push(name + '.png');
    } finally {
      await target.setViewportSize(original);
    }
  };
  await post(page.request, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await post(page.request, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r13b-changed-password' });
  const reviewContext = await browser.newContext({ baseURL: `http://127.0.0.1:${process.env.SF_E2E_PORT}`, viewport: { width: 1440, height: 1000 } });
  try {
    await page.goto('/packages?tab=catalog');
    for (const name of packages) {
      const filtered = page.waitForResponse(response => {
        const address = new URL(response.url());
        return address.pathname === '/api/v1/catalog' && address.searchParams.get('keyword') === name;
      });
      await page.getByLabel('Search catalog', { exact: true }).fill(name);
      const response = await filtered;
      expect(response.ok(), await response.text()).toBe(true);
      const entries = await response.json() as { items: { name: string; vendor: { title: { en: string } }; product: { title: { en: string } }; productVersions: string; verification: string; deviceVersions?: string[] }[] };
      expect(entries.items.map(entry => entry.name)).toEqual([name]);
      await expect(page.locator('.catalog-card')).toHaveCount(1);
      const title = page.locator('.catalog-card').getByRole('heading', { level: 2 });
      await expect(page.locator('.catalog-card')).toContainText(entries.items[0].vendor.title.en);
      await expect(title).toContainText(entries.items[0].product.title.en);
      if (entries.items[0].productVersions !== '*') await expect(title).toContainText(entries.items[0].productVersions);
      await expect(page.locator('.catalog-card')).not.toContainText('需求清单');
      if (name === 'qingteng-hids-v3-4') await expect(page.locator('.catalog-card')).toContainText('Device verified: 3.4.1.58');
      if (name === 'qingteng-hids-v5') {
        // Live evidence is bound to executable definitions; older reports cannot verify a later package.
        const entry = entries.items[0];
        if (entry.verification === 'device') {
          expect(entry.deviceVersions?.length).toBeGreaterThan(0);
          await expect(page.locator('.catalog-card')).toContainText(`Device verified: ${entry.deviceVersions!.join(', ')}`);
        } else {
          expect(entry.verification).toBe('vendor-docs');
          await expect(page.locator('.catalog-card')).toContainText('Verification: Vendor documentation');
          await expect(page.locator('.catalog-card')).not.toContainText('Device verified:');
        }
      }
      await capture('catalog-' + name);
    }
    const vendors = await storyFleet(page.request);
    const hids5 = vendors.find(device => device.packageName === 'qingteng-hids-v5')!;
    const hids34 = vendors.find(device => device.packageName === 'qingteng-hids-v3-4')!;
    expect(hids5).toBeTruthy();
    expect(hids34).toBeTruthy();
    const newDevices = vendors.filter(device => packages.includes(device.packageName));
    expect(newDevices.map(device => device.packageName).sort()).toEqual([...packages].sort());
    for (const device of newDevices) {
      const address = new URL(device.config.base_url);
      expect(address.hostname).toBe('127.0.0.1');
      expect(['8080', '8081', '8082']).not.toContain(address.port);
      expect((await post<{ success: boolean }>(page.request, '/devices/' + device.id + '/probe', {})).success).toBe(true);
    }
    const alerts = await search(page, 'alert', 'host_ip=192.0.2.41');
    expect(alerts.rows.some(row => row.source_device_id === hids5.id && row.host_ip === '192.0.2.41')).toBe(true);
    expect(alerts.rows.some(row => row.source_vendor === 'demo' && row.host_ip === '192.0.2.41')).toBe(true);
    evidence.push({ query: 'qingteng and demo alerts for the same host', result: alerts });
    await capture('01-alerts-qingteng-and-demo');
    const assets = await search(page, 'asset', 'host_ip=192.0.2.41', 'host');
    const qingtengAsset = assets.rows.find(row => row.source_device_id === hids5.id);
    expect(qingtengAsset?.['x-qingteng.agent_id']).toBe('agent-neutral-01');
    evidence.push({ query: 'asset resolves actual agent ID', result: assets });
    await page.getByRole('combobox', { name: 'Available fields', exact: true }).selectOption('all');
    await page.getByRole('textbox', { name: 'Search fields', exact: true }).fill('x-qingteng.agent_id');
    await page.getByRole('checkbox', { name: /^x-qingteng\.agent_id/ }).check();
    const moveAgent = page.getByRole('button', { name: 'Move x-qingteng.agent_id up', exact: true });
    while (await moveAgent.isEnabled()) await moveAgent.click();
    await page.getByRole('button', { name: 'Move x-qingteng.agent_id down', exact: true }).click();
    await page.getByRole('textbox', { name: 'Search fields', exact: true }).fill('');
    await expect(page.locator('.ds-table').getByRole('cell', { name: 'agent-neutral-01', exact: true }).first()).toBeVisible();
    await capture('02-asset-agent-correlation');
    const agent = String(qingtengAsset!['x-qingteng.agent_id']);
    const baseline = await search(page, 'baseline', 'x-qingteng.agent_id=' + agent);
    const vendorBaseline = baseline.rows.filter(row => row.source_device_id === hids5.id);
    expect(vendorBaseline.length).toBeGreaterThan(0);
    for (const row of vendorBaseline) {
      expect(row['x-qingteng.agent_id']).toBe(agent);
      expect(row.host_ip).toBeUndefined();
    }
    evidence.push({ query: 'baseline by evidenced agent ID, no invented host IP', result: baseline });
    await capture('03-baseline-agent-only');
    const combined = await search(page, 'baseline', '', '', agent);
    expect(combined.rows.some(row => row.source_device_id === hids5.id && row.host_ip === undefined)).toBe(true);
    expect(combined.rows.some(row => row.source_vendor === 'demo' && row.host_ip === '192.0.2.41')).toBe(true);
    evidence.push({ query: 'demo host baseline and qingteng agent baseline', result: combined });
    await capture('04-baseline-qingteng-and-demo');
    const available = await (await page.request.get('/api/v1/changes/capabilities')).json() as { items: { id: string; devices: string[] }[] };
    const blockDefinition = available.items.find(capability => capability.id === 'network.block_ip')!;
    const blockers = vendors.filter(device => blockDefinition.devices.includes(device.name));
    expect(blockers.map(device => device.packageName).sort()).toEqual(storyBlockers(vendors).map(device => device.packageName).sort());
    for (const name of ['dbappsecurity-mingyu-waf', 'nsfocus-waf-v6-0-7', 'f5-awaf']) expect(blockers.some(device => device.packageName === name)).toBe(true);
    expect(blockers.some(device => device.packageName === 'hillstone-waf-v5-5-r12')).toBe(false);
    const queryBlocklist = async (count: number) => {
      const result = await post<Query>(page.request, '/query/capability', { capability: 'blocklist.read', selector: { deviceIds: blockers.map(device => device.id) }, input: { target: '203.0.113.66' } });
      expect(result.summary.ok).toBe(blockers.length);
      expect(result.summary.failed).toBe(0);
      for (const row of result.results) {
        expect(row.status).toBe('ok');
        expect(row.data?.items).toHaveLength(count);
      }
      evidence.push({ phase: 'blocklist', count, result });
    };
    await queryBlocklist(0);
    const reviewer = await post<{ user: { id: number } }>(page.request, '/users', { username: 'r13b.reviewer', displayName: 'Independent R13b reviewer', password: 'fake-r13b-reviewer-password' });
    const roles = await (await page.request.get('/api/v1/roles')).json() as { items: { id: number; name: string }[] };
    await post(page.request, '/users/' + reviewer.user.id + '/bindings', { roleId: roles.items.find(role => role.name === 'admin')!.id });
    const review = await reviewContext.newPage();
    await initializeLanguage(review, errors);
    await post(review.request, '/auth/login', { username: 'r13b.reviewer', password: 'fake-r13b-reviewer-password' });
    await post(review.request, '/auth/change-password', { currentPassword: 'fake-r13b-reviewer-password', newPassword: 'fake-r13b-reviewer-changed' });
    const settings = await (await page.request.get('/api/v1/settings/guardrails')).json();
    expect((await page.request.put('/api/v1/settings/guardrails', { data: { ...settings, batchThreshold: 2 } })).ok()).toBe(true);
    await launchRow(page, 'alert', 'c2', '203.0.113.66', 'Block IP · 203.0.113.66');
    await preview(page, blockers.map(device => device.name));
    await capture('05-fifteen-vendor-block-plan');
    const blocked = await submit(page);
    await expect(page.locator('.page-header')).toContainText('Awaiting approval');
    await approve(review, blocked);
    await expect(review.locator('.page-header')).toContainText('Succeeded');
    const applied = await (await review.request.get('/api/v1/changes/' + blocked)).json() as Change;
    expect(applied.requesterUserId).not.toBe(reviewer.user.id);
    expect(applied.approvals).toEqual([expect.objectContaining({ approverId: reviewer.user.id, decision: 'approve' })]);
    expect(applied.targets.map(target => target.deviceId).sort((a, b) => a - b)).toEqual(blockers.map(device => device.id).sort((a, b) => a - b));
    expect(applied.targets.every(target => target.verified && target.steps.some(step => step.phase === 'apply' && step.status === 'succeeded'))).toBe(true);
    evidence.push(applied);
    await queryBlocklist(1);
    await capture('06-fifteen-vendor-verified', review);
    await rollback(review, blocked);
    await expect(review.locator('.page-header')).toContainText('Rolled back');
    await queryBlocklist(0);
    await capture('07-fifteen-vendor-rolled-back', review);
    await page.goto('/devices/' + hids34.id);
    await page.getByRole('tab', { name: 'Capabilities and data support', exact: true }).click();
    await expect(page.getByText('Reversible', { exact: true })).toHaveCount(2);
    await capture('08-hids34-reversible-support');
    for (const [capability, action, mode, sequence] of [
      ['host.isolate', 'Isolate host · lab-node-01', true, '09'],
      ['host.release', 'Release host · lab-node-01', false, '11'],
    ] as const) {
      await launchRow(page, 'asset', 'host', 'host_ip=192.0.2.41', action);
      await page.getByRole('button', { name: 'Next', exact: true }).click();
      await page.getByRole('checkbox', { name: 'Select ' + hids34.name, exact: true }).check();
      await page.getByRole('button', { name: 'Next', exact: true }).click();
      await page.getByLabel('Host', { exact: true }).fill('192.0.2.41');
      if (mode) await page.getByLabel('Mode', { exact: true }).fill('network');
      if (mode) await page.getByLabel('Time to live', { exact: true }).fill('1h');
      else await expect(page.getByLabel('Time to live', { exact: true })).toHaveCount(0);
      await page.getByRole('textbox', { name: 'Reason', exact: true }).fill('Verify and restore synthetic host isolation state');
      await page.getByText('Allow private targets', { exact: true }).click();
      await page.getByRole('button', { name: 'Next', exact: true }).click();
      await expect(page.getByText('Guardrails passed', { exact: true })).toBeVisible();
      await expect(page.getByText('Irreversible', { exact: true })).toHaveCount(0);
      await capture(sequence + '-' + capability.replace('.', '-') + '-plan');
      const id = await submit(page);
      await expect(page.locator('.page-header')).toContainText('Succeeded');
      const accepted = await (await page.request.get('/api/v1/changes/' + id)).json() as Change;
      expect(accepted.approvals).toEqual([]);
      expect(accepted.risk).toBe('L1');
      expect(accepted.targets).toHaveLength(1);
      expect(accepted.targets[0].deviceId).toBe(hids34.id);
      expect(accepted.targets[0].verified).toBe(true);
      expect(accepted.plan[0].irreversible).toBeFalsy();
      expect(accepted.plan[0].rollbackSteps.length).toBeGreaterThan(0);
      await expect(page.getByRole('button', { name: 'Roll back', exact: true })).toBeVisible();
      evidence.push({ interpretation: 'read-back verified; persisted rollback available', capability, result: accepted });
      await capture(String(Number(sequence) + 1).padStart(2, '0') + '-' + capability.replace('.', '-') + '-verified');
      await rollback(page, id);
      await expect(page.locator('.page-header')).toContainText('Rolled back');
    }
  } finally {
    await reviewContext.close();
    await writeFile(resolve(directory, 'manifest.json'), JSON.stringify({ shots, errors, evidence }, null, 2) + '\n');
  }
});
