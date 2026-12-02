import { test, expect } from '@playwright/test'
import { mkdir, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

test('R3 all new pages: light/dark × zh/en × 1440/1024', async ({ page }) => {
  const review = process.env.SF_R3_CLAUDE_REVIEW === '1'
  const directory = resolve(
    '../.cache/r3/screenshots',
    review ? 'claude-review' : '.',
  )
  await mkdir(directory, { recursive: true })
  await page.request.post('/api/v1/auth/login', {
    data: { username: 'admin', password: 'fake-e2e-bootstrap-password' },
  })
  const changed = await page.request.post('/api/v1/auth/change-password', {
    data: {
      currentPassword: 'fake-e2e-bootstrap-password',
      newPassword: 'fake-visual-changed-password',
    },
  })
  expect(changed.ok()).toBeTruthy()
  const devices = (await (await page.request.get('/api/v1/devices')).json())
    .items
  const first = devices.find((d: { name: string }) => d.name === 'secfabric 防火墙 1（模拟）')
  const pkg = (await (await page.request.get('/api/v1/packages')).json())
    .items[0]
  const checks: Record<string, unknown>[] = []
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  for (const width of [1440, 1024])
    for (const theme of ['light', 'dark'])
      for (const language of ['en', 'zh-CN']) {
        await page.setViewportSize({ width, height: 1000 })
        await page.goto('/')
        await page.evaluate(
          ({ theme, language }) => {
            localStorage.setItem('secfabric-theme', theme)
            localStorage.setItem('secfabric-language', language)
          },
          { theme, language },
        )
        const shot = async (name: string) => {
          if (
            review &&
            ![
              'device-create',
              'device-edit',
              'query',
              'query-expanded',
            ].includes(name)
          )
            return
          await page.waitForLoadState('networkidle')
          await expect(page.locator('.loading')).toHaveCount(0)
          // Full-page captures otherwise place fixed navigation at the last
          // click's scroll offset, obscuring unrelated content in the image.
          await page.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }))
          await expect
            .poll(() => page.evaluate(() => scrollY), {
              message: name + ' capture scroll position',
            })
            .toBe(0)
          const overflow = await page.evaluate(
            () => document.documentElement.scrollWidth > innerWidth,
          )
          expect(overflow, name + ' horizontal overflow').toBe(false)
          const filename = `${width}-${theme}-${language}-${name}.png`
          await page.screenshot({
            path: resolve(directory, filename),
            fullPage: true,
            animations: 'disabled',
          })
          expect(
            await page.evaluate(() => ({
              scroll: scrollY,
              focus: document.activeElement?.textContent,
            })),
            name + ' capture must retain its scroll position',
          ).toMatchObject({ scroll: 0 })
          checks.push({
            filename,
            width,
            theme,
            language,
            overflow,
            pageErrors: [...errors],
          })
        }
        await page.goto('/')
        await expect(page.locator('.health-grid')).toBeVisible()
        await shot('overview')
        await page.goto('/packages')
        await expect(page.getByRole('table')).toContainText('demo-firewall')
        await shot('packages')
        await page.goto('/packages/' + pkg.id)
        await expect(page.getByRole('tablist')).toBeVisible()
        await shot('package-detail')
        await page.goto('/devices')
        await expect(page.getByRole('table')).toContainText('secfabric 防火墙 3（模拟）')
        await shot('devices')
        await page.goto('/devices/new')
        await page.locator('#device-name').fill('production-fw')
        await page.locator('#device-package').selectOption(String(pkg.id))
        await page
          .getByRole('button', {
            name: language === 'en' ? 'Next' : '下一步',
            exact: true,
          })
          .click()
        await shot('device-create')
        await page.goto('/devices/' + first.id + '/edit')
        await page
          .getByRole('button', {
            name: language === 'en' ? 'Next' : '下一步',
            exact: true,
          })
          .click()
        await shot('device-edit')
        await page.goto('/devices/' + first.id)
        await expect(
          page.getByRole('heading', { name: 'secfabric 防火墙 1（模拟）' }),
        ).toBeVisible()
        await shot('device-detail')
        await page
          .getByRole('tab', {
            name: language === 'en' ? 'Operation console' : '操作调试台',
            exact: true,
          })
          .click()
        await page.locator('#operation').selectOption('system.info')
        await page
          .getByRole('button', {
            name: language === 'en' ? 'Run operation' : '执行操作',
            exact: true,
          })
          .click()
        await expect(page.getByRole('tabpanel')).toContainText('1.0.0-demo')
        await shot('device-console')
        await page.goto('/query')
        await page
          .getByRole('button', {
            name: language === 'en' ? 'Run query' : '执行查询',
            exact: true,
          })
          .click()
        await expect(page.locator('.summary-ok strong')).toHaveText('2')
        await shot('query')
        if (review) {
          const target = language === 'en' ? 'Target' : '目标'
          await expect(
            page.getByRole('columnheader', { name: target, exact: true }),
          ).toHaveAttribute('title', 'target')
          await expect(page.getByLabel(target, { exact: true })).toBeVisible()
          const message =
            language === 'en'
              ? 'The device could not be reached or returned an HTTP error.'
              : '无法连接设备或设备返回 HTTP 错误。'
          await expect(page.getByText(message, { exact: true })).toBeVisible()
          await expect(
            page.getByText('upstream connection failed', { exact: true }),
          ).not.toBeVisible()
          await page
            .getByText(language === 'en' ? 'Details' : '详情', { exact: true })
            .click()
          await expect(
            page.getByText('upstream connection failed', { exact: true }),
          ).toBeVisible()
          await page
            .getByRole('button', {
              name: language === 'en' ? 'Columns' : '显示列',
              exact: true,
            })
            .click()
          await page
            .getByRole('menuitemcheckbox', {
              name: language === 'en' ? 'Raw data' : '原始数据',
              exact: true,
            })
            .click()
          await page.keyboard.press('Escape')
          // Radix restores focus asynchronously after closing its portal.
          // Wait for that scroll-producing work before normalizing capture.
          await expect(
            page.getByRole('button', {
              name: language === 'en' ? 'Columns' : '显示列',
              exact: true,
            }),
          ).toBeFocused()
          await expect(
            page.getByRole('columnheader', {
              name: language === 'en' ? 'Raw data' : '原始数据',
              exact: true,
            }),
          ).toBeVisible()
          await shot('query-expanded')
        }
        await page.goto('/capabilities')
        await expect(page.locator('.capability-detail')).toBeVisible()
        await shot('capabilities')
      }
  expect(errors).toEqual([])
  await writeFile(
    resolve(directory, 'manifest.json'),
    JSON.stringify(checks, null, 2),
  )
  console.log(
    `Saved ${checks.length} screenshots; no horizontal overflow or browser errors`,
  )
})
