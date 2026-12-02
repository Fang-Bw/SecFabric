import { expect, test } from '@playwright/test'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

type Entry = { id: string; name: string; version: string }
const mocks: MockProcess[] = []
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)) })

test('C2 catalog installs both versions, probes, searches alerts and preserves raw/hidden boundaries', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  await page.goto('/login')
  await page.getByLabel('Username', { exact: true }).fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page).toHaveURL(/\/change-password$/)
  await page.getByLabel('Current password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByLabel('New password', { exact: true }).fill('fake-c2-changed-password')
  await page.getByLabel('Confirm password', { exact: true }).fill('fake-c2-changed-password')
  await page.getByRole('button', { name: 'Change password', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Overview', exact: true })).toBeVisible()

  const catalog = await allItems<Entry>(page.request, '/api/v1/catalog')
  for (const category of ['ndr', 'siem']) {
    const sky = category === 'ndr'
    const name = sky ? 'qianxin-skyeye-v4-0-14-0-sp2' : 'qianxin-ngsoc-v4-15-1'
    const entry = catalog.find(item => item.name === name)
    expect(entry).toBeDefined()
    await page.goto('/packages?tab=catalog')
    await page.getByLabel('Search catalog', { exact: true }).fill(name)
    const card = page.locator('.catalog-card').filter({ hasText: sky ? '4.0.14.0 SP2' : '4.15.1' })
    await expect(card).toHaveCount(1)
    const install = page.waitForResponse(response => response.request().method() === 'POST' && new URL(response.url()).pathname === `/api/v1/catalog/${encodeURIComponent(entry!.id)}/install`)
    await card.getByRole('button', { name: 'Install', exact: true }).click()
    expect((await install).ok()).toBe(true)
    await expect(card.getByText('Installed', { exact: true })).toBeVisible()

    const mock = await startMock(`${category}/${name}`, mocks)
    const secrets = sky ? { csrf_token: mock.credential, cookie: `session=${mock.credential}` } : { access_token: mock.credential }
    const created = await page.request.post('/api/v1/devices', { data: {
      name: `c2-${category}`, packageName: name, packageVersion: entry!.version,
      config: { base_url: mock.url, tls_verify: true }, secrets,
      enabled: true, labels: { site: 'c2-browser' },
    } })
    expect(created.ok()).toBe(true)
    const device = await created.json() as { id: number }
    const probe = await page.request.post(`/api/v1/devices/${device.id}/probe`, { data: {} })
    expect(probe.ok(), await probe.text()).toBe(true)
    expect((await probe.json() as { success: boolean }).success).toBe(true)
    const operation = sky ? 'alert.filters' : 'asset_group.list'
    const result = await page.request.post(`/api/v1/devices/${device.id}/operations/${operation}/invoke`, { data: { input: {} } })
    expect(result.ok(), await result.text()).toBe(true)
    const text = await result.text()
    expect(text).toContain('unmapped')
    expect(text).not.toContain(mock.credential)
    const hidden = sky ? 'packet_capture.download' : 'file.download'
    const refused = await page.request.post(`/api/v1/devices/${device.id}/operations/${hidden}/invoke`, { data: { input: {} } })
    expect(refused.status()).toBe(404)
  }
  const devices = await allItems<{ name: string }>(page.request, '/api/v1/devices')
  expect(devices.map(device => device.name).sort()).toEqual(['c2-ndr', 'c2-siem'])
  await page.goto('/devices')
  await expect(page.getByText('c2-ndr', { exact: true })).toBeVisible()
  await expect(page.getByText('c2-siem', { exact: true })).toBeVisible()
  await page.goto('/data-search')
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('alert')
  await page.getByRole('combobox', { name: 'Time range', exact: true }).selectOption('-24h')
  const searched = page.waitForResponse(response => new URL(response.url()).pathname === '/api/v1/data/searches' && response.request().method() === 'POST')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  const response = await searched
  expect(response.ok(), await response.text()).toBe(true)
  const result = await response.json() as { rows: { alert_name: string; severity: number; event_time: string }[]; sources: { dataset: string; status: string; matched: number; mappingErrors: number }[] }
  expect(result.sources).toHaveLength(1)
  expect(result.sources[0]).toMatchObject({ dataset: 'alert-detections', status: 'ok', matched: 21, mappingErrors: 0 })
  expect(result.rows).toHaveLength(21)
  expect(result.rows.every(row => row.alert_name.startsWith('Synthetic C2 detection ') && row.severity === 3 && Date.parse(row.event_time) < Date.now())).toBe(true)
  await expect(page.locator('.ds-table tbody tr')).toHaveCount(21)
  expect(errors).toEqual([])
})
