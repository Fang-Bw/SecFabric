import { test, expect } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
import { resolve } from 'node:path'
import { sourceCatalog } from '../e2e-support/catalog-fleet'

test('R16a one source per device retains every dataset in details', async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'))
  for (const [route, data] of [
    ['login', { username: 'admin', password: 'fake-e2e-bootstrap-password' }],
    ['change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r16a-changed-password' }],
  ] as const) expect((await page.request.post('/api/v1/auth/' + route, { data })).ok()).toBeTruthy()
  const devices = await (await page.request.get('/api/v1/devices?pageSize=100')).json()
  const device = devices.items.find((d: { packageName: string }) => d.packageName === 'qingteng-hids-v5')
  expect(device).toBeTruthy()
  await page.goto('/data-search')
  await page.getByRole('button', { name: 'New query', exact: true }).click()
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption('event')
  await page.locator('.field').filter({ has: page.getByText('Devices', { exact: true }) }).getByRole('button').click()
  const selector = page.getByRole('dialog')
  await expect(selector.getByText(device.name, { exact: true })).toHaveCount(1)
  await selector.getByRole('checkbox', { name: 'Select ' + device.name, exact: true }).check()
  await selector.getByRole('button', { name: 'Confirm', exact: true }).click()
  const response = page.waitForResponse(r => r.url().endsWith('/data/searches') && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  const result = await (await response).json()
  const datasets = result.sources.filter((s: { deviceId: number }) => s.deviceId === device.id)
  expect(datasets.length).toBeGreaterThan(1)
  await mkdir(resolve('../.cache/r16a-tags/screenshots'), { recursive: true })
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/source-current.png'), fullPage: true })
  const source = page.locator('.ds-source').filter({ has: page.getByText(device.name, { exact: true }) })
  await expect(source).toHaveCount(1)
  await page.locator('.ds-sources').screenshot({ path: resolve('../.cache/r16a-tags/screenshots/source-summary-en.png'), animations: 'disabled' })
  await source.click()
  await expect(page.getByRole('dialog').getByText(device.name, { exact: true })).toHaveCount(1)
  for (const dataset of datasets) await expect(page.getByRole('dialog').getByText(dataset.dataset, { exact: true })).toBeVisible()
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/source-detail-en.png'), animations: 'disabled' })
})

test('R16a grouped catalog, canonical names and readable package contents', async ({ page }) => {
  const login = await page.request.post('/api/v1/auth/login', { data: { username: 'admin', password: 'fake-e2e-bootstrap-password' } })
  if (login.ok()) {
    expect((await page.request.post('/api/v1/auth/change-password', { data: { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r16a-changed-password' } })).ok()).toBeTruthy()
  } else {
    expect((await page.request.post('/api/v1/auth/login', { data: { username: 'admin', password: 'fake-r16a-changed-password' } })).ok()).toBeTruthy()
  }
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => {
    if (!localStorage.getItem('secfabric-language')) localStorage.setItem('secfabric-language', 'zh-CN')
    if (!localStorage.getItem('secfabric-theme')) localStorage.setItem('secfabric-theme', 'light')
  })
  const catalogResponse = await page.request.get('/api/v1/catalog?pageSize=200')
  expect(catalogResponse.ok()).toBeTruthy()
  const catalog = await catalogResponse.json()
  expect(catalog.items.map((item: { name: string }) => item.name).sort()).toEqual(sourceCatalog.map(item => item.name).sort())
  const titles: Record<string, { zh: string; en: string }> = {
    'cloud-assets': { zh: '云资产', en: 'Cloud assets' },
    observability: { zh: '可观测性', en: 'Observability' },
    'public-intelligence': { zh: '公共威胁情报', en: 'Public threat intelligence' },
    demo: { zh: '演示数据', en: 'Demo data' },
    cmdb: { zh: 'CMDB', en: 'CMDB' },
    itsm: { zh: 'ITSM / 工单', en: 'ITSM / Tickets' },
  }
  for (const item of catalog.items) {
    expect(item.tagTitles).toEqual(Object.fromEntries(item.tags.map((tag: string) => [tag, titles[tag]])))
    for (const tag of item.tags) expect(Object.keys(titles)).toContain(tag)
  }
  await page.goto('/packages?tab=catalog')
  await expect(page.getByRole('heading', { name: '安全厂商', exact: true })).toBeVisible()
  const groups = page.getByRole('combobox', { name: '分组', exact: true })
  await expect(groups.locator('option')).toHaveText(['全部', '安全厂商', '云厂商', '开源与通用数据源', '运维与流程（CMDB / ITSM）', '公共情报服务', '内置演示'])
  const vendors = page.getByRole('combobox', { name: '厂商', exact: true })
  await expect(vendors.locator('option[value="qianxin"]')).toHaveText('奇安信（QiAnXin）')
  expect(await vendors.locator('option').allTextContents()).not.toContain('绿盟')
  await mkdir(resolve('../.cache/r16a-tags/screenshots'), { recursive: true })
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/catalog-groups-zh.png'), animations: 'disabled' })
  for (const group of ['cloud', 'open-source', 'operations', 'intelligence', 'demo']) {
    await groups.selectOption(group)
    await expect(page.locator('.catalog-group')).toHaveCount(1)
  }
  await groups.selectOption('intelligence')
  await expect(page.getByText('公共威胁情报', { exact: true }).first()).toBeVisible()
  await expect(page.locator('.catalog-badges').filter({ hasText: /B[1-5]-|b[1-5]-|S1-|c[0-9]-|需求清单|native|json-rpc|preissued-session/ })).toHaveCount(0)
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/catalog-tags-zh.png'), animations: 'disabled' })
  await groups.selectOption('')
  await page.getByLabel('搜索包目录', { exact: true }).fill('sangfor-af-v8-0-85')
  const card = page.locator('.catalog-card')
  await expect(card).toHaveCount(1)
  await expect(card.getByRole('heading', { name: '下一代防火墙 AF v8.0.85', exact: true })).toBeVisible()
  await expect(card.locator('.package-contents')).toContainText('只读')
  await expect(card.locator('.package-contents')).toContainText('写入')
  await expect(card.locator('.package-contents')).toContainText('network.block_ip')
  await card.getByRole('button', { name: /查看/ }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.locator('.package-contents')).toContainText('network.block_ip')
  await expect(dialog.locator('.package-contents')).toContainText('事件')
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/catalog-detail-zh.png'), animations: 'disabled' })
  await page.keyboard.press('Escape')
  const packages = await (await page.request.get('/api/v1/packages?pageSize=200')).json()
  const installed = packages.items.find((p: { name: string }) => p.name === 'sangfor-af-v8-0-85')
  expect(installed).toBeTruthy()
  await page.goto('/packages/' + installed.id)
  await expect(page.locator('.package-contents')).toContainText('network.block_ip')
  await expect(page.locator('.package-contents')).toContainText('写入')
  await expect(page.locator('.package-contents')).toContainText('事件')
  await page.evaluate(() => localStorage.setItem('secfabric-theme', 'dark'))
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/installed-contents-zh-dark.png'), fullPage: true })
  await page.evaluate(() => localStorage.setItem('secfabric-language', 'en'))
  await page.goto('/packages?tab=catalog')
  await expect(page.getByRole('heading', { name: 'Security vendors', exact: true })).toBeVisible()
  await page.getByRole('textbox', { name: 'Search catalog', exact: true }).fill('sangfor-af-v8-0-85')
  await expect(page.locator('.catalog-card').getByRole('heading', { level: 2 })).toHaveText('AF v8.0.85')
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/catalog-en-dark.png'), fullPage: true })
  await page.getByRole('textbox', { name: 'Search catalog', exact: true }).fill('nist-nvd-v2')
  await expect(page.locator('.catalog-card')).toHaveCount(1)
  await expect(page.locator('.catalog-card').getByText('Public threat intelligence', { exact: true })).toBeVisible()
  await page.locator('.catalog-card').getByRole('button', { name: /View/ }).click()
  await expect(page.getByRole('dialog').getByText('Public threat intelligence', { exact: true })).toBeVisible()
  await page.screenshot({ path: resolve('../.cache/r16a-tags/screenshots/catalog-tags-en-dark.png'), animations: 'disabled' })
  expect(errors).toEqual([])
})
