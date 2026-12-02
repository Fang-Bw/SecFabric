import { expect, test } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';

test('B2 catalog install → device wizard → capability query', async ({ page }) => {
  const live: MockProcess[] = [];
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en');
    localStorage.setItem('secfabric-theme', 'light');
  });
  try {
    const mock = await startMock('waf/cloudflare-waf', live);
    expect([8080, 8081, 8082, 8083]).not.toContain(Number(new URL(mock.url).port));
    for (const [path, data] of [
      ['/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' }],
      ['/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-b2-changed-password' }],
    ] as const) {
      const response = await page.request.post('/api/v1' + path, { data });
      expect(response.ok(), await response.text()).toBe(true);
    }
    await page.goto('/packages?tab=catalog');
    await page.getByLabel('Search catalog', { exact: true }).fill('cloudflare-waf');
    const card = page.locator('.catalog-card');
    await expect(card).toHaveCount(1);
    await card.getByRole('button', { name: /^View / }).click();
    const drawer = page.getByRole('dialog');
    await expect(drawer.getByRole('heading', { name: 'README', exact: true })).toBeVisible();
    await drawer.getByRole('button', { name: 'Install', exact: true }).click();
    await expect(drawer.getByText('Installed', { exact: true })).toBeVisible();
    await drawer.getByRole('button', { name: 'Close', exact: true }).click();
    await page.goto('/devices/new');
    await page.getByLabel('Name', { exact: true }).fill('b2-cloudflare');
    const selector = page.getByLabel('Choose a package', { exact: true });
    const option = selector.locator('option').filter({ hasText: /^cloudflare-waf @ / });
    await selector.selectOption((await option.getAttribute('value'))!);
    await page.getByRole('button', { name: 'Next', exact: true }).click();
    await page.getByLabel('Device URL', { exact: true }).fill(mock.url);
    await page.getByLabel('API Token', { exact: true }).fill(mock.credential);
    await page.getByLabel('Scope ID', { exact: true }).fill('fixture-zone');
    await page.getByLabel('Zone ID', { exact: true }).fill('fixture-zone');
    await page.getByRole('button', { name: 'Next', exact: true }).click();
    await page.getByRole('button', { name: 'Next', exact: true }).click();
    await page.getByRole('button', { name: 'Test connection', exact: true }).click();
    await expect(page.locator('.probe-notice')).toContainText('Connection successful');
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'b2-cloudflare', exact: true })).toBeVisible();
    await page.goto('/query');
    await page.locator('#query-capability').selectOption('blocklist.read');
    await page.getByRole('checkbox', { name: 'Select b2-cloudflare', exact: true }).check();
    await page.getByRole('button', { name: 'Run query', exact: true }).click();
    await expect(page.locator('.summary-ok strong')).toHaveText('1');
    expect(errors).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
    await mkdir('../.cache/b2-netsec/screenshots', { recursive: true });
    await page.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }));
    await page.evaluate(() => new Promise<void>(done => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
    await page.screenshot({ path: '../.cache/b2-netsec/screenshots/catalog-device-query.png', fullPage: false });
  } finally {
    for (const mock of live.reverse()) await stopMock(mock);
  }
});
