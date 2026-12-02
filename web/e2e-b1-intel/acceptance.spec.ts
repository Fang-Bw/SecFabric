import { expect, test, type Page } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
import { resolve } from 'node:path'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'
import { allItems } from '../e2e-support/catalog-fleet'

type Entry = { id: string; name: string; version: string; mock: string; sources: string[]; classification: { confirmed: number; totalReadonly: number } }
async function post<T>(page: Page, path: string, data: unknown): Promise<T> {
  const response = await page.request.post('/api/v1' + path, { data })
  expect(response.ok(), await response.text()).toBeTruthy()
  return response.json() as Promise<T>
}
const names = [
  'threatbook-cloudapi-v3', 'threatbook-tip-v4', 'threatbook-ngtip-v5', 'threatbook-tdp', 'threatbook-claudsandbox-v3', 'threatbook-hfish',
  'tencent-tix-saas', 'qianxin-hunter-public', 'qianxin-hunter-v23-1', 'chaitin-cloudatlas', 'chaitin-dsensor-vds-s-h-40-25-07-001',
  'cisa-kev-v1', 'nist-nvd-v2', 'first-epss-v1', 'alienvault-otx-v1', 'misp-misp', 'filigran-opencti', 'crowdsec-security-engine', 'shodan-internetdb-v1', 'fofa-network-space-mapper', 'thehive-cortex',
]
test('B1 catalog installation, device creation, IOC retrieval and capability query', async ({ page }) => {
  const mocks: MockProcess[] = [], errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); localStorage.setItem('secfabric-theme', 'light') })
  await post(page, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' })
  await post(page, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-b1-e2e-changed-password' })
  const catalog = { items: await allItems<Entry>(page.request, '/api/v1/catalog') }
  try {
    for (const name of names) {
      const entry = catalog.items.find(item => item.name === name)
      expect(entry, name).toBeTruthy()
      expect(entry!.sources).toContain('octobus')
      expect(entry!.classification.confirmed).toBe(entry!.classification.totalReadonly)
      const installed = await post<{ unclassifiedCount: number }>(page, '/catalog/' + entry!.id + '/install', {})
      expect(installed.unclassifiedCount).toBe(0)
    }
    const shodan = catalog.items.find(item => item.name === 'shodan-internetdb-v1')!
    const mock = await startMock(shodan.mock, mocks)
    expect([8080, 8081, 8082, 8083]).not.toContain(Number(new URL(mock.url).port))
    const device = await post<{ id: number }>(page, '/devices', { name: 'b1-shodan', packageName: shodan.name, packageVersion: shodan.version, config: { base_url: mock.url, probe_target: '192.0.2.91', tls_verify: true }, secrets: {}, labels: { batch: 'b1-intel' } })
    await page.goto('/devices/' + device.id)
    await expect(page.getByRole('heading', { name: 'b1-shodan', exact: true })).toBeVisible()
    const queried = await post<{ summary: { ok: number; failed: number } }>(page, '/query/capability', { capability: 'x-shodan.ip.lookup', selector: { deviceIds: [device.id] }, input: { ip: '192.0.2.91' } })
    expect(queried.summary).toMatchObject({ ok: 1, failed: 0 })
    const result = await post<{ rows: { ioc_value: string }[]; sources: { status: string; mappingErrors: number }[] }>(page, '/data/searches', { kind: 'intel', selector: { deviceIds: [device.id] }, filter: { field: 'ioc_value', op: 'eq', value: '192.0.2.91' }, limit: 100 })
    expect(result.rows).toHaveLength(1)
    expect(result.rows[0].ioc_value).toBe('192.0.2.91')
    expect(result.sources.every(source => source.status === 'ok' && source.mappingErrors === 0)).toBeTruthy()
    await page.goto('/packages?tab=catalog')
    await page.getByLabel('Search catalog', { exact: true }).fill(shodan.name)
    await expect(page.locator('.catalog-card')).toHaveCount(1)
    await expect(page.locator('.catalog-card')).toContainText('OctoBus requests verified')
    expect(errors).toEqual([])
    expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
    await mkdir(resolve('../.cache/b1-intel/screenshots'), { recursive: true })
    await page.screenshot({ path: resolve('../.cache/b1-intel/screenshots/catalog.png'), fullPage: true })
  } finally { await Promise.all(mocks.map(stopMock)) }
})
