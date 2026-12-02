import { expect, test } from '@playwright/test'
import { allItems, type StoryDevice } from '../e2e-support/catalog-fleet'

test('Ralph catalog and host, business, IP current-state searches', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  for (const [route, data] of [
    ['login', { username: 'admin', password: 'fake-e2e-bootstrap-password' }],
    ['change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r25b-changed-password' }],
  ] as const) expect((await page.request.post('/api/v1/auth/' + route, { data })).ok()).toBeTruthy()

  const catalog = await allItems<{ id: string; category: string; group: { id: string } }>(page.request, '/api/v1/catalog')
  expect(catalog.find(entry => entry.id === 'ralph-v3')?.group.id).toBe('operations')
  await page.goto('/packages?tab=catalog')
  await page.getByRole('combobox', { name: 'Group', exact: true }).selectOption('operations')
  await page.getByRole('combobox', { name: 'Category', exact: true }).selectOption('cmdb')
  await expect(page.locator('.catalog-card')).toHaveCount(catalog.filter(entry => entry.category === 'cmdb').length)
  await expect(page.locator('.catalog-card').filter({ hasText: 'Allegro' })).toContainText('Ralph')

  const devices = await allItems<StoryDevice>(page.request, '/api/v1/devices')
  const device = devices.find(item => item.packageName === 'ralph-v3')
  expect(device).toBeTruthy()
  for (const [subtype, sourceCount, text] of [
    ['host', 3, 'edge-alpha'], ['business', 1, 'Synthetic Inventory'], ['ip_address', 1, '192.0.2.10'],
  ] as const) {
    await page.goto('/data-search')
    await page.getByRole('button', { name: 'New query', exact: true }).click()
    await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('asset')
    await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption(subtype)
    await page.locator('.field').filter({ has: page.getByText('Devices', { exact: true }) }).getByRole('button').click()
    const chooser = page.getByRole('dialog')
    await chooser.getByRole('checkbox', { name: 'Select ' + device!.name, exact: true }).check()
    await chooser.getByRole('button', { name: 'Confirm', exact: true }).click()
    const pending = page.waitForResponse(response => response.url().endsWith('/data/searches') && response.request().method() === 'POST')
    await page.getByRole('button', { name: 'Search', exact: true }).click()
    const response = await pending
    expect(response.ok()).toBeTruthy()
    const result = await response.json()
    expect(result.sources).toHaveLength(sourceCount)
    expect(result.sources.every((source: { status: string; mappingErrors: number }) => source.status === 'ok' && source.mappingErrors === 0)).toBe(true)
    expect(result.rows.length).toBeGreaterThan(0)
    expect(result.rows.every((row: { data_type: string }) => row.data_type === subtype)).toBe(true)
    await expect(page.locator('.ds-table')).toContainText(text)
  }
  expect(errors).toEqual([])
})
