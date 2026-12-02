import { expect, test, type Page } from '@playwright/test'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

type Entry = { id: string; name: string; version: string; mock: string; productVersions: string }
type Device = { id: number }
type Sample = { name: string; operation: string; input: Record<string, unknown>; auth: 'signed' | 'key' | 'onesig'; hidden?: string }
const samples: Sample[] = [
  { name: 'threatbook-tdp', operation: 'compromised_host.list', input: {}, auth: 'signed' },
  { name: 'threatbook-tdp-v3-3-10', operation: 'expert_alert.list', input: { body: {} }, auth: 'signed', hidden: 'pcap.download' },
  { name: 'threatbook-onesec-v2-8-2', operation: 'endpoint_alert.list', input: { body: {} }, auth: 'signed' },
  { name: 'threatbook-onesandbox-v3', operation: 'file_report.read', input: { sha256: 'a'.repeat(64) }, auth: 'key', hidden: 'file_report.download' },
  { name: 'threatbook-ngtip-v5', operation: 'vulnerability.search', input: { vuln_id: 'CVE-2026-12345', limit: 20 }, auth: 'key' },
  { name: 'threatbook-onesig-v2-5-3-20250710', operation: 'inbound_blacklist.list', input: {}, auth: 'onesig' },
  { name: 'threatbook-onesig-v2-5-3-20260321', operation: 'inbound_blacklist.list', input: {}, auth: 'onesig' },
]
async function post<T>(page: Page, path: string, data: unknown): Promise<T> {
  const response = await page.request.post('/api/v1' + path, { data })
  expect(response.ok(), await response.text()).toBe(true)
  return response.json() as Promise<T>
}

test('S1 catalog installs all seven identities and preserves readable data', async ({ page }) => {
  const live: MockProcess[] = [], errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    localStorage.setItem('secfabric-language', 'en')
    localStorage.setItem('secfabric-theme', 'light')
  })
  await post(page, '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' })
  await post(page, '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-s1-changed-password' })
  const catalog = await allItems<Entry>(page.request, '/api/v1/catalog')
  for (const obsolete of ['threatbook-tdp-host', 'onesig-v2-5-3-d20250710', 'onesig-v2-5-3-d20260321']) {
    expect(catalog.some(item => item.name === obsolete)).toBe(false)
  }
  try {
    for (const sample of samples) {
      const entry = catalog.find(item => item.name === sample.name)
      expect(entry, sample.name).toBeTruthy()
      await post(page, `/catalog/${entry!.id}/install`, {})
      const mock = await startMock(entry!.mock, live)
      const secrets: Record<string, string> = { api_key: mock.credential }
      const config: Record<string, unknown> = { base_url: mock.url, tls_verify: true }
      if (sample.auth === 'signed') secrets.signing_secret = mock.credential
      if (sample.auth === 'onesig') {
        secrets.api_key = 'fake-mock-api-key'
        secrets.api_secret = mock.credential
        secrets.password = mock.credential
        config.username = 'demo'
        config.interface_verified = true
      }
      const device = await post<Device>(page, '/devices', {
        name: `s1-${sample.name}`, packageName: entry!.name, packageVersion: entry!.version,
        config, secrets, labels: { site: 's1-test' },
      })
      const probe = await post<{ success: boolean }>(page, `/devices/${device.id}/probe`, {})
      expect(probe.success, sample.name).toBe(true)
      const result = await post<{ data: unknown; status: number }>(page, `/devices/${device.id}/operations/${sample.operation}/invoke`, { input: sample.input })
      expect(result.status).toBe(200)
      expect(result.data).not.toBeNull()
      expect(JSON.stringify(result)).not.toContain(mock.credential)
      if (sample.hidden) {
        const response = await page.request.post(`/api/v1/devices/${device.id}/operations/${sample.hidden}/invoke`, { data: { input: {} } })
        expect(response.status()).toBe(404)
      }
      if (sample.name === 'threatbook-ngtip-v5') {
        const result = await post<{ rows: { cve_id: string }[]; sources: { status: string; mappingErrors: number }[] }>(page, '/data/searches', {
          kind: 'vulnerability', selector: { deviceIds: [device.id] }, filter: { field: 'cve_id', op: 'eq', value: 'CVE-2026-12345' }, limit: 100,
        })
        expect(result.rows).toHaveLength(1)
        expect(result.rows[0].cve_id).toBe('CVE-2026-12345')
        expect(result.sources.every(source => source.status === 'ok' && source.mappingErrors === 0)).toBe(true)
      }
      await page.goto(`/devices/${device.id}`)
      await expect(page.getByRole('heading', { name: `s1-${sample.name}`, exact: true })).toBeVisible()
    }
    const devices = await allItems<{ name: string }>(page.request, '/api/v1/devices')
    expect(devices.filter(device => device.name.startsWith('s1-'))).toHaveLength(7)
    await page.goto('/packages?tab=catalog')
    await page.getByLabel('Search catalog', { exact: true }).fill('threatbook-onesig')
    await expect(page.locator('.catalog-card')).toHaveCount(2)
    expect(errors).toEqual([])
  } finally {
    await Promise.all(live.map(stopMock))
  }
})
