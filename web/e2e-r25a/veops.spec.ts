import { expect, test } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
import { resolve } from 'node:path'
import { allItems, type StoryDevice } from '../e2e-support/catalog-fleet'

test('Veops catalog, business data and IP ownership', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  for (const [route, data] of [
    ['login', { username: 'admin', password: 'fake-e2e-bootstrap-password' }],
    ['change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r25a-changed-password' }],
  ] as const) expect((await page.request.post('/api/v1/auth/' + route, { data })).ok()).toBeTruthy()

  const catalog = await allItems<{ group: { id: string }; category: string }>(page.request, '/api/v1/catalog')
  const operationsCount = catalog.filter(entry => entry.group.id === 'operations').length
  expect(operationsCount).toBeGreaterThanOrEqual(4)
  await page.goto('/packages?tab=catalog')
  await page.getByRole('combobox', { name: 'Group', exact: true }).selectOption('operations')
  await expect(page.getByRole('heading', { name: 'Operations (CMDB / ITSM)', exact: true })).toBeVisible()
  await expect(page.locator('.catalog-card')).toHaveCount(operationsCount)
  await page.getByRole('combobox', { name: 'Category', exact: true }).selectOption('cmdb')
  await expect(page.locator('.catalog-card')).toHaveCount(catalog.filter(entry => entry.category === 'cmdb').length)
  for (const vendor of ['Veops']) {
    await expect(page.locator('.catalog-card').filter({ hasText: vendor })).toHaveCount(1)
  }
  await mkdir(resolve('../.cache/r25a/screenshots'), { recursive: true })
  await page.screenshot({ path: resolve('../.cache/r25a/screenshots/cmdb-catalog.png'), fullPage: true })

  const devices = await allItems<StoryDevice>(page.request, '/api/v1/devices')
  const device = devices.find(d => d.packageName === 'veops-cmdb-v2')
  expect(device).toBeTruthy()
  await page.goto('/data-search')
  await page.getByRole('button', { name: 'New query', exact: true }).click()
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('asset')
  await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption('business')
  await expect(page.getByText('Current state (collection time)', { exact: true }).first()).toBeVisible()
  await page.locator('.field').filter({ has: page.getByText('Devices', { exact: true }) }).getByRole('button').click()
  const chooser = page.getByRole('dialog')
  await chooser.getByRole('checkbox', { name: 'Select ' + device!.name, exact: true }).check()
  await chooser.getByRole('button', { name: 'Confirm', exact: true }).click()
  const pending = page.waitForResponse(r => r.url().endsWith('/data/searches') && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  const response = await pending
  expect(response.ok()).toBeTruthy()
  const result = await response.json()
  expect(result.basis.matched).toBeGreaterThan(0)
  expect(result.rows.every((row: { data_type: string }) => row.data_type === 'business')).toBe(true)
  expect(result.sources.every((s: { status: string; mappingErrors: number }) => s.status === 'ok' && s.mappingErrors === 0)).toBe(true)
  await expect(page.locator('.ds-table')).toContainText('secfabric-lab-project')
  await expect(page.locator('.ds-table')).toContainText('secfabric-lab-app-owner')
  await expect(page.locator('.ds-source')).toHaveCount(1)
  await page.screenshot({ path: resolve('../.cache/r25a/screenshots/cmdb-business-search.png'), fullPage: true })
  await page.locator('.ds-source').click()
  for (const source of result.sources) await expect(page.getByRole('dialog').getByText(source.dataset, { exact: true })).toBeVisible()
  const lookup = await page.request.post('/api/v1/query/capability', { data: {
    capability: 'asset.lookup', selector: { deviceIds: [device!.id] }, input: { ip: '192.0.2.10' },
  } })
  expect(lookup.ok()).toBe(true)
  const ownership = await lookup.json()
  expect(ownership.summary).toMatchObject({ ok: 1, failed: 0 })
  expect(ownership.results[0].data.items[0]).toMatchObject({
    owner: 'secfabric-lab-host-owner', business_name: 'secfabric-lab-project', department: 'secfabric-lab-bu',
  })
  expect(errors).toEqual([])
})
