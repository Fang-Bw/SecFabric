import { test, expect } from '@playwright/test'
import { mkdir, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

test('API reference: live schemas, clipboard and 24 responsive locale/theme captures', async ({
  page,
}) => {
  const directory = resolve('../.cache/r6/screenshots')
  await mkdir(directory, { recursive: true })
  const publicDocument = await page.request.get('/oapi/v1/openapi.json')
  expect(publicDocument.ok()).toBeTruthy()
  const document = await publicDocument.json()
  expect(document.openapi).toBe('3.1.0')
  expect(document.paths['/oapi/v1/query/capability']).toBeTruthy()
  expect(document.paths['/oapi/v1/data/kinds']).toBeTruthy()
  expect(document.paths['/oapi/v1/data/search']).toBeTruthy()
  expect(document.paths['/oapi/v1/dispatches'].post).toBeTruthy()
  const login = await page.request.post('/api/v1/auth/login', {
    data: { username: 'admin', password: 'fake-e2e-bootstrap-password' },
  })
  expect(login.ok()).toBeTruthy()
  const change = await page.request.post('/api/v1/auth/change-password', {
    data: {
      currentPassword: 'fake-e2e-bootstrap-password',
      newPassword: 'fake-r6-browser-password',
    },
  })
  expect(change.ok()).toBeTruthy()
  const errors: string[] = []
  const captures: Record<string, unknown>[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.goto('/api-docs')
  for (const width of [1440, 1024]) {
    for (const theme of ['light', 'dark']) {
      for (const language of ['en', 'zh-CN']) {
        await page.setViewportSize({ width, height: 1000 })
        await page.evaluate(
          ({ theme, language }) => {
            localStorage.setItem('secfabric-theme', theme)
            localStorage.setItem('secfabric-language', language)
          },
          { theme, language },
        )
        await page.goto('/api-docs')
        await expect(page.getByRole('heading', { level: 1 })).toHaveText(
          language === 'en' ? 'Open API' : '开放接口',
        )
        await expect(page.locator('.api-endpoint').filter({ hasNot: page.getByRole('button', { name: /^GET \/oapi\/v1\/catalog/ }) })).toHaveCount(15)
        await expect(page.locator('.api-endpoint').filter({ has: page.getByRole('button', { name: /^GET \/oapi\/v1\/catalog/ }) })).toHaveCount(2)
        const screenshot = async (state: string) => {
          await expect(page.locator('.loading')).toHaveCount(0)
          await page.evaluate(() =>
            window.scrollTo({ top: 0, behavior: 'instant' }),
          )
          expect(
            await page.evaluate(
              () => document.documentElement.scrollWidth > innerWidth,
            ),
            state + ' horizontal overflow',
          ).toBe(false)
          const filename = `${width}-${theme}-${language}-api-${state}.png`
          await page.screenshot({
            path: resolve(directory, filename),
            fullPage: true,
            animations: 'disabled',
          })
          captures.push({
            filename,
            width,
            theme,
            language,
            state,
            overflow: false,
            pageErrors: [...errors],
          })
        }
        await screenshot('overview')
        for (const [state, path] of [
          ['query-schema', '/oapi/v1/query/capability'],
          ['changes-schema', '/oapi/v1/changes'],
        ]) {
          const label = 'POST ' + path
          await page.getByRole('button', { name: label, exact: true }).click()
          const detail = page.getByRole('region', { name: label, exact: true })
          await expect(detail).toBeVisible()
          const requestLabel = language === 'en' ? 'Request schema' : '请求结构'
          await detail
            .getByRole('button', { name: requestLabel, exact: true })
            .click()
          await expect(
            detail.getByRole('region', { name: requestLabel, exact: true }),
          ).toContainText('oneOf')
          await detail
            .getByRole('button', {
              name: language === 'en' ? '200 response schema' : '200 响应结构',
              exact: true,
            })
            .click()
          if (
            width === 1440 &&
            theme === 'light' &&
            language === 'en' &&
            state === 'query-schema'
          ) {
            await detail
              .getByRole('button', { name: 'Copy curl', exact: true })
              .click()
            const clipboard = await page.evaluate(() =>
              navigator.clipboard.readText(),
            )
            expect(clipboard).toContain(new URL(page.url()).origin + path)
            expect(clipboard).toContain('Authorization: Bearer ${SF_API_TOKEN}')
            expect(clipboard).toContain('blocklist.read')
            await expect(
              detail.getByRole('button', { name: 'Copied', exact: true }),
            ).toBeVisible()
          }
          await screenshot(state)
        }
      }
    }
  }
  expect(errors).toEqual([])
  expect(captures).toHaveLength(24)
  await writeFile(
    resolve(directory, 'api-checks.json'),
    JSON.stringify(captures, null, 2),
  )
})
