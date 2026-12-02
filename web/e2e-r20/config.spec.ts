import { expect, test } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

test('R20 config retrieval renders NAT and virtual servers with partition-safe details', async ({ page }) => {
  const live: MockProcess[] = []
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    if (!localStorage.getItem('secfabric-language')) localStorage.setItem('secfabric-language', 'en')
  })
  try {
    for (const [route, data] of [
      ['login', { username: 'admin', password: 'fake-e2e-bootstrap-password' }],
      ['change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r20-changed-password' }],
    ] as const) expect((await page.request.post('/api/v1/auth/' + route, { data })).ok()).toBe(true)
    const catalog = await allItems<{ id: string; name: string; version: string }>(page.request, '/api/v1/catalog')
    const entry = catalog.find(item => item.name === 'f5-bigip-ltm-gtm')
    expect(entry).toBeDefined()
    await page.goto('/packages?tab=catalog')
    await page.getByRole('combobox', { name: 'Category', exact: true }).selectOption('loadbalancer')
    await page.getByLabel('Search catalog', { exact: true }).fill('f5-bigip-ltm-gtm')
    const card = page.locator('.catalog-card')
    await expect(card).toHaveCount(1)
    for (const label of ['Configuration / NAT', 'Configuration / Load balancer virtual server', 'Configuration / Global server load balancing']) {
      await expect(card.locator('.package-contents')).toContainText(label)
    }
    const installed = page.waitForResponse(response => response.request().method() === 'POST' && new URL(response.url()).pathname === `/api/v1/catalog/${entry!.id}/install`)
    await card.getByRole('button', { name: 'Install', exact: true }).click()
    expect((await installed).ok()).toBe(true)
    const mock = await startMock('loadbalancer/f5-bigip-ltm-gtm', live)
    const created = await page.request.post('/api/v1/devices', { data: {
      name: 'r20-f5', packageName: entry!.name, packageVersion: entry!.version,
      config: { base_url: mock.url, username: 'demo', tls_verify: false },
      secrets: { password: mock.credential }, enabled: true, labels: {},
    } })
    expect(created.ok()).toBe(true)
    const device = await created.json() as { id: number }
    const probe = await page.request.post(`/api/v1/devices/${device.id}/probe`, { data: {} })
    expect(probe.ok()).toBe(true)
    expect((await probe.json()).success).toBe(true)
    await page.goto('/data-search')
    await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('config')
    await expect(page.getByText('Current state (collection time)', { exact: true })).toBeVisible()
    await mkdir('../.cache/r20/screenshots', { recursive: true })
    for (const subtype of ['nat', 'load_balancer']) {
      await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption(subtype)
      const searched = page.waitForResponse(response => response.request().method() === 'POST' && new URL(response.url()).pathname === '/api/v1/data/searches')
      await page.getByRole('button', { name: 'Search', exact: true }).click()
      const response = await searched
      expect(response.ok()).toBe(true)
      const result = await response.json()
      expect(result.sources).toHaveLength(1)
      expect(result.sources[0]).toMatchObject({ status: 'ok', mappingErrors: 0 })
      expect(result.rows.length).toBeGreaterThan(0)
      expect(result.rows.every((row: { data_type: string }) => row.data_type === subtype)).toBe(true)
      const table = page.locator('.ds-table')
      const expectedHeaders = subtype === 'nat'
        ? ['Object name', 'NAT type', 'Destination addresses', 'Translated destination', 'Translated port', 'Enabled', 'Source device']
        : ['Object name', 'Virtual server address', 'Virtual server port', 'Pool name', 'Members', 'Enabled', 'Source device']
      await expect.poll(async () => (await table.getByRole('columnheader').allTextContents()).slice(1, -1)).toEqual(expectedHeaders)
      const name = subtype === 'nat' ? '/Common/static-web' : '/Common/web'
      const row = table.locator('tbody tr').filter({ has: page.getByText(name, { exact: true }) })
      await expect(row).toHaveCount(1)
      if (subtype === 'load_balancer') {
        await expect(row).toContainText('192.0.2.10')
        await expect(row).toContainText('/Common/web-pool')
        await expect(row).toContainText('10.0.0.11:443')
        await expect(table).toContainText('/TenantA/web')
      }
      await row.getByRole('button', { name: /^Expand row/ }).click()
      const detail = page.locator('.ds-row-detail')
      await expect(detail).toContainText(subtype === 'nat' ? '192.0.2.30' : '10.0.0.12:443')
      await expect(detail).toContainText(subtype === 'nat' ? 'xlate_src' : 'pool_name')
      await page.screenshot({ path: `../.cache/r20/screenshots/${subtype}-en.png`, fullPage: true })
      await row.getByRole('button', { name: /^Collapse row/ }).click()
    }
    const oldFilter = await page.request.post('/api/v1/data/searches', { data: {
      mode: 'api', kind: 'config', dataTypes: ['object'], selector: { deviceIds: [device.id] }, limit: 50,
    } })
    expect(oldFilter.ok()).toBe(true)
    expect((await oldFilter.json()).rows).toEqual([])
    await page.evaluate(() => {
      localStorage.setItem('secfabric-language', 'zh-CN')
      localStorage.setItem('secfabric-theme', 'dark')
    })
    await page.reload()
    await expect(page.getByRole('combobox', { name: '子类', exact: true }).locator('option[value="load_balancer"]')).toHaveText('负载均衡虚拟服务')
    await expect(page.locator('html')).toHaveClass(/dark/)
    await page.screenshot({ path: '../.cache/r20/screenshots/load-balancer-zh-dark.png', fullPage: true })
    expect(errors).toEqual([])
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
  } finally {
    for (const mock of live.reverse()) await stopMock(mock)
  }
})
