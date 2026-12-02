import { tmpdir } from "node:os";
import { test, expect, type Page } from '@playwright/test'
import { createServer } from 'node:http'
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { archive, capabilityID, packageName } from './fixture'

const csrf = { 'X-SF-CSRF': '1' }
const screenshotDir = resolve('../.cache/r4/screenshots')

test('custom package import, source links, generated/manual counts and active-only queries', async ({ page }) => {
  const directory = await mkdtemp(join(tmpdir(), 'secfabric-r4-browser-'))
  const server = createServer((request, response) => {
    if (request.method !== 'GET' || request.url !== '/logs') {
      response.writeHead(400); response.end(); return
    }
    response.writeHead(200, { 'Content-Type': 'application/json' })
    response.end(JSON.stringify({ items: [{ message: 'browser query fixture' }] }))
  })
  await new Promise<void>((done) => server.listen(0, '127.0.0.1', done))
  const address = server.address()
  if (!address || typeof address === 'string') throw new Error('Expected loopback TCP address')
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  try {
    await login(page)
    const imported = await page.request.post('/api/v1/packages/import', {
      headers: csrf,
      multipart: { file: { name: 'r4.sfpkg', mimeType: 'application/gzip', buffer: await archive(directory) } },
    })
    expect(imported.ok(), await imported.text()).toBeTruthy()
    const result = await imported.json()
    expect(result.tests).toMatchObject({ success: true, generated: 1, manual: 1 })
    const id = result.package.id
    const detail = await (await page.request.get('/api/v1/packages/' + id)).json()
    expect(detail.tests).toMatchObject({ generated: 1, manual: 1 })
    expect(detail.tests.cases[0].tags).toEqual(['generated'])
    const initial = await (await page.request.get('/api/v1/capabilities')).json()
    expect(initial.items.find((entry: { id: string }) => entry.id === capabilityID)).toMatchObject({
      sourcePackages: [{ id, name: packageName, version: '1.0.0' }], deviceCount: 0,
    })
    const saved = await page.request.post('/api/v1/devices', {
      headers: csrf,
      data: { name: 'r4-browser-device', packageName, packageVersion: '1.0.0', config: { base_url: `http://127.0.0.1:${address.port}` } },
    })
    expect(saved.ok(), await saved.text()).toBeTruthy()
    const deviceID = (await saved.json()).id
    await mkdir(screenshotDir, { recursive: true })
    const screenshots: string[] = []
    for (const language of ['en', 'zh-CN']) {
      for (const theme of ['light', 'dark']) {
        await page.goto('/')
        await page.evaluate(({ language, theme }) => {
          localStorage.setItem('secfabric-language', language)
          localStorage.setItem('secfabric-theme', theme)
        }, { language, theme })
        await page.goto('/capabilities')
        await expect.poll(() => page.locator('html').evaluate((element) => element.classList.contains('dark'))).toBe(theme === 'dark')
        await page.getByLabel(language === 'en' ? 'Search by name…' : '按名称搜索…', { exact: true }).fill(capabilityID)
        await expect(page.getByRole('heading', { name: language === 'en' ? 'Read test logs' : '查询测试日志', exact: true })).toBeVisible()
        const source = page.getByRole('link', { name: packageName + '@1.0.0', exact: true })
        await expect(source).toHaveAttribute('href', '/packages/' + id)
        screenshots.push(await capture(page, `${language}-${theme}-capability`))
        await source.click()
        await expect(page).toHaveURL(new RegExp('/packages/' + id + '$'))
        await page.getByRole('tab', { name: language === 'en' ? 'Test report' : '测试报告', exact: true }).click()
        await expect(page.getByText(language === 'en' ? 'Generated checks: 1' : '生成用例：1', { exact: true })).toBeVisible()
        await expect(page.getByText(language === 'en' ? 'Manual cases: 1' : '人工用例：1', { exact: true })).toBeVisible()
        await expect(page.getByText(language === 'en'
          ? 'Generated checks validate request construction only; business semantics remain unverified.'
          : '生成用例仅验证请求构造，业务语义尚未验证。', { exact: true })).toBeVisible()
        screenshots.push(await capture(page, `${language}-${theme}-test-report`))
        await page.goto('/query')
        await page.locator('#query-capability').selectOption(capabilityID)
        await page.getByRole('checkbox', { name: language === 'en' ? 'Select r4-browser-device' : '选择 r4-browser-device', exact: true }).check()
        await page.getByRole('button', { name: language === 'en' ? 'Run query' : '执行查询', exact: true }).click()
        await expect(page.locator('.summary-ok strong')).toHaveText('1')
        await expect(page.getByRole('table')).toContainText('browser query fixture')
      }
    }
    const disabled = await page.request.patch('/api/v1/packages/' + id, { headers: csrf, data: { status: 'disabled' } })
    expect(disabled.ok(), await disabled.text()).toBeTruthy()
    const capabilities = await (await page.request.get('/api/v1/capabilities')).json()
    expect(capabilities.items.some((entry: { id: string }) => entry.id === capabilityID)).toBe(false)
    await page.goto('/capabilities')
    await page.getByLabel('按名称搜索…', { exact: true }).fill(capabilityID)
    await expect(page.locator('.capability-item')).toHaveCount(0)
    const query = await page.request.post('/api/v1/query/capability', { headers: csrf, data: { capability: capabilityID, selector: { deviceIds: [deviceID] }, input: {} } })
    expect((await query.json()).code).toBe('SF_CAPABILITY_NOT_FOUND')
    expect(errors).toEqual([])
    await writeFile(resolve(screenshotDir, 'manifest.json'), JSON.stringify({ screenshots, pageErrors: errors }, null, 2))
  } finally {
    await new Promise<void>((done, reject) => server.close((error) => error ? reject(error) : done()))
    await rm(directory, { recursive: true, force: true })
  }
})

async function login(page: Page) {
  const authenticated = await page.request.post('/api/v1/auth/login', {
    data: { username: 'admin', password: 'fake-e2e-bootstrap-password' },
  })
  expect(authenticated.ok()).toBeTruthy()
  const changed = await page.request.post('/api/v1/auth/change-password', {
    headers: csrf, data: { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r4-browser-password' },
  })
  expect(changed.ok()).toBeTruthy()
}
async function capture(page: Page, name: string) {
  await page.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }))
  await expect.poll(() => page.evaluate(() => scrollY)).toBe(0)
  expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
  const path = resolve(screenshotDir, name + '.png')
  await page.screenshot({ path, fullPage: true, animations: 'disabled' })
  return path
}
