import { expect, test, type Page } from '@playwright/test'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

type Entry = { id: string; name: string; version: string; mock: string; verification: string; sources: string[] }
async function post<T>(page: Page, path: string, data: unknown): Promise<T> {
  const response = await page.request.post('/api/v1' + path, { data })
  expect(response.ok(), await response.text()).toBe(true)
  return response.json() as Promise<T>
}

test('C1 installs independently, probes devices and queries supported records', async ({ page }) => {
  const live: MockProcess[] = [], errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en')
    localStorage.setItem('secfabric-theme', 'light')
  })
  await post(page, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' })
  await post(page, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-c1-changed-password' })
  const catalog = await allItems<Entry>(page.request, '/api/v1/catalog')
  const cases = [
    { name: 'threatbook-tdp-v3-3-10', operation: 'expert_alert.list', input: { body: { condition: { time_from: 1791288000, time_to: 1791374400 }, page: { cur_page: 1, page_size: 20 } } }, hidden: 'pcap.download', signed: true },
    { name: 'threatbook-onesec-v2-8-2', operation: 'endpoint_alert.list', input: { body: { time_from: 1791288000, time_to: 1791374400, page: { cur_page: 1, page_size: 20 } } }, hidden: '', signed: true },
    { name: 'threatbook-onesandbox-v3', operation: 'file_report.read', input: { sha256: 'a'.repeat(64) }, hidden: 'file_report.download', signed: false },
  ]
  try {
    for (const sample of cases) {
      const entry = catalog.find(item => item.name === sample.name)!
      expect(entry).toBeTruthy()
      expect(entry.sources).toContain('flocks')
      expect(entry.verification).toBe('flocks')
      await post(page, `/catalog/${entry.id}/install`, {})
      const mock = await startMock(entry.mock, live)
      const secrets: Record<string, string> = { api_key: mock.credential }
      if (sample.signed) secrets.signing_secret = mock.credential
      const device = await post<{ id: number }>(page, '/devices', {
        name: `c1-${sample.name}`, packageName: entry.name, packageVersion: entry.version,
        config: { base_url: mock.url, tls_verify: true }, secrets, labels: { site: 'c1-test' },
      })
      const probe = await post<{ success: boolean }>(page, `/devices/${device.id}/probe`, {})
      expect(probe.success).toBe(true)
      const result = await post<{ data: { c1_fixture: string }; status: number }>(page, `/devices/${device.id}/operations/${sample.operation}/invoke`, { input: sample.input })
      expect(result.status).toBe(200)
      expect(result.data.c1_fixture).toBe(sample.operation)
      expect(JSON.stringify(result)).not.toContain(mock.credential)
      if (sample.hidden) {
        const hidden = await page.request.post(`/api/v1/devices/${device.id}/operations/${sample.hidden}/invoke`, { data: { input: {} } })
        expect(hidden.status()).toBe(404)
      }
      await page.goto(`/devices/${device.id}`)
      await expect(page.getByRole('heading', { name: `c1-${sample.name}`, exact: true })).toBeVisible()
    }
    const ngtip = catalog.find(item => item.name === 'threatbook-ngtip-v5')!
    expect(ngtip).toBeTruthy()
    await post(page, `/catalog/${ngtip.id}/install`, {})
    const ngtipMock = await startMock(ngtip.mock, live)
    const ngtipDevice = await post<{ id: number }>(page, '/devices', {
      name: 'c1-ngtip', packageName: ngtip.name, packageVersion: ngtip.version,
      config: { base_url: ngtipMock.url, tls_verify: true }, secrets: { api_key: ngtipMock.credential }, labels: { site: 'c1-test' },
    })
    const result = await post<{ rows: { cve_id: string; event_time: string }[]; sources: { status: string; mappingErrors: number }[] }>(page, '/data/searches', {
      kind: 'vulnerability', selector: { deviceIds: [ngtipDevice.id] },
      filter: { field: 'cve_id', op: 'eq', value: 'CVE-2026-12345' }, limit: 100,
    })
    expect(result.rows).toHaveLength(1)
    expect(result.rows[0].cve_id).toBe('CVE-2026-12345')
    expect(result.rows[0].event_time).toBeTruthy()
    expect(result.sources.every(source => source.status === 'ok' && source.mappingErrors === 0)).toBe(true)
    expect(JSON.stringify(result)).not.toContain(ngtipMock.credential)
    const missing = await post<{ rows: unknown[] }>(page, '/data/searches', {
      kind: 'vulnerability', selector: { deviceIds: [ngtipDevice.id] },
      filter: { field: 'cve_id', op: 'eq', value: 'CVE-2026-99999' }, limit: 100,
    })
    expect(missing.rows).toEqual([])
    const devices = await allItems<{ name: string }>(page.request, '/api/v1/devices')
    expect(devices.filter(device => device.name.startsWith('c1-'))).toHaveLength(4)
    await page.goto('/packages?tab=catalog')
    await page.getByLabel('Search catalog', { exact: true }).fill('threatbook-tdp-v3-3-10')
    await expect(page.locator('.catalog-card')).toHaveCount(1)
    await expect(page.locator('.catalog-card')).toContainText('TDP')
    expect(errors).toEqual([])
  } finally {
    await Promise.all(live.map(stopMock))
  }
})
