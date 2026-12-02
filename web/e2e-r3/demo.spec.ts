import { test, expect } from '@playwright/test'

test('demo binary: packages, device wizard, partial query, console and audit', async ({
  page,
}) => {
  await page.addInitScript(() =>
    localStorage.setItem('secfabric-language', 'en'),
  )
  await page.goto('/login')
  await page.getByLabel('Username', { exact: true }).fill('admin')
  await page
    .getByLabel('Password', { exact: true })
    .fill('fake-e2e-bootstrap-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await expect(page).toHaveURL(/change-password$/)
  await page
    .getByLabel('Current password', { exact: true })
    .fill('fake-e2e-bootstrap-password')
  await page
    .getByLabel('New password', { exact: true })
    .fill('fake-e2e-changed-password')
  await page
    .getByLabel('Confirm password', { exact: true })
    .fill('fake-e2e-changed-password')
  await page
    .getByRole('button', { name: 'Change password', exact: true })
    .click()
  await expect(
    page.getByRole('heading', { name: 'Overview', exact: true }),
  ).toBeVisible()
  await page.getByRole('link', { name: 'Packages', exact: true }).click()
  await page.getByRole('link', { name: /Demo firewall/i }).click()
  await expect(
    page.getByRole('tab', { name: 'Credential fields' }),
  ).toBeVisible()
  await page.getByRole('tab', { name: 'Test report' }).click()
  await expect(page.getByRole('tabpanel')).toContainText(
    'readonly health capability',
  )
  const response = await page.request.get('/api/v1/devices')
  const original = (await response.json()).items
  const first = original.find((d: { name: string }) => d.name === 'secfabric 防火墙 1（模拟）')
  expect(first.secrets).toEqual({ password: 'set' })
  expect(JSON.stringify(original)).not.toContain('fake-e2e-device-password')
  await page.getByRole('link', { name: 'Devices', exact: true }).first().click()
  await page.getByRole('link', { name: 'New device', exact: true }).click()
  await page.getByLabel('Name', { exact: true }).fill('e2e-firewall')
  await page
    .getByLabel('Choose a package', { exact: true })
    .selectOption({ label: `demo-firewall @ ${first.packageVersion}` })
  await page.getByRole('button', { name: 'Next', exact: true }).click()
  await page
    .getByLabel('Device URL', { exact: true })
    .fill(first.config.base_url)
  await page.getByLabel('Username', { exact: true }).fill('demo')
  await page
    .getByLabel('Password', { exact: true })
    .fill('fake-e2e-device-password')
  await page.getByRole('button', { name: 'Next', exact: true }).click()
  await page.getByLabel('Label key', { exact: true }).fill('purpose')
  await page.getByLabel('Label value', { exact: true }).fill('e2e')
  await page.getByRole('button', { name: 'Add label', exact: true }).click()
  await page.getByRole('button', { name: 'Next', exact: true }).click()
  await page
    .getByRole('button', { name: 'Test connection', exact: true })
    .click()
  await expect(
    page.getByText('Connection successful', { exact: true }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(
    page.getByRole('heading', { name: 'e2e-firewall', exact: true }),
  ).toBeVisible()
  await page.getByRole('link', { name: 'Query', exact: true }).click()
  await page.getByLabel('Label key', { exact: true }).fill('secfabric.demo')
  await page.getByLabel('Label value', { exact: true }).fill('true')
  await page.getByRole('button', { name: 'Add label', exact: true }).click()
  await page.getByRole('button', { name: 'Run query', exact: true }).click()
  await expect(
    page.getByRole('heading', { name: 'Partial results', exact: true }),
  ).toBeVisible()
  await expect(page.locator('.summary-matched strong')).toHaveText('3')
  await expect(page.locator('.summary-ok strong')).toHaveText('2')
  await expect(page.locator('.summary-failed strong')).toHaveText('1')
  await expect(page.getByRole('table')).toContainText('192.0.2.42')
  await expect(page.locator('.device-failure')).toContainText('SF_')
  await page.getByRole('tab', { name: 'secfabric 防火墙 3（模拟）', exact: true }).click()
  await expect(page.getByRole('tabpanel')).toContainText('SF_')
  await page.goto('/devices/' + first.id)
  await page
    .getByRole('tab', { name: 'Operation console', exact: true })
    .click()
  await page
    .getByLabel('Readonly operation', { exact: true })
    .selectOption('system.info')
  await page.getByRole('button', { name: 'Run operation', exact: true }).click()
  await expect(page.getByRole('tabpanel')).toContainText('1.0.0-demo')
  await page.getByRole('link', { name: 'Audit', exact: true }).click()
  await page.getByLabel('Action', { exact: true }).fill('query.capability')
  await page.getByRole('button', { name: 'Apply filters', exact: true }).click()
  await expect(page.getByRole('table').locator('[title="query.capability"]').first()).toBeVisible()
  await page.getByRole('button', { name: 'Verify chain', exact: true }).click()
  await expect(page.getByRole('status')).toContainText('Chain intact')
})
