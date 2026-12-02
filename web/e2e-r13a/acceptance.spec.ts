import { storyFleet, storyBlockers, labelStory } from '../e2e-support/catalog-fleet';
import { test, expect } from '@playwright/test';
import type { Page } from '@playwright/test';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { post, launchRow, submit, rollback } from '../e2e-support/response-flow';
import { expectRepeatedVendorBlock, type VendorChange as Change } from '../e2e-support/vendor-idempotence';

type Query = { summary: { ok: number; failed: number }; results: { deviceId: number; status: string; data?: { items: unknown[] } }[] };
const directory = resolve('../.cache/r13a/screenshots');

test('R13a navigation, native catalog and fifteen-device C2 response', async ({ page }) => {
  const errors: string[] = [], shots: string[] = [];
  const evidence: unknown[] = [];
  await mkdir(directory, { recursive: true });
  page.on('pageerror', error => errors.push(error.message));
  await page.addInitScript(() => {
    if (!localStorage.getItem('secfabric-language')) localStorage.setItem('secfabric-language', 'en');
    localStorage.setItem('secfabric-theme', 'light');
  });
  const capture = async (name: string) => {
    await expect(page.locator('.loading')).toHaveCount(0);
    expect(errors).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    await page.screenshot({ path: resolve(directory, name + '.png'), fullPage: !['00-command-order', '00-navigation-mobile'].includes(name), animations: 'disabled' });
    shots.push(name + '.png');
  };
  await post(page.request, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await post(page.request, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r13a-changed-password' });
  await page.goto('/packages?tab=catalog');
  const nav = page.getByRole('navigation', { name: 'Main navigation' });
  await expect(nav.getByRole('button')).toHaveText(['Data queries', 'Response control', 'Device management', 'System']);
  await expect(nav.getByRole('link').first()).toHaveText('Overview');
  await capture('00-navigation-desktop');
  await page.keyboard.press('Control+k');
  const pages = page.getByRole('group', { name: 'Pages', exact: true }).getByRole('option');
  await expect(pages).toHaveText(['Overview', 'Data search', 'Query', 'Response', 'Changes and approvals', 'Dispatch rules', 'Dispatch records', 'Protection policies', 'Devices', 'Packages', 'Users and roles', 'Open API', 'Audit', 'System settings', 'Profile']);
  await capture('00-command-order');
  await page.keyboard.press('Escape');
  const names = ['hillstone-fw-v5-5-r4', 'hillstone-fw-v5-5-r6', 'hillstone-fw-v5-5-r10', 'dptech-fw-v4-6-10', 'sangfor-af-v8-0-35r1', 'sangfor-af-v8-0-45', 'sangfor-af-v8-0-95'];
  for (const name of names) {
    await page.getByLabel('Search catalog', { exact: true }).fill(name);
    await expect(page.locator('.catalog-card')).toHaveCount(1);
    await expect(page.locator('.catalog-card')).not.toContainText('需求清单');
    await capture('catalog-' + name);
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByRole('button', { name: 'Open navigation', exact: true }).click();
  await expect(nav.getByRole('button')).toHaveText(['Data queries', 'Response control', 'Device management', 'System']);
  await capture('00-navigation-mobile');
  await nav.getByRole('link', { name: 'Overview', exact: true }).click();
  await page.setViewportSize({ width: 1440, height: 1000 });
  const vendors = await storyFleet(page.request);
  const blockers = storyBlockers(vendors);
  const story = await labelStory(page.request, vendors, 'r13a');
  const f5DeviceId = vendors.find(device => device.packageName === 'f5-awaf')!.id;
  const queryIDs = blockers.map(device => device.id);
  const query = async (count: number) => {
    const result = await post<Query>(page.request, '/query/capability', { capability: 'blocklist.read', selector: { deviceIds: queryIDs }, input: { target: '203.0.113.66' } });
    expect(result.summary.ok).toBe(blockers.length);
    expect(result.summary.failed).toBe(0);
    for (const row of result.results.filter(row => row.status === 'ok')) expect(row.data?.items).toHaveLength(count);
    evidence.push(result);
    return result.results.filter(row => row.status === 'ok').map(row => ({ deviceId: row.deviceId, items: row.data?.items })).sort((a, b) => a.deviceId - b.deviceId);
  };
  await query(0);
  await page.goto('/data-search');
  await page.getByRole('button', { name: 'New query', exact: true }).click();
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('alert');
  await expect(page.getByRole('combobox', { name: 'Subtype', exact: true })).toHaveValue('');
  await capture('01-all-subtypes');
  await launchRow(page, 'alert', 'c2', '203.0.113.66', 'Block IP · 203.0.113.66');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  const required = page.getByText('Select at least one available device to continue.', { exact: true });
  await expect(required).toHaveCount(0);
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(required).toBeVisible();
  await capture('02-empty-attempt');
  await page.getByPlaceholder('Label key').fill(story.key);
  await page.getByPlaceholder('Label value').fill(story.value);
  await page.getByRole('button', { name: 'Add label', exact: true }).click();
  await page.getByRole('button', { name: 'Select all matching', exact: true }).click();
  await expect(page.getByText(`${blockers.length} device(s) selected`, { exact: true })).toBeVisible();
  await expect(required).toHaveCount(0);
  await capture('03-selected-no-error');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await page.getByRole('textbox', { name: 'Reason', exact: true }).fill('Contain the active C2 story');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(page.getByText('Guardrails passed', { exact: true })).toBeVisible();
  await capture('04-story-plan');
  const id = await submit(page);
  await expect(page.locator('.page-header')).toContainText('Succeeded');
  const applied = await (await page.request.get('/api/v1/changes/' + id)).json() as Change;
  expect(applied.targets.map(target => target.deviceId).sort((a, b) => a - b)).toEqual([...queryIDs].sort((a, b) => a - b));
  for (const target of applied.targets) {
    expect(target.verified).toBe(true);
    const writes = target.steps.filter(step => step.phase === 'apply');
    expect(writes.length).toBeGreaterThan(0);
    expect(writes.every(step => step.status === 'succeeded')).toBe(true);
  }
  evidence.push(applied);
  const blockedRecords = await query(1);
  await capture('05-twelve-writes-verified');
  // A separate request exercises device-level idempotence after the first write.
  const repeated = await post<Change>(page.request, '/changes', { capability: 'network.block_ip', selector: { deviceIds: queryIDs }, input: { ip: '203.0.113.66' }, reason: 'Repeat containment to inspect skip reasons', ttl: '1h', idempotencyKey: 'fake-r13a-repeat' });
  expect(repeated.id).not.toBe(id);
  await page.goto('/changes/' + repeated.id);
  await expect(page.getByText(`${blockers.length - 1} device(s) skipped because the target was already blocked.`, { exact: true })).toBeVisible();
  await expect(page.getByRole('table', { name: 'Device summary' }).getByText('The target is already blocked; the write was skipped.', { exact: true })).toHaveCount(blockers.length - 1);
  const repeatedResult = await (await page.request.get('/api/v1/changes/' + repeated.id)).json() as Change;
  expectRepeatedVendorBlock(repeatedResult, f5DeviceId, queryIDs);
  expect(await query(1)).toEqual(blockedRecords);
  evidence.push(repeatedResult);
  await capture('06-skipped-reasons-en');
  await setLanguage(page, 'zh-CN');
  await expect(page.getByText(`${blockers.length - 1} 台设备因目标已存在于封禁列表而跳过。`, { exact: true })).toBeVisible();
  await capture('07-skipped-reasons-zh');
  await setLanguage(page, 'en');
  await rollback(page, repeated.id);
  expect(await query(1)).toEqual(blockedRecords);
  await page.goto('/changes/' + id);
  await rollback(page, id);
  await expect(page.locator('.page-header')).toContainText('Rolled back');
  await query(0);
  await capture('08-story-removed');
  await writeFile(resolve(directory, 'manifest.json'), JSON.stringify({ shots, errors, evidence }, null, 2) + '\n');
});

async function setLanguage(page: Page, language: string) {
  await page.evaluate(language => localStorage.setItem('secfabric-language', language), language);
  await page.reload();
}
