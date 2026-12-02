import { test, expect, type Page } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
import { resolve } from 'node:path'

async function post(page: Page, path: string, data: unknown) {
  const response = await page.request.post('/api/v1' + path, { data })
  expect(response.ok(), await response.text()).toBeTruthy()
  return response.json()
}

async function login(page: Page, username: string, password: string) {
  await post(page, '/auth/login', { username, password })
  await post(page, '/auth/change-password', {
    currentPassword: password,
    newPassword: 'fake-r8a-changed-password',
  })
}

test('R8a bilingual approver intent and accessible command keyboard navigation', async ({
  page,
  browser,
  baseURL,
}) => {
  const screenshots = resolve('../.cache/r8a/screenshots')
  await mkdir(screenshots, { recursive: true })
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  await login(page, 'admin', 'fake-e2e-bootstrap-password')
  await page.addInitScript(() =>
    localStorage.setItem('secfabric-language', 'en'),
  )
  const devices = (await (await page.request.get('/api/v1/devices')).json())
    .items
  const change = await post(page, '/changes', {
    capability: 'network.block_ip',
    selector: {
      deviceIds: [
        devices.find((device: { name: string }) => device.name === 'secfabric 防火墙 1（模拟）')
          .id,
      ],
    },
    input: { ip: '192.0.0.0/20' },
    reason: 'Review browser regression',
    ttl: '1h',
  })
  expect(change.status).toBe('pending_approval')
  const roles = (await (await page.request.get('/api/v1/roles')).json()).items
  await post(page, '/users', {
    username: 'r8a.approver',
    password: 'fake-r8a-initial-password',
    roleIds: [
      roles.find((role: { name: string }) => role.name === 'approver').id,
    ],
  })
  const reviewer = await browser.newContext({
    baseURL,
    viewport: { width: 1440, height: 1000 },
  })
  try {
    const approval = await reviewer.newPage()
    approval.on('pageerror', (error) => errors.push(error.message))
    await login(approval, 'r8a.approver', 'fake-r8a-initial-password')
    const me = await (await approval.request.get('/api/v1/auth/me')).json()
    expect(me.permissions.sort()).toEqual([
      'change:approve',
      'change:read',
      'device:read',
      'dispatch:read',
    ])
    expect((await approval.request.get('/api/v1/capabilities')).status()).toBe(
      403,
    )
    expect(
      (await approval.request.get('/api/v1/changes/capabilities')).status(),
    ).toBe(403)
    const detail = await (
      await approval.request.get('/api/v1/changes/' + change.id)
    ).json()
    expect(detail.capabilityTitle).toEqual({ en: 'Block IP', zh: '封禁 IP' })
    const catalogRequests: string[] = []
    approval.on('request', (request) => {
      if (request.url().includes('/capabilities'))
        catalogRequests.push(request.url())
    })
    await approval.addInitScript(() => {
      if (!localStorage.getItem('secfabric-language'))
        localStorage.setItem('secfabric-language', 'en')
    })
    for (const [language, title, heading] of [
      ['en', 'Block IP', 'Response intent'],
      ['zh-CN', '封禁 IP', '响应意图'],
    ]) {
      await approval.goto('/changes/' + change.id)
      await approval.evaluate((value) => {
        localStorage.setItem('secfabric-language', value)
        localStorage.setItem(
          'secfabric-theme',
          value === 'en' ? 'light' : 'dark',
        )
      }, language)
      await approval.reload()
      await expect(
        approval.getByRole('heading', { name: heading, exact: true }),
      ).toBeVisible()
      await expect(approval.locator('.intent-statement')).toContainText(title)
      await expect(approval.locator('.intent-statement')).not.toContainText(
        'network.block_ip',
      )
      await approval.screenshot({
        path: resolve(screenshots, `approver-${language}.png`),
        fullPage: true,
      })
    }
    expect(catalogRequests).toEqual([])
    await approval.keyboard.press('Control+k')
    await expect(
      approval.getByRole('combobox', { name: '搜索页面与动作…' }),
    ).toBeFocused()
    await expect(
      approval.getByRole('group', { name: '页面', exact: true }),
    ).toBeVisible()
    await expect(approval.getByRole('group', { name: '常用动作' })).toHaveCount(
      0,
    )
    await approval.keyboard.press('Escape')
    await expect(approval.getByRole('dialog')).toHaveCount(0)
  } finally {
    await reviewer.close()
  }

  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Overview', exact: true })).toBeVisible()
  await page.keyboard.press('Control+k')
  const input = page.getByRole('combobox', {
    name: 'Search pages and actions…',
  })
  await expect(input).toBeFocused()
  const list = page.getByRole('listbox')
  await expect(input).toHaveAttribute(
    'aria-controls',
    (await list.getAttribute('id')) as string,
  )
  const actions = list.getByRole('group', { name: 'Common actions' })
  const block = actions.getByRole('option', { name: 'Block an IP' })
  const query = actions.getByRole('option', { name: 'Run a query' })
  await expect(block).toHaveAttribute('aria-selected', 'true')
  await input.press('ArrowDown')
  await expect(query).toHaveAttribute('aria-selected', 'true')
  await expect(input).toHaveAttribute(
    'aria-activedescendant',
    (await query.getAttribute('id')) as string,
  )
  await input.press('ArrowUp')
  await expect(block).toHaveAttribute('aria-selected', 'true')
  await input.press('ArrowDown')
  await expect(input).toBeFocused()
  await page
    .getByRole('dialog')
    .screenshot({ path: resolve(screenshots, 'command-en.png') })
  await input.press('Enter')
  await expect(page).toHaveURL(/\/query$/)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.keyboard.press('Control+k')
  await input.fill('no-such-page')
  await expect(page.getByRole('option')).toHaveCount(0)
  await expect(input).not.toHaveAttribute('aria-activedescendant')
  await input.press('Enter')
  await expect(page.getByRole('dialog')).toBeVisible()
  await input.fill('profile')
  await page.getByRole('option', { name: 'Profile', exact: true }).click()
  await expect(page).toHaveURL(/\/profile$/)
  expect(errors).toEqual([])
})
