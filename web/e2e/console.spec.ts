import { test, expect } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
test('single binary: login, first password change, administration, audit and logout', async ({
  page,
}) => {
  await page.setViewportSize({width:1280,height:900})
  await mkdir('../.cache/r7/screenshots', { recursive: true })
  await page.addInitScript(() => {
    if (!localStorage.getItem('secfabric-language')) localStorage.setItem('secfabric-language', 'en')
  })
  await page.goto('/login')
  await page.getByLabel('Username', { exact: true }).fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page).toHaveURL(/\/change-password$/)
  await page.getByLabel('Current password', { exact: true }).fill('fake-e2e-bootstrap-password')
  await page.getByLabel('New password', { exact: true }).fill('fake-e2e-changed-password')
  await page.getByLabel('Confirm password', { exact: true }).fill('fake-e2e-changed-password')
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-password.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: 'Change password', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Overview', exact: true })).toBeVisible()
  await page.getByRole('link', { name: 'Users and roles', exact: true }).click()
  await page.getByRole('button', { name: 'Create user', exact: true }).click()
  await page.getByLabel('Username', { exact: true }).fill('e2e.operator')
  await page.getByLabel('Display name', { exact: true }).fill('E2E operator')
  await page.getByRole('checkbox', { name: 'Auditor', exact: true }).check()
  await expect(page.getByRole('checkbox',{name:'Auditor',exact:true}).locator('..')).toHaveCSS('display','flex')
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-create-user.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Save this credential now' })).toBeVisible()
  await page.getByRole('button', { name: 'I saved it' }).click()
  await expect(page.getByRole('row').filter({ hasText: 'e2e.operator' })).toBeVisible()
  const detailPath = await page
    .getByRole('link', { name: 'e2e.operator', exact: true })
    .getAttribute('href')
  await page.getByRole('link', { name: 'e2e.operator', exact: true }).click()
  await page.getByRole('button', { name: 'Add binding' }).click()
  await page
    .getByRole('combobox', { name: 'Role', exact: true })
    .selectOption({ label: 'Viewer (viewer)' })
  await page.getByRole('checkbox', { name: 'All devices' }).uncheck()
  await page.getByLabel('Label key').fill('zone')
  await page.getByLabel('Values (comma separated)').fill('boundary, core')
  await page.getByRole('button', { name: 'Add label' }).click()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-binding-scope.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByRole('cell', { name: 'Viewer', exact: true })).toBeVisible()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-user-detail.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: 'Account menu' }).click()
  await page.getByRole('menuitem', { name: 'Profile', exact: true }).click()
  await page.getByRole('button', { name: 'Create token' }).click()
  await page.getByLabel('Token name').fill('E2E automation')
  await page.getByRole('checkbox', { name: 'All devices' }).uncheck()
  await page.getByLabel('Label key').fill('zone')
  await page.getByLabel('Values (comma separated)').fill('boundary, core')
  await page.getByRole('button', { name: 'Add label' }).click()
  await page.getByRole('group',{name:'Scope',exact:true}).scrollIntoViewIfNeeded()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-token-scope.png',
    fullPage: true,
  })
  await page.getByRole('checkbox', { name: /audit:read/, exact: true }).check()
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.locator('pre.secret')).toContainText('sfp_')
  await page.getByRole('button', { name: 'I saved it' }).click()
  await page
    .getByRole('row')
    .filter({ hasText: 'E2E automation' })
    .getByRole('button', { name: 'Revoke' })
    .click()
  await page.getByRole('button', { name: 'Confirm', exact: true }).click()
  await expect(page.getByRole('row').filter({ hasText: 'E2E automation' })).toContainText(
    'Revoked',
  )
  await page.getByRole('link', { name: 'Audit', exact: true }).click()
  await page.getByRole('button', { name: 'Verify chain' }).click()
  await expect(page.getByRole('status')).toContainText('Chain intact')
  await page.getByRole('button', { name: 'Switch language' }).click()
  await page.goto('/users')
  await page.getByRole('button', { name: '创建用户', exact: true }).click()
  await page.getByLabel('用户名', { exact: true }).fill('preview.person')
  await page.getByLabel('密码', { exact: true }).fill('x')
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-create-user-zh.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: '取消', exact: true }).click()
  await page.goto(detailPath!)
  await expect(page.getByRole('heading', { name: 'e2e.operator', exact: true })).toBeVisible()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-user-detail-zh.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: '添加绑定' }).click()
  await page.getByRole('checkbox', { name: '全部设备' }).uncheck()
  await page.getByLabel('标签键').fill('zone')
  await page.getByLabel('标签值（逗号分隔）').fill('boundary, core')
  await page.getByRole('button', { name: '添加标签' }).click()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-binding-scope-zh.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: '取消', exact: true }).click()
  await page.goto('/roles')
  await page.getByRole('button', { name: '管理绑定' }).click()
  await page.getByLabel('搜索用户名').fill('e2e.operator')
  await page.getByRole('button', { name: 'e2e.operator · E2E operator' }).click()
  await expect(page.getByRole('button', { name: '添加绑定' })).toBeVisible()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-role-username-zh.png',
    fullPage: true,
  })
  await page.keyboard.press('Escape')
  await page.goto('/profile')
  await page.getByRole('button', { name: '创建 Token' }).click()
  await page.getByRole('checkbox', { name: '全部设备' }).uncheck()
  await page.getByLabel('标签键').fill('zone')
  await page.getByLabel('标签值（逗号分隔）').fill('boundary, core')
  await page.getByRole('button', { name: '添加标签' }).click()
  await page.getByRole('group',{name:'数据范围',exact:true}).scrollIntoViewIfNeeded()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-token-scope-zh.png',
    fullPage: true,
  })
  await page.getByRole('button', { name: '取消', exact: true }).click()
  await page.goto('/change-password')
  await expect(page.getByRole('heading', { name: '修改密码' })).toBeVisible()
  await page.screenshot({
    path: '../.cache/r7/screenshots/identity-password-zh.png',
    fullPage: true,
  })
  await page.goto('/users')
  await page.getByRole('button', { name: '切换语言' }).click()
  await page.getByRole('button', { name: 'Account menu' }).click()
  await page.getByRole('menuitem', { name: 'Sign out' }).click()
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByRole('heading', { name: 'Sign in to SecFabric' })).toBeVisible()
})
