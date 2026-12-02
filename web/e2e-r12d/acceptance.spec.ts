import { storyFleet, storyBlockers } from '../e2e-support/catalog-fleet';
import { test, expect } from '@playwright/test';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { post, launchRow, preview, submit, approve, rollback } from '../e2e-support/response-flow';

type Change = { id: number; status: string; expireAt: string | null; plan: { irreversible?: Record<string, string>; rollbackSteps: unknown[] }[]; targets: { deviceName: string; verified: boolean }[] };
const directory = resolve('../.cache/r12d/screenshots');

test('demo --vendors: C2 investigation, fifteen-vendor response, approval, verification and rollback', async ({ page, browser }) => {
  const errors: string[] = [], shots: string[] = [], evidence: unknown[] = [];
  await mkdir(directory, { recursive: true });
  page.on('pageerror', error => errors.push(error.message));
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en');
    localStorage.setItem('secfabric-theme', 'light');
  });
  const capture = async (name: string, target = page, fullPage = false) => {
    await expect(target.locator('.loading')).toHaveCount(0);
    expect(errors).toEqual([]);
    expect(await target.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    expect(await target.locator('.recovery-plans > div').evaluateAll(cards => cards.filter(card => card.scrollWidth > card.clientWidth).length), 'Recovery steps must stay inside each device card').toBe(0);
    await target.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }));
    await target.screenshot({ path: resolve(directory, name + '.png'), fullPage, animations: 'disabled' });
    shots.push(name + '.png');
  };
  await post(page.request, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await post(page.request, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r12d-changed-password' });
  const vendors = await storyFleet(page.request);
  for (const device of vendors) {
    const address = new URL(device.config.base_url);
    expect(address.hostname).toBe('127.0.0.1');
    expect(['8080', '8081', '8082']).not.toContain(address.port);
    expect((await post<{ success: boolean }>(page.request, '/devices/' + device.id + '/probe', {})).success).toBe(true);
  }
  const blockers = storyBlockers(vendors);
  await page.goto('/devices');
  await capture('01-vendor-devices', page, true);
  const huorong = vendors.find(device => device.packageName === 'huorong-edr-v1-0')!;
  await page.goto('/devices/' + huorong.id);
  await page.getByRole('tab', { name: 'Capabilities and data support', exact: true }).click();
  await expect(page.getByText('Submission only', { exact: true })).toHaveCount(3);
  await capture('02-device-support', page, true);
  const settings = await (await page.request.get('/api/v1/settings/guardrails')).json();
  expect((await page.request.put('/api/v1/settings/guardrails', { data: { ...settings, batchThreshold: 2 } })).ok()).toBe(true);
  const reviewer = await post<{ user: { id: number } }>(page.request, '/users', { username: 'r12d.reviewer', displayName: 'Independent reviewer', password: 'fake-r12d-reviewer-password' });
  const roles = await (await page.request.get('/api/v1/roles')).json() as { items: { id: number; name: string }[] };
  await post(page.request, '/users/' + reviewer.user.id + '/bindings', { roleId: roles.items.find(role => role.name === 'admin')!.id });
  const reviewContext = await browser.newContext({ baseURL: `http://127.0.0.1:${process.env.SF_E2E_PORT}`, viewport: { width: 1440, height: 1000 } });
  const review = await reviewContext.newPage();
  review.on('pageerror', error => errors.push(error.message));
  await review.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); localStorage.setItem('secfabric-theme', 'light'); });
  try {
    await post(review.request, '/auth/login', { username: 'r12d.reviewer', password: 'fake-r12d-reviewer-password' });
    await post(review.request, '/auth/change-password', { currentPassword: 'fake-r12d-reviewer-password', newPassword: 'fake-r12d-reviewer-changed' });
    await launchRow(page, 'alert', 'c2', '203.0.113.66', 'Block IP · 203.0.113.66');
    await preview(page, blockers.map(device => device.name));
    for (const device of blockers) await expect(page.getByText(device.name, { exact: true }).first()).toBeVisible();
    await capture('03-twelve-vendor-plan', page, true);
    const id = await submit(page);
    await expect(page.locator('.page-header')).toContainText('Awaiting approval');
    await capture('04-awaiting-approval');
    await approve(review, id);
    await expect(review.locator('.page-header')).toContainText('Succeeded');
    const applied = await (await review.request.get('/api/v1/changes/' + id)).json() as Change;
    expect(applied.targets.map(target => target.deviceName).sort()).toEqual(blockers.map(device => device.name).sort());
    expect(applied.targets.every(target => target.verified)).toBe(true);
    evidence.push(applied);
    await capture('05-twelve-vendor-verified', review, true);
    await rollback(review, id);
    await expect(review.locator('.page-header')).toContainText('Rolled back');
    await capture('06-twelve-vendor-rolled-back', review, true);
    // The story IP is now actionable; also verify a second independent address.
    const fresh = await post<Change>(page.request, '/changes', {
      capability: 'network.block_ip', selector: { deviceIds: blockers.map(device => device.id) },
      input: { ip: '192.0.2.231' }, reason: 'Fresh multi vendor write acceptance', ttl: '1h',
    });
    expect(fresh.status).toBe('pending_approval');
    await approve(review, fresh.id);
    await expect(review.locator('.page-header')).toContainText('Succeeded');
    await capture('07-fresh-ip-written', review, true);
    await rollback(review, fresh.id);
    await expect(review.locator('.page-header')).toContainText('Rolled back');
    const atrust = vendors.find(device => device.packageName === 'sangfor-atrust-v3')!;
    await launchRow(page, 'asset', 'account', 'account_id=sf-user-10', 'Kick out account sessions · sf-user-10');
    await preview(page, [atrust.name]);
    await expect(page.getByText('Irreversible', { exact: true })).toBeVisible();
    await capture('08-kickout-plan', page, true);
    const kickout = await submit(page);
    await expect(page.locator('.page-header')).toContainText('Awaiting approval');
    await approve(review, kickout);
    await expect(review.locator('.page-header')).toContainText('Succeeded');
    await expect(review.getByRole('button', { name: 'Roll back', exact: true })).toHaveCount(0);
    const kicked = await (await review.request.get('/api/v1/changes/' + kickout)).json() as Change;
    expect(kicked.expireAt).toBeNull();
    expect(kicked.plan[0].irreversible).toBeTruthy();
    expect(kicked.plan[0].rollbackSteps).toHaveLength(0);
    expect(kicked.targets[0].verified).toBe(true);
    evidence.push(kicked);
    await capture('09-kickout-no-rollback', review, true);
    const mobile = await browser.newContext({ baseURL: `http://127.0.0.1:${process.env.SF_E2E_PORT}`, storageState: await page.context().storageState(), viewport: { width: 390, height: 844 } });
    try {
      const small = await mobile.newPage();
      await small.addInitScript(() => { localStorage.setItem('secfabric-language', 'zh-CN'); localStorage.setItem('secfabric-theme', 'dark'); });
      small.on('pageerror', error => errors.push(error.message));
      await small.goto('/devices/' + huorong.id);
      await small.getByRole('tab', { name: '能力与数据支持', exact: true }).click();
      await capture('10-support-zh-dark-mobile', small, true);
    } finally { await mobile.close(); }
  } finally {
    await reviewContext.close();
    await writeFile(resolve(directory, 'manifest.json'), JSON.stringify({ shots, errors, evidence, mockAddresses: vendors.map(device => device.config.base_url) }, null, 2) + '\n');
  }
});
