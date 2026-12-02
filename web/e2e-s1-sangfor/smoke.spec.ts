import { expect, test } from '@playwright/test'
import { allItems } from '../e2e-support/catalog-fleet'
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock'

type Entry = { id: string; name: string; version: string }
const names = ['sangfor-edr', 'sangfor-xdr-v2-2', 'sangfor-af-v8-0-106', 'sangfor-xdr-apps-api', 'sangfor-xdr-v2-0-45', 'sangfor-sip', 'sangfor-af-v8-0-35r1', 'sangfor-af-v8-0-45', 'sangfor-af-v8-0-48', 'sangfor-af-v8-0-85', 'sangfor-af-v8-0-95', 'sangfor-atrust-v3']
const mocks: MockProcess[] = []
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)) })

test('S1 catalog, independent probes, paged EDR and XDR alerts and secret boundaries', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  await page.goto('/login')
  await page.getByLabel('Username', { exact: true }).fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page).toHaveURL(/\/change-password$/)
  await page.getByLabel('Current password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByLabel('New password', { exact: true }).fill('fake-s1-changed-password')
  await page.getByLabel('Confirm password', { exact: true }).fill('fake-s1-changed-password')
  await page.getByRole('button', { name: 'Change password', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Overview', exact: true })).toBeVisible()
  const catalog = await allItems<Entry>(page.request, '/api/v1/catalog')
  expect(catalog.some(item => ['sangfor-af', 'sangfor-edr-webcli', 'sangfor-xdr'].includes(item.name))).toBe(false)
  for (const name of names) {
    const entry = catalog.find(item => item.name === name)
    expect(entry, name).toBeDefined()
    const installed = await page.request.post(`/api/v1/catalog/${encodeURIComponent(entry!.id)}/install`, { data: {} })
    expect(installed.ok(), await installed.text()).toBe(true)
  }
  let edrID = 0
  let xdrID = 0
  for (const [category, name] of [['edr', names[0]], ['ndr', names[1]], ['firewall', names[2]]]) {
    const mock = await startMock(`${category}/${name}`, mocks)
    const entry = catalog.find(item => item.name === name)!
    const config: Record<string, unknown> = { base_url: mock.url, tls_verify: true }
    const secrets: Record<string, unknown> = {}
    if (category === 'edr') { config.username = 'fixture-user'; secrets.cookie = `session=${mock.credential}`; secrets.login_token = mock.credential }
    if (category === 'ndr') { config.access_key = 'fake-s1-access'; secrets.secret_key = mock.credential }
    if (category === 'firewall') { secrets.username = 'fixture-user'; secrets.password = mock.credential }
    const created = await page.request.post('/api/v1/devices', { data: {
      name: `s1-${name}`, packageName: name, packageVersion: entry.version, config, secrets,
      enabled: true, labels: { batch: 's1-sangfor' },
    } })
    expect(created.ok(), await created.text()).toBe(true)
    const device = await created.json() as { id: number }
    if (category === 'edr') edrID = device.id
    if (category === 'ndr') xdrID = device.id
    const probe = await page.request.post(`/api/v1/devices/${device.id}/probe`, { data: {} })
    expect(probe.ok(), await probe.text()).toBe(true)
    expect((await probe.json() as { success: boolean }).success).toBe(true)
    expect(await probe.text()).not.toContain(mock.credential)
  }
  const devices = await allItems<{ id: number }>(page.request, '/api/v1/devices')
  expect(devices.some(device => device.id === edrID)).toBe(true)
  await page.goto('/data-search')
  await page.getByRole('button', { name: 'New query', exact: true }).click()
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('alert')
  await page.getByRole('textbox', { name: 'Search expression', exact: true }).fill('host_ip=192.0.2.43')
  const response = page.waitForResponse(res => res.url().endsWith('/data/searches') && res.request().method() === 'POST')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  const result = await response
  expect(result.ok(), await result.text()).toBe(true)
  const data = await result.json() as { id: string; rows: { source_device_id: number; alert_name: string; event_time: string; 'x-sangfor.first_seen'?: string }[]; sources: { status: string; mappingErrors: number }[]; basis: { matched: number } }
  expect(data.rows.some(row => row.source_device_id === edrID)).toBe(true)
  expect(data.basis.matched).toBe(73)
  const events = await page.request.get(`/api/v1/data/searches/${encodeURIComponent(data.id)}/events?page=1&pageSize=100`)
  expect(events.ok(), await events.text()).toBe(true)
  const allRows = (await events.json() as { rows: typeof data.rows }).rows
  expect(allRows).toHaveLength(73)
  const xdrRows = allRows.filter(row => row.source_device_id === xdrID)
  expect(xdrRows).toHaveLength(21)
  expect(xdrRows.every(row => row.alert_name === 'Fixture XDR alert' && Date.parse(row.event_time) > Date.parse(row['x-sangfor.first_seen']!))).toBe(true)
  expect(data.sources.every(source => source.status === 'ok' && source.mappingErrors === 0)).toBe(true)
  for (const mock of mocks) {
    expect(await result.text()).not.toContain(mock.credential)
    expect(await events.text()).not.toContain(mock.credential)
  }
  await expect(page.locator('.ds-table').getByRole('cell', { name: '192.0.2.43', exact: true }).first()).toBeVisible()
  await page.getByRole('button', { name: 'Next', exact: true }).click()
  await expect(page.locator('.ds-table').getByRole('cell', { name: 'Fixture XDR alert', exact: true }).first()).toBeVisible()
  expect(errors).toEqual([])
})
