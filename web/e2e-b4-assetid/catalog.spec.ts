import { test, expect } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { allItems, sourceCatalog } from '../e2e-support/catalog-fleet';

test('B4 directory installation, device creation and current asset search', async ({ page }) => {
  const live: MockProcess[] = [];
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.addInitScript(() => localStorage.setItem('secfabric-language', 'en'));
  try {
    const mock = await startMock('identity/jumpserver-bastionhost-v4-10-16', live);
    expect([8080,8081,8082,8083]).not.toContain(Number(new URL(mock.url).port));
    for (const [route, body] of [
      ['login', {username:'admin',password:'fake-e2e-bootstrap-password'}],
      ['change-password', {currentPassword:'fake-e2e-bootstrap-password',newPassword:'fake-b4-changed-password'}],
    ] as const) expect((await page.request.post('/api/v1/auth/'+route,{data:body})).ok()).toBeTruthy();
    const packageName = 'jumpserver-bastionhost-v4-10-16';
    const entry = (await allItems<{ name: string; version: string }>(page.request, '/api/v1/catalog'))
      .find(item => item.name === packageName);
    if (!entry) throw new Error('JumpServer package is missing from the catalog');
    expect(entry.version).toBe(sourceCatalog.find(item => item.name === packageName)?.version);
    await page.goto('/packages?tab=catalog');
    await page.getByLabel('Search catalog',{exact:true}).fill('jumpserver-bastionhost-v4-10-16');
    await expect(page.locator('.catalog-card')).toHaveCount(1);
    await page.locator('.catalog-card').getByRole('button',{name:/View/}).click();
    const dialog=page.getByRole('dialog');
    await dialog.getByRole('button',{name:'Install',exact:true}).click();
    await expect(dialog.getByText('Installed',{exact:true})).toBeVisible();
    const created=await page.request.post('/api/v1/devices',{data:{name:'b4-jumpserver',packageName,packageVersion:entry.version,config:{base_url:mock.url,tls_verify:true},secrets:{credential:mock.credential},labels:{batch:'b4-assetid'}}});
    expect(created.ok(),await created.text()).toBeTruthy();
    const device=await created.json() as {id:number};
    await page.goto('/devices/'+device.id);
    await expect(page.getByRole('heading',{name:'b4-jumpserver',exact:true})).toBeVisible();
    await page.goto('/data-search');
    await page.getByRole('button',{name:'New query',exact:true}).click();
    await page.getByRole('combobox',{name:'Kind',exact:true}).selectOption('asset');
    await expect(page.getByText('Current state (collection time)',{exact:true})).toBeVisible();
    const pending=page.waitForResponse(r=>r.url().endsWith('/data/searches') && r.request().method()==='POST');
    await page.getByRole('button',{name:'Search',exact:true}).click();
    const result=await (await pending).json() as {rows:unknown[];sources:{mappingErrors:number}[]};
    expect(JSON.stringify(result.rows)).toContain('192.0.2.41');
    expect(result.sources.every(s=>s.mappingErrors===0)).toBeTruthy();
    await expect(page.locator('.ds-table tbody tr').first()).toBeVisible();
    expect(errors).toEqual([]);
    await mkdir('../.cache/b4-assetid/screenshots',{recursive:true});
    await page.screenshot({path:'../.cache/b4-assetid/screenshots/asset-search.png',fullPage:true});
  } finally {
    for (const mock of live) await stopMock(mock);
  }
});
