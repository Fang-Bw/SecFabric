import { expect, test, type APIRequestContext } from '@playwright/test';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { captureFullPage as capture } from '../e2e-support/capture.mjs';
import type { DispatchResponse, DispatchRule } from '../src/lib/dispatch';

const mocks: MockProcess[] = [];
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)); });
async function rest<T>(request: APIRequestContext, method: string, path: string, data?: unknown): Promise<T> {
  const response = await request.fetch('/api/v1' + path, { method, data, maxRedirects: 0 });
  expect(response.ok(), await response.text()).toBe(true);
  return response.json() as Promise<T>;
}
async function install(request: APIRequestContext, name: string, mockID: string, secretKey: string, config: Record<string, string>) {
  const entry = await rest<{ version: string }>(request, 'GET', '/catalog/' + name);
  await rest(request, 'POST', `/catalog/${name}/install`, {});
  const mock = await startMock(mockID, mocks);
  const device = await rest<{ id: number; name: string }>(request, 'POST', '/devices', {
    name: 'r23-' + name, packageName: name, packageVersion: entry.version,
    config: { base_url: mock.url, ...config }, secrets: { [secretKey]: mock.credential }, enabled: true,
  });
  expect((await rest<{ success: boolean }>(request, 'POST', `/devices/${device.id}/probe`, {})).success).toBe(true);
  return device;
}
test.use({ actionTimeout: 15_000 });

test('R23 edits and previews a dispatch rule, then confirms a dispatch from search and its detail drawer', async ({ page }, testInfo) => {
  const errors: string[] = [], writes: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { if (request.method() === 'POST' && request.url().endsWith('/api/v1/dispatches')) writes.push(request.url()); });
  const origin = `http://127.0.0.1:${process.env.SF_E2E_PORT}`;
  await page.route('**/*', route => {
    if (new URL(route.request().url()).origin === origin) return route.continue();
    errors.push('Unexpected browser request outside the isolated service');
    return route.abort();
  });
  await page.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); localStorage.setItem('secfabric-theme', 'light'); });
  await rest(page.request, 'POST', '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await rest(page.request, 'POST', '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r23-changed-password' });
  const itsm = await install(page.request, 'servicenow-itsm', 'itsm/servicenow-itsm', 'password', { username: 'demo', table: 'incident' });
  const edr = await install(page.request, 'demo-edr', 'demo/demo-edr', 'credential', { username: 'demo' });

  await page.goto('/dispatch-rules');
  await page.getByRole('button', { name: 'New rule', exact: true }).click();
  const editor = page.getByRole('dialog', { name: 'New rule', exact: true });
  await editor.getByRole('textbox', { name: 'Name', exact: true }).fill('R23 security routing');
  await editor.getByRole('button', { name: 'Select Target ITSM', exact: true }).click();
  const devicePicker = page.getByRole('dialog', { name: 'Target ITSM', exact: true });
  await devicePicker.getByRole('checkbox', { name: 'Select ' + itsm.name, exact: true }).check();
  await devicePicker.getByRole('button', { name: 'Confirm', exact: true }).click();
  await editor.getByRole('textbox', { name: 'Title template', exact: true }).fill('R23 ${host_name}');
  await editor.getByRole('textbox', { name: 'Description template', exact: true }).fill('Investigate ${host_ip}');
  await editor.getByRole('textbox', { name: 'Deduplication key template', exact: true }).fill('${host_ip}');
  await editor.getByRole('button', { name: 'Edit conditions', exact: true }).click();
  const filter = page.getByRole('dialog', { name: 'Add filter', exact: true });
  await filter.getByRole('option', { name: /host_ip/ }).click();
  await filter.getByRole('combobox', { name: 'Operator', exact: true }).selectOption('exists');
  await filter.getByRole('button', { name: 'Confirm', exact: true }).click();
  await capture(page, testInfo.outputPath('00-rule-editor.png'));
  await editor.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await expect(page.getByRole('table')).toContainText('R23 security routing');
  const rules = await rest<{ items: DispatchRule[] }>(page.request, 'GET', '/dispatch-rules');
  expect(rules.items[0]).toMatchObject({ name: 'R23 security routing', target: { deviceIds: [itsm.id] }, filter: { field: 'host_ip', op: 'exists' } });
  await page.getByRole('button', { name: 'Edit', exact: true }).click();
  await page.getByRole('spinbutton', { name: 'Window limit', exact: true }).fill('3');
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await page.getByRole('button', { name: 'Preview rules', exact: true }).click();
  await page.getByRole('textbox', { name: 'Sample event (JSON)', exact: true }).fill('{"host_ip":"192.0.2.8","host_name":"preview-host"}');
  await page.getByRole('button', { name: 'Run preview', exact: true }).click();
  await expect(page.getByText('R23 preview-host', { exact: true })).toBeVisible();
  expect(writes).toHaveLength(0);
  await capture(page, testInfo.outputPath('01-rule-preview.png'));
  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).click();

  await page.goto('/data-search');
  await page.getByRole('button', { name: 'New query', exact: true }).click();
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('event');
  await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption('process_start');
  await page.locator('.field').filter({ has: page.getByText('Devices', { exact: true }) }).getByRole('button').click();
  await page.getByRole('dialog').getByRole('checkbox', { name: 'Select ' + edr.name, exact: true }).check();
  await page.getByRole('dialog').getByRole('button', { name: 'Confirm', exact: true }).click();
  await page.getByRole('button', { name: 'Search', exact: true }).click();
  const row = page.locator('.ds-table tbody tr').first();
  await row.getByRole('button', { name: 'Dispatch', exact: true }).click();
  await expect(page.getByRole('dialog', { name: 'Dispatch preview', exact: true }).locator('.dispatch-match')).toHaveCount(1);
  expect(writes).toHaveLength(0);
  await page.getByRole('textbox', { name: 'Reason', exact: true }).fill('Investigate isolated R23 event');
  const dispatched = page.waitForResponse(response => response.url().endsWith('/api/v1/dispatches') && response.request().method() === 'POST');
  await page.getByRole('button', { name: 'Confirm dispatch', exact: true }).click();
  const response = await dispatched;
  expect(response.ok(), await response.text()).toBe(true);
  const result = await response.json() as DispatchResponse;
  expect(result.matches).toHaveLength(1);
  expect(result.matches[0].result).toBe('created');
  expect(result.matches[0].changeId).toBeGreaterThan(0);
  await expect(page.getByText(result.matches[0].ticketNumber, { exact: true })).toBeVisible();
  await capture(page, testInfo.outputPath('02-dispatched-ticket.png'));
  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).last().click();
  await row.getByRole('button', { name: 'Expand row 1', exact: true }).click();
  await page.locator('.ds-row-detail').getByRole('button', { name: 'Details', exact: true }).click();
  await page.getByRole('dialog', { name: 'Details', exact: true }).getByRole('button', { name: 'Dispatch', exact: true }).click();
  await expect(page.getByRole('dialog', { name: 'Dispatch preview', exact: true }).locator('.dispatch-match')).toHaveCount(1);
  expect(writes).toHaveLength(1);
  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).last().click();
  await page.goto('/dispatch-records');
  await expect(page.getByRole('table')).toContainText(result.matches[0].ticketNumber);
  await expect(page.getByRole('link', { name: `Change #${result.matches[0].changeId}`, exact: true })).toBeVisible();
  await capture(page, testInfo.outputPath('03-dispatch-records.png'));
  await page.getByRole('button', { name: 'Switch language', exact: true }).click();
  await expect(page.getByRole('heading', { name: '派单记录', level: 1, exact: true })).toBeVisible();
  await page.getByRole('button', { name: '切换主题', exact: true }).click();
  await capture(page, testInfo.outputPath('04-dispatch-records-dark-zh.png'));
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  expect(errors).toEqual([]);
});
