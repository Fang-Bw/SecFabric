// Chromium assertions against the very same fresh REST acceptance instance.
import { chromium, expect } from '@playwright/test'
import assert from 'node:assert/strict'
import { readFile, mkdir, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import process from 'node:process'
import { apiJSON } from './api.mjs'
import { captureFullPage } from '../e2e-support/capture.mjs'

const manifest = JSON.parse(await readFile(process.argv[2], 'utf8'))
const origin = new URL(manifest.origin)
assert.equal(origin.hostname, '127.0.0.1')
assert.ok(Number(origin.port) >= 1024 && ![8080, 8081, 8082, 8083].includes(Number(origin.port)))
assert.deepEqual([...new Set(manifest.selections.map(s => s.group))].sort(), ['cloud', 'demo', 'intelligence', 'open-source', 'operations', 'security'])
const directory = resolve('docs/rounds/assets/r17')
await mkdir(directory, { recursive: true })
const browser = await chromium.launch()
const observations = []
try {
  const context = await browser.newContext({ baseURL: manifest.origin, viewport: { width: 1440, height: 1000 }, timezoneId: 'UTC' })
  await context.addInitScript(() => {
    globalThis.localStorage.setItem('secfabric-language', 'en')
    globalThis.localStorage.setItem('secfabric-theme', 'light')
  })
  // No remote browser requests, including redirects or third-party assets.
  await context.route('**/*', route => new URL(route.request().url()).origin === origin.origin ? route.continue() : route.abort())
  await apiJSON(context.request, 'POST', '/api/v1/auth/login', { username: 'admin', password: 'fake-r17-changed-password' })
  const page = await context.newPage()
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  page.on('console', message => { if (message.type() === 'error') errors.push(message.text()) })
  const devicePage = await apiJSON(context.request, 'GET', '/api/v1/devices?pageSize=200')
  const catalog = await apiJSON(context.request, 'GET', '/api/v1/catalog?pageSize=200')
  for (const selection of manifest.selections) {
    const device = devicePage.items.find(d => d.id === selection.deviceId)
    assert.ok(device)
    await page.goto('/data-search')
    await page.getByRole('button', { name: 'New query', exact: true }).click()
    await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption(selection.request.kind)
    if (selection.group === 'operations') {
      await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption('business')
      await expect(page.getByText('Current state (collection time)', { exact: true }).first()).toBeVisible()
    }
    // All subtypes retain multiple datasets for the representative HIDS device.
    await page.locator('.field').filter({ has: page.getByText('Devices', { exact: true }) }).getByRole('button').click()
    const chooser = page.getByRole('dialog')
    await expect(chooser.getByText(device.name, { exact: true })).toHaveCount(1)
    await chooser.getByRole('checkbox', { name: 'Select ' + device.name, exact: true }).check()
    await chooser.getByRole('button', { name: 'Confirm', exact: true }).click()
    if (Object.keys(selection.request.filter ?? {}).length) {
      const parsed = await apiJSON(context.request, 'POST', '/api/v1/data/parse', { kind: selection.request.kind, filter: selection.request.filter })
      assert.ok(parsed.representable)
      await page.locator('.ds-search-input input').fill(parsed.q)
    }
    const time = page.getByRole('combobox', { name: 'Time range', exact: true })
    if (await time.count()) {
      await page.getByRole('button', { name: 'Custom absolute range', exact: true }).click()
      await page.getByLabel('From', { exact: true }).fill(selection.request.time.earliest.slice(0, 16))
      await page.getByLabel('To', { exact: true }).fill(selection.request.time.latest.slice(0, 16))
      await page.getByRole('dialog').getByRole('button', { name: 'Confirm', exact: true }).click()
    }
    const pending = page.waitForResponse(r => r.url().endsWith('/data/searches') && r.request().method() === 'POST')
    await page.getByRole('button', { name: 'Search', exact: true }).click()
    const response = await pending
    assert.ok(response.ok())
    const sent = response.request().postDataJSON()
    assert.equal(sent.kind, selection.request.kind)
    if (selection.group === 'operations') assert.deepEqual(sent.dataTypes, ['business'])
    assert.deepEqual(sent.selector.deviceIds, [device.id])
    if (Object.keys(selection.request.filter ?? {}).length) assert.ok(sent.q?.length || Object.keys(sent.filter ?? {}).length)
    const result = await response.json()
    assert.ok(result.basis.matched > 0, selection.package + ': empty UI search')
    assert.ok(result.sources.every(s => s.deviceId === device.id && s.status === 'ok' && s.mappingErrors === 0))
    await expect(page.locator('.ds-table tbody tr').first()).toBeVisible()
    await expect(page.locator('.ds-source')).toHaveCount(1)
    assert.equal(await page.evaluate(() => globalThis.document.documentElement.scrollWidth > globalThis.innerWidth), false)
    await captureFullPage(page, resolve(directory, selection.group + '-search.png'))
    await page.locator('.ds-source').click()
    for (const source of result.sources) await expect(page.getByRole('dialog').getByText(source.dataset, { exact: true })).toBeVisible()
    await captureFullPage(page, resolve(directory, selection.group + '-datasets.png'))
    await page.keyboard.press('Escape')
    await page.goto('/packages?tab=catalog')
    await page.getByRole('combobox', { name: 'Group', exact: true }).selectOption(selection.group)
    await page.getByRole('textbox', { name: 'Search catalog', exact: true }).fill(selection.package)
    const card = page.locator('.catalog-card')
    await expect(card).toHaveCount(1)
    const entry = catalog.items.find(p => p.id === selection.package)
    // Cards use the catalog product title plus its normalized product version.
    // The package displayName may intentionally describe a broader version line.
    await expect(card.getByRole('heading', { level: 2 })).toContainText(entry.product.title.en)
    await card.getByRole('button', { name: /View/ }).click()
    const contents = page.getByRole('dialog').locator('.package-contents')
    await expect(contents).toBeVisible()
    for (const dataset of entry.datasets) await expect(contents).toContainText(dataset.id)
    for (const capability of entry.support.capabilities) await expect(contents).toContainText(capability.id)
    assert.equal(await page.evaluate(() => globalThis.document.documentElement.scrollWidth > globalThis.innerWidth), false)
    await captureFullPage(page, resolve(directory, selection.group + '-catalog.png'))
    await page.keyboard.press('Escape')
    observations.push({ group: selection.group, package: selection.package, rows: result.basis.matched, datasets: result.sources.map(s => s.dataset), sourceButtons: 1, overflow: false })
    console.log('PASS Chromium group ' + selection.group)
  }
  assert.deepEqual(errors, [])
  await writeFile(resolve(directory, 'checks.json'), JSON.stringify({ observations, pageErrors: errors }, null, 2) + '\n')
} finally {
  await browser.close()
}
