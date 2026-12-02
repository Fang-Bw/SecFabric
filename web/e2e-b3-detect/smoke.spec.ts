import { expect, test } from '@playwright/test'
import { mkdir, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'
import { allItems } from '../e2e-support/catalog-fleet'

const packageNames = [
  'das-apt', 'nsfocus-ids-v5-6-r10-f02', 'nsfocus-nips-v5-6-r11',
  'nsfocus-ads-v4-5-r90-f06', 'dptech-umc-ads-v5-3-29', 'venus-ips-v6079',
  'venus-ads-v3-6', 'venus-tar', 'qianxin-skyeye-v3-0-14-0',
  'qianxin-tianyan-platform', 'qihoo-epp-v10-0-0-08331', 'topsec-edr',
  'tophant-xsiem', 'qianxin-cloudlock-v8-0-8', 'chaitin-t-answer-ndr',
  'chaitin-answer-platform-v25-05-001', 'sangfor-sip', 'sangfor-xdr-apps-api',
  'sangfor-xdr-v2-0-45', 'tencent-csip',
]
type CatalogEntry = { id: string; name: string; version: string; installed: boolean }
type SearchResult = {
  rows: { host_ip?: string; source_device_id: number }[]
  sources: { deviceName: string; status: string; mappingErrors: number }[]
}

const mocks: MockProcess[] = []
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)) })

test('B3 catalog installs all twenty packages and DAS assets appear in data search', async ({ page }) => {
  // run.py supplies an external mock; a direct Playwright run starts its own.
  const started = process.env.SF_B3_MOCK_URL ? undefined : await startMock('apt-sandbox/das-apt', mocks)
  const mockURL = process.env.SF_B3_MOCK_URL ?? started!.url
  const mockKey = process.env.SF_B3_MOCK_KEY ?? started!.credential
  if (!mockURL || !mockKey) throw new Error('Start an isolated DAS mock and set SF_B3_MOCK_URL/SF_B3_MOCK_KEY')
  const address = new URL(mockURL)
  expect(address.hostname).toBe('127.0.0.1')
  expect(Number(address.port)).toBeGreaterThan(1023)
  expect([8080, 8081, 8082, 8083]).not.toContain(Number(address.port))
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en')
    localStorage.setItem('secfabric-theme', 'light')
  })
  await page.goto('/login')
  await page.getByLabel('Username', { exact: true }).fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page).toHaveURL(/\/change-password$/)
  await page.getByLabel('Current password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByLabel('New password', { exact: true }).fill('fake-b3-detect-changed-password')
  await page.getByLabel('Confirm password', { exact: true }).fill('fake-b3-detect-changed-password')
  await page.getByRole('button', { name: 'Change password', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Overview', exact: true })).toBeVisible()

  const installed: CatalogEntry[] = []
  const inventory = await allItems<CatalogEntry>(page.request, '/api/v1/catalog')
  await page.goto('/packages?tab=catalog')
  for (const name of packageNames) {
    const pending = page.waitForResponse(response => {
      const url = new URL(response.url())
      return url.pathname === '/api/v1/catalog' && url.searchParams.get('keyword') === name
    })
    await page.getByLabel('Search catalog', { exact: true }).fill(name)
    const response = await pending
    expect(response.ok(), await response.text()).toBe(true)
    const catalog = await response.json() as { items: CatalogEntry[] }
    const entry = inventory.find(item => item.name === name)
    expect(entry, `catalog entry for ${name}`).toBeDefined()
    await expect(page.locator('.catalog-card')).toHaveCount(catalog.items.length)
    const card = page.locator('.catalog-card').nth(catalog.items.findIndex(item => item.name === name))
    await expect(card).toHaveCount(1)
    const installation = page.waitForResponse(result => result.request().method() === 'POST' && new URL(result.url()).pathname === `/api/v1/catalog/${encodeURIComponent(entry!.id)}/install`)
    await card.getByRole('button', { name: 'Install', exact: true }).click()
    const result = await installation
    expect(result.ok(), await result.text()).toBe(true)
    await expect(card.getByText('Installed', { exact: true })).toBeVisible()
    installed.push(entry!)
  }
  expect(installed).toHaveLength(20)
  const output = resolve('../.cache/b3-detect/screenshots')
  await mkdir(output, { recursive: true })
  await page.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }))
  await expect.poll(() => page.evaluate(() => scrollY)).toBe(0)
  await page.screenshot({ path: resolve(output, '01-installed-catalog.png'), fullPage: true })

  const das = installed.find(entry => entry.name === 'das-apt')!
  const created = await page.request.post('/api/v1/devices', {
    data: {
      name: 'b3-das-smoke', packageName: das.name, packageVersion: das.version,
      config: { base_url: mockURL, tls_verify: true }, secrets: { api_key: mockKey },
      enabled: true, labels: { batch: 'b3-detect' },
    },
  })
  expect(created.ok(), await created.text()).toBe(true)
  const device = await created.json() as { id: number }
  expect(device.id).toBeGreaterThan(0)
  await page.goto('/data-search')
  await page.getByRole('button', { name: 'New query', exact: true }).click()
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('asset')
  await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption('host')
  await page.getByRole('textbox', { name: 'Search expression', exact: true }).fill('host_ip=192.0.2.61')
  await expect(page.getByText('Current state (collection time)', { exact: true })).toBeVisible()
  const searched = page.waitForResponse(response => response.url().endsWith('/data/searches') && response.request().method() === 'POST')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  const response = await searched
  expect(response.ok(), await response.text()).toBe(true)
  const search = await response.json() as SearchResult
  expect(search.rows.some(row => row.host_ip === '192.0.2.61' && row.source_device_id === device.id)).toBe(true)
  expect(search.sources).toHaveLength(1)
  expect(search.sources[0].status).toBe('ok')
  expect(search.sources.every(source => source.mappingErrors === 0)).toBe(true)
  await expect(page.locator('.ds-table').getByRole('cell', { name: '192.0.2.61', exact: true })).toBeVisible()
  expect(errors).toEqual([])
  await page.screenshot({ path: resolve(output, '02-das-assets.png'), fullPage: true })
  await writeFile(resolve('../.cache/b3-detect/browser-evidence.json'), JSON.stringify({ installed: installed.map(entry => entry.name), deviceId: device.id, search }, null, 2) + '\n')
})
