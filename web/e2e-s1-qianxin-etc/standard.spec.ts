import { expect, test } from '@playwright/test'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

const names = [
  'huorong-edr-v1-0', 'qihoo360-firewall-v5-5', 'qianxin-secgate3600-v3-6-6-0',
  'qianxin-secgate3600-web', 'chaitin-muyun-v3', 'qianxin-skyeye-v4-0-14-0-sp2',
  'qianxin-ngsoc-v4-15-1', 'chaitin-dongjian-v2-8', 'qihoo360-waf-v5-5',
  'chaitin-safeline-v1-0-0', 'huaweicloud-waf',
]
const retired = [
  'secgate3600-v3-6-6-0', 'qianxin-secgate3600-address', 'qianxin-secgate3600-policy',
  'qianxin-secgate3600-http-x', 'chaitin-muyun-api-v3', 'chaitin-safeline-waf',
  'huaweicloud-waf-v39', '360-fw-v5-5', '360-waf-v5-5',
]
const mocks: MockProcess[] = []
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)) })

test('S1 standard identities install, retired names disappear, merged SecGate probes and reads policies', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  expect((await page.request.post('/api/v1/auth/login', { data: { username: 'admin', password: 'fake-e2e-bootstrap-password' } })).ok()).toBe(true)
  expect((await page.request.post('/api/v1/auth/change-password', { data: { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-s1-changed-password' } })).ok()).toBe(true)
  const catalog = await allItems<{ id: string; name: string; version: string }>(page.request, '/api/v1/catalog')
  for (const name of retired) expect(catalog.some(item => item.name === name), name).toBe(false)
  for (const name of names) {
    const entry = catalog.find(item => item.name === name)
    expect(entry, name).toBeDefined()
    const installed = await page.request.post(`/api/v1/catalog/${encodeURIComponent(entry!.id)}/install`, { data: {} })
    expect(installed.ok(), await installed.text()).toBe(true)
  }
  await page.goto('/packages?tab=catalog')
  await page.getByLabel('Search catalog', { exact: true }).fill('qianxin-secgate3600-v3-6-6-0')
  await expect(page.locator('.catalog-card')).toHaveCount(1)
  await expect(page.locator('.catalog-card')).toContainText('Installed')
  const mock = await startMock('firewall/qianxin-secgate3600-v3-6-6-0', mocks)
  const created = await page.request.post('/api/v1/devices', { data: {
    name: 'S1 merged firewall', packageName: 'qianxin-secgate3600-v3-6-6-0', packageVersion: catalog.find(item => item.name === 'qianxin-secgate3600-v3-6-6-0')!.version,
    config: { base_url: mock.url, tls_verify: true, interface_verified: true },
    secrets: { username: 'demo', password: mock.credential }, enabled: true, labels: { site: 's1-browser' },
  } })
  expect(created.ok(), await created.text()).toBe(true)
  const device = await created.json() as { id: number }
  const probe = await page.request.post(`/api/v1/devices/${device.id}/probe`, { data: {} })
  expect(probe.ok(), await probe.text()).toBe(true)
  expect((await probe.json() as { success: boolean }).success).toBe(true)
  const query = await page.request.post('/api/v1/query/capability', { data: { capability: 'network.policy.read', selector: { deviceIds: [device.id] }, input: {} } })
  expect(query.ok(), await query.text()).toBe(true)
  const result = await query.json() as { summary: { ok: number; failed: number }; results: { data: { items: unknown[] } }[] }
  expect(result.summary).toMatchObject({ ok: 1, failed: 0 })
  expect(result.results[0].data.items.length).toBeGreaterThan(0)
  expect(JSON.stringify(result)).not.toContain(mock.credential)
  const fleet = await allItems<{ name: string }>(page.request, '/api/v1/devices')
  expect(fleet.map(item => item.name)).toEqual(['S1 merged firewall'])
  await page.goto('/devices')
  await expect(page.getByText('S1 merged firewall', { exact: true })).toBeVisible()
  expect(errors).toEqual([])
})
