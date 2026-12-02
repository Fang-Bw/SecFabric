import { expect, type Page, type APIRequestContext } from '@playwright/test';

export async function post<T>(api: APIRequestContext, path: string, data: unknown): Promise<T> {
  const response = await api.post('/api/v1' + path, { data });
  expect(response.ok(), await response.text()).toBeTruthy();
  return response.json() as Promise<T>;
}

export async function launchRow(page: Page, kind: string, subtype: string, search: string, action: string) {
  await page.goto('/data-search');
  await page.getByRole('button', { name: 'New query', exact: true }).click();
  await page.getByRole('combobox', { name: 'Kind', exact: true }).selectOption(kind);
  if (subtype) await page.getByRole('combobox', { name: 'Subtype', exact: true }).selectOption(subtype);
  await page.getByRole('textbox', { name: 'Search expression', exact: true }).fill(kind === 'alert' ? 'dst_ip=' + search : search);
  const pending = page.waitForResponse(response => response.url().endsWith('/data/searches') && response.request().method() === 'POST');
  await page.getByRole('button', { name: 'Search', exact: true }).click();
  const response = await pending;
  expect(response.ok(), await response.text()).toBeTruthy();
  const row = page.locator('.ds-table tbody tr').first();
  await expect(row).toBeVisible();
  await row.getByRole('button', { name: 'Investigate', exact: true }).click();
  await page.getByRole('menuitem', { name: action }).first().click();
  await expect(page).toHaveURL(/\/response\?capability=/);
}

export async function preview(page: Page, names: string[], parameters: Record<string, string> = {}) {
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  for (const name of names) await page.getByRole('checkbox', { name: 'Select ' + name, exact: true }).check();
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  for (const [label, value] of Object.entries(parameters)) {
    const field = page.getByLabel(label, { exact: true });
    if (await field.evaluate(element => element.tagName) === 'SELECT') await field.selectOption(value);
    else await field.fill(value);
  }
  await page.getByRole('textbox', { name: 'Reason', exact: true }).fill('Isolated incident acceptance');
  const allow = page.getByText('Allow private targets', { exact: true });
  if (await allow.count()) await allow.click();
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(page.getByText('Guardrails passed', { exact: true })).toBeVisible();
}

export async function submit(page: Page): Promise<number> {
  await page.getByRole('button', { name: /^(Submit for approval|Execute now)$/ }).click();
  await expect(page).toHaveURL(/\/changes\/\d+$/);
  return Number(page.url().split('/').at(-1));
}

export async function approve(page: Page, id: number) {
  await page.goto('/changes/' + id);
  await page.getByRole('button', { name: 'Approve', exact: true }).click();
  await page.getByRole('textbox', { name: 'Review comment', exact: true }).fill('Independent review including irreversible limitations');
  await page.getByRole('dialog').getByRole('button', { name: 'Confirm', exact: true }).click();
}

export async function rollback(page: Page, id: number, retry = false) {
  await page.goto('/changes/' + id);
  await page.getByRole('button', { name: retry ? 'Retry rollback' : 'Roll back', exact: true }).click();
  await page.getByRole('textbox', { name: 'Rollback reason', exact: true }).fill('Restore original mock state');
  const confirm = page.getByLabel('Enter change ID ' + id + ' to confirm');
  if (await confirm.count()) await confirm.fill(String(id));
  await page.getByRole('dialog').getByRole('button', { name: 'Confirm', exact: true }).click();
}
