import { expect, test, type APIRequestContext } from '@playwright/test';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { captureFullPage as capture } from '../e2e-support/capture.mjs';
import { expectCatalogPages, sourceCatalog } from '../e2e-support/catalog-fleet';

type Device = { id: number; name: string; packageName: string; config: { base_url: string } };
type Ticket = { ticket_id: string; number: string };
type Change = {
  id: number; status: string; risk: string; effect: string; expireAt: string | null; guards: string[];
  targets: { deviceId: number; verified: boolean; output?: Ticket }[];
};
const mocks: MockProcess[] = [];
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)); });

async function rest<T>(request: APIRequestContext, method: string, path: string, data?: unknown): Promise<T> {
  const response = await request.fetch('/api/v1' + path, { method, data, maxRedirects: 0 });
  expect(response.ok(), await response.text()).toBe(true);
  return response.json() as Promise<T>;
}

test('R22a ITSM creates an L1 ticket, displays its number and cancels it through rollback', async ({ page }, testInfo) => {
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  const origin = `http://127.0.0.1:${process.env.SF_E2E_PORT}`;
  await page.route('**/*', route => {
    if (new URL(route.request().url()).origin === origin) return route.continue();
    errors.push('Unexpected browser request outside the isolated service');
    return route.abort();
  });
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en');
    localStorage.setItem('secfabric-theme', 'light');
  });
  await rest(page.request, 'POST', '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await rest(page.request, 'POST', '/auth/change-password', {
    currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r22a-changed-password',
  });
  const entry = await rest<{ version: string }>(page.request, 'GET', '/catalog/servicenow-itsm');
  await rest(page.request, 'POST', '/catalog/servicenow-itsm/install', {});
  const mock = await startMock('itsm/servicenow-itsm', mocks);
  const device = await rest<Device>(page.request, 'POST', '/devices', {
    name: 'r22a-servicenow', packageName: 'servicenow-itsm', packageVersion: entry.version,
    config: { base_url: mock.url, username: 'demo', table: 'incident' },
    secrets: { password: mock.credential }, enabled: true,
  });
  const address = new URL(device.config.base_url);
  expect(address.hostname).toBe('127.0.0.1');
  expect(['8080', '8081', '8082', '8083']).not.toContain(address.port);
  expect((await rest<{ success: boolean }>(page.request, 'POST', `/devices/${device.id}/probe`, {})).success).toBe(true);

  await page.goto('/packages?tab=catalog');
  await page.getByRole('combobox', { name: 'Category', exact: true }).selectOption('itsm');
  await expectCatalogPages(page, sourceCatalog.filter(item => item.category === 'itsm'));
  await expect(page.locator('.catalog-card').filter({ hasText: 'ServiceNow' })).toHaveCount(1);
  await expect(page.locator('.catalog-card').filter({ hasText: 'Atlassian' })).toHaveCount(2);

  await page.goto('/response?capability=ticket.create');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await page.getByRole('checkbox', { name: `Select ${device.name}`, exact: true }).check();
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(page.getByLabel('Time to live', { exact: true })).toHaveCount(0);
  await expect(page.getByRole('checkbox', { name: 'Allow private targets', exact: true })).toHaveCount(0);
  await expect(page.getByText(/protected targets always remain blocked/)).toHaveCount(0);
  await page.getByLabel('Title', { exact: true }).fill('R22a security incident acceptance');
  await page.getByLabel('Description', { exact: true }).fill('Investigate the isolated mock alert');
  await page.getByLabel('Priority', { exact: true }).selectOption('p2');
  await page.getByLabel('Ticket type', { exact: true }).selectOption('incident');
  await page.getByLabel('Reason', { exact: true }).fill('Track the isolated security investigation');
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(page.getByText('Guardrails passed', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Execute now', exact: true })).toBeVisible();
  await expect(page.getByText(/TTL|target and batch thresholds|network protection/)).toHaveCount(0);
  await capture(page, testInfo.outputPath('01-ticket-plan.png'));
  await page.getByRole('button', { name: 'Execute now', exact: true }).click();
  await expect(page).toHaveURL(/\/changes\/\d+$/);
  await expect(page.locator('.page-header')).toContainText('Succeeded');
  const id = Number(page.url().split('/').at(-1));
  const applied = await rest<Change>(page.request, 'GET', `/changes/${id}`);
  expect(applied).toMatchObject({ risk: 'L1', effect: 'collaboration', status: 'succeeded', expireAt: null });
  expect(applied.guards).toEqual(['rate', 'reason', 'scope', 'batch_size']);
  expect(applied.targets).toHaveLength(1);
  expect(applied.targets[0]).toMatchObject({ deviceId: device.id, verified: true });
  const ticket = applied.targets[0].output;
  expect(ticket, 'The executed create operation must return its ticket number').toBeDefined();
  await expect(page.getByText(ticket!.number, { exact: true })).toBeVisible();
  await expect(page.getByText('Expires at', { exact: true })).toHaveCount(0);
  await capture(page, testInfo.outputPath('02-ticket-created.png'));

  await page.getByRole('button', { name: 'Roll back', exact: true }).click();
  await page.getByLabel('Rollback reason', { exact: true }).fill('Cancel the isolated acceptance ticket');
  await page.getByRole('dialog').getByRole('button', { name: 'Confirm', exact: true }).click();
  await expect(page.locator('.page-header')).toContainText('Rolled back');
  const read = await rest<{ summary: { ok: number; failed: number }; results: { data: { status: string } }[] }>(page.request, 'POST', '/query/capability', {
    capability: 'ticket.read', selector: { deviceIds: [device.id] }, input: { ticket_id: ticket!.ticket_id },
  });
  expect(read.summary).toMatchObject({ ok: 1, failed: 0 });
  expect(read.results[0].data.status).toBe('canceled');
  await capture(page, testInfo.outputPath('03-ticket-canceled.png'));
  expect(errors).toEqual([]);
});
