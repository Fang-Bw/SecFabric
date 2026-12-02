import { test, expect, type Page } from '@playwright/test'
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

// Real single-binary pages, with isolated fake accounts. Credentials stay in memory.
test('key pages in both languages, themes and desktop sizes', async ({ browser, request }) => {
  const output = resolve('../.cache/r1/screenshots')
  await mkdir(output, { recursive: true })
  async function post(path: string, data: object) {
    const response = await request.post('/api/v1' + path, { data })
    expect(response.ok(), path).toBeTruthy()
    return response.json()
  }
  await post('/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' })
  await post('/auth/change-password', {
    currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-visual-changed-password',
  })
  await post('/users', { username: 'visual.operator', displayName: 'Test Operator', email: 'operator@example.test', password: 'fake-visual-user-password' })
  await post('/auth/tokens', { name: 'Visual audit integration', scopes: ['audit:read'] })
  const { cookies } = await request.storageState()
  const translations = await readFile(resolve('src/lib/i18n.ts'), 'utf8')
  const keys = [...translations.matchAll(/['"]([a-zA-Z]+\.[\w.]+)['"]\s*:/g)].map((match) => match[1])
  const records: object[] = []

  const variants = [{ width: 1440, height: 900 }, { width: 1024, height: 768 }].flatMap((viewport) =>
    ['zh-CN', 'en'].flatMap((language) =>
      (['light', 'dark'] as const).map((theme) => ({ viewport, language, theme })),
    ),
  )
  for (const { viewport, language, theme } of variants) {
    const context = await browser.newContext({ viewport, colorScheme: theme, locale: language })
    await context.addInitScript(({ language, theme }) => {
      localStorage.setItem('secfabric-language', language)
      localStorage.setItem('secfabric-theme', theme)
    }, { language, theme })
    const page = await context.newPage()
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))
    page.on('console', (message) => { if (message.type() === 'error') errors.push(message.text()) })
    const en = language === 'en'
    async function capture(name: string) {
      await page.evaluate(() => document.fonts.ready)
      await expect(page.locator('html')).toHaveAttribute('lang', language)
      expect(await page.locator('html').evaluate((element) => element.classList.contains('dark'))).toBe(theme === 'dark')
      const geometry = await inspect(page, keys)
      const filename = `${viewport.width}x${viewport.height}-${language}-${theme}-${name}.png`
      await page.screenshot({ path: resolve(output, filename), animations: 'disabled' })
      records.push({ filename, language, theme, viewport, ...geometry, errors: [...errors] })
      await writeFile(resolve(output, 'manifest.json'), JSON.stringify(records, null, 2))
      expect(geometry.documentOverflow, filename).toBeLessThanOrEqual(1)
      expect(geometry.exposedKeys, filename).toEqual([])
      expect(errors, filename).toEqual([])
      for (const container of geometry.scrollContainers.filter((item) => item.className.includes('dialog-content'))) {
        expect(container.scrollWidth - container.width, 'Dialog content fits horizontally').toBeLessThanOrEqual(1)
      }
      for (const label of await page.locator('.permission-label > span').allTextContents()) {
        expect(label).not.toMatch(/^(Other permission|其他权限|permissionLabel\.)/)
      }
      if (name === 'users') {
        for (const table of geometry.scrollContainers) {
          expect(table.scrollWidth - table.width, 'User row actions fit the viewport').toBeLessThanOrEqual(1)
        }
      }
    }
    try {
      await page.goto('/login')
      await expect(page.getByRole('button', { name: en ? 'Sign in' : '登录', exact: true })).toBeVisible()
      await capture('login')
      await context.addCookies(cookies)
      await page.goto('/')
      await expect(page.locator('.welcome-card')).toBeVisible()
      await capture('home')
      await page.goto('/users')
      await expect(page.getByRole('link', { name: 'visual.operator', exact: true })).toBeVisible()
      await capture('users')
      await page.goto('/roles')
      await page.getByRole('row').filter({ has: page.getByText('admin', { exact: true }) }).getByRole('button', { name: en ? 'View' : '查看', exact: true }).click()
      const fonts = await page.locator('.dialog-content').evaluate((element) => {
        const input = getComputedStyle(element.querySelector('input')!)
        const textarea = getComputedStyle(element.querySelector('textarea')!)
        return { inputFamily: input.fontFamily, textareaFamily: textarea.fontFamily, inputWeight: input.fontWeight, textareaWeight: textarea.fontWeight }
      })
      expect(fonts.textareaFamily, 'Description uses the same font as other controls').toBe(fonts.inputFamily)
      expect(fonts.textareaWeight).toBe('400')
      expect(fonts.inputWeight).toBe('400')
      await expect(page.getByRole('checkbox', { name: /audit:read/, exact: true })).toBeVisible()
      await page.locator('.dialog-content').evaluate((element) => { element.scrollTop = 0 })
      await expect(page.locator('.permission-label')).toHaveCount(21)
      for (const permission of ['dispatch:read', 'dispatch:write', 'dispatch:execute']) {
        await expect(page.getByRole('checkbox', { name: new RegExp(permission), exact: true })).toBeChecked()
      }
      await expect(page.getByRole('checkbox', { name: /data:search/, exact: true })).toBeVisible()
      await capture('roles-matrix')
      await page.locator('.dialog-content').evaluate((element) => { element.scrollTop = element.scrollHeight })
      await capture('roles-matrix-bottom')
      await page.goto('/tokens')
      await expect(page.getByRole('cell', { name: 'Visual audit integration', exact: true })).toBeVisible()
      await capture('tokens')
      await page.getByRole('button', { name: 'Visual audit integration', exact: true }).click()
      await expect(page.getByRole('dialog').getByText(en ? 'Read audit log' : '查看审计日志', { exact: true })).toBeVisible()
      await capture('token-detail')
      await page.goto('/profile')
      await expect(page.getByRole('button', { name: en ? 'Create token' : '创建 Token', exact: true })).toBeVisible()
      await capture('profile')
      await page.locator('[aria-labelledby="my-permissions"]').evaluate((element) => element.scrollIntoView({ block: 'start' }))
      await expect(page.locator('.permissions-card li').last()).toBeInViewport()
      await capture('profile-permissions')
      await page.getByRole('button', { name: en ? 'Create token' : '创建 Token', exact: true }).click()
      await expect(page.getByRole('dialog').getByRole('checkbox', { name: /audit:read/ })).toBeVisible()
      await page.locator('.dialog-content').evaluate((element) => { element.scrollTop = 0 })
      await capture('token-editor')
      await page.locator('.dialog-content').evaluate((element) => { element.scrollTop = element.scrollHeight })
      await capture('token-editor-bottom')
      await page.goto('/audit')
      await page.getByRole('button', { name: en ? 'Verify chain' : '校验审计链', exact: true }).click()
      await expect(page.getByRole('status')).toContainText(en ? 'Chain intact' : '审计链完整')
      await capture('audit')
      await page.keyboard.press('ControlOrMeta+k')
      await expect(page.locator('.command-search input')).toBeFocused()
      await capture('command')
    } finally {
      await context.close()
    }
  }
  expect(records).toHaveLength(104)
})

async function inspect(page: Page, keys: string[]) {
  return page.evaluate((knownKeys) => {
    const text = document.body.innerText
    const exposedKeys = knownKeys.filter((key) => text.split(/\s+/).includes(key))
    return {
      documentOverflow: document.documentElement.scrollWidth - window.innerWidth,
      exposedKeys,
      scrollContainers: [...document.querySelectorAll<HTMLElement>('.dialog-content, .table-scroll')].map((element) => ({
        className: element.className,
        width: element.clientWidth,
        scrollWidth: element.scrollWidth,
        height: element.clientHeight,
        scrollHeight: element.scrollHeight,
      })),
    }
  }, keys)
}
