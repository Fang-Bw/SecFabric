import { writeFile } from 'node:fs/promises';
import { expect, test, type APIRequestContext, type Page } from '@playwright/test';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { captureFullPage as capture } from '../e2e-support/capture.mjs';
import { approve, rollback } from '../e2e-support/response-flow';
import { dispatchRuleInput, type DispatchRecord, type DispatchResponse, type DispatchRule } from '../src/lib/dispatch';
import type { Change } from '../src/lib/governance';

const mocks: MockProcess[] = [];
test.afterAll(async () => { await Promise.all(mocks.map(stopMock)); });
async function rest<T>(request: APIRequestContext, method: string, path: string, data?: unknown): Promise<T> {
  const response = await request.fetch('/api/v1' + path, { method, data, maxRedirects: 0 });
  expect(response.ok(), await response.text()).toBe(true);
  return response.json() as Promise<T>;
}
async function install(request: APIRequestContext, name: string, mockID: string, secretKey: string, config: Record<string, string>, label: string) {
  const entry = await rest<{ version: string }>(request, 'GET', '/catalog/' + name);
  await rest(request, 'POST', `/catalog/${name}/install`, {});
  const mock = await startMock(mockID, mocks);
  expect([8080, 8081, 8082, 8083, 18780, 18781]).not.toContain(Number(new URL(mock.url).port));
  const device = await rest<{ id: number; name: string }>(request, 'POST', '/devices', {
    name: label, packageName: name, packageVersion: entry.version, labels: { stage: 'r26' },
    config: { base_url: mock.url, ...config }, secrets: { [secretKey]: mock.credential }, enabled: true,
  });
  expect((await rest<{ success: boolean }>(request, 'POST', `/devices/${device.id}/probe`, {})).success).toBe(true);
  return { ...device, mock };
}
async function selectDevice(page: Page, title: string, name: string) {
  await page.getByRole('button', { name: 'Select ' + title, exact: true }).click();
  const picker = page.getByRole('dialog', { name: title, exact: true });
  await picker.getByRole('searchbox', { name: 'Search devices', exact: true }).fill(name);
  await picker.getByRole('checkbox', { name: 'Select ' + name, exact: true }).check();
  await picker.getByRole('button', { name: 'Confirm', exact: true }).click();
}
function inputRule(name: string, target: number, severity: number) {
  return { name, enabled: true, type: 'event', kind: 'alert', filter: { field: 'severity', op: 'eq', value: severity }, target: { deviceIds: [target] }, cmdb: {}, ticketType: 'incident',
    template: { title: '${alert_name}', description: '${host_ip}', priority: 'p2', priorityMap: {}, assignmentGroup: '', category: '', assignee: '' },
    dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 3, suppressionSeconds: 300, continueMatching: false };
}

test('R26 high and medium routing, failure retry, searchable rules and complete L2 ticket lifecycle', async ({ page, browser }, testInfo) => {
  const errors: string[] = [], failureEvidence: unknown[] = [];
  page.on('pageerror', error => errors.push(error.message));
  const origin = `http://127.0.0.1:${process.env.SF_E2E_PORT}`;
  await page.route('**/*', route => new URL(route.request().url()).origin === origin ? route.continue() : route.abort());
  await page.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); localStorage.setItem('secfabric-theme', 'light'); });
  await rest(page.request, 'POST', '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await rest(page.request, 'POST', '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r26-changed-password' });
  const incident = await install(page.request, 'servicenow-itsm', 'itsm/servicenow-itsm', 'password', { username: 'demo', table: 'incident' }, 'ServiceNow Incident (mock)');
  const changeDesk = await install(page.request, 'servicenow-itsm', 'itsm/servicenow-itsm', 'password', { username: 'demo', table: 'change_request' }, 'ServiceNow Change (mock)');
  const jira = await install(page.request, 'jira-cloud-v3', 'itsm/jira-cloud-v3', 'api_token', { email: 'fake-jira@example.invalid', project_key: 'SF' }, 'Atlassian Jira (mock)');
  const cmdb = await install(page.request, 'netbox-v4', 'cmdb/netbox-v4', 'token', {}, 'NetBox Inventory (mock)');
  const firewall = await install(page.request, 'demo-firewall', 'demo/demo-firewall', 'password', { username: 'demo' }, 'Demo Firewall (mock)');

  await page.goto('/dispatch-rules');
  await page.getByRole('button', { name: 'New rule', exact: true }).click();
  const editor = page.getByRole('dialog', { name: 'New rule', exact: true });
  await editor.getByRole('textbox', { name: 'Name', exact: true }).fill('High severity routing');
  await editor.getByRole('combobox', { name: 'Data kind', exact: true }).selectOption('alert');
  await editor.getByRole('button', { name: 'Select Target ITSM', exact: true }).click();
  let picker = page.getByRole('dialog', { name: 'Target ITSM', exact: true });
  await expect(picker.getByRole('checkbox', { name: 'Select ' + changeDesk.name, exact: true })).toHaveCount(0);
  await expect(picker.getByRole('checkbox', { name: 'Select ' + cmdb.name, exact: true })).toHaveCount(0);
  await picker.getByRole('searchbox').fill('Incident');
  await picker.getByRole('checkbox', { name: 'Select ' + incident.name, exact: true }).check();
  await picker.getByRole('button', { name: 'Confirm', exact: true }).click();
  await selectDevice(page, 'CMDB enrichment', cmdb.name);
  const target = editor.getByRole('group', { name: 'Target ITSM', exact: true });
  await target.getByRole('textbox', { name: 'Label key', exact: true }).fill('stage');
  await target.getByRole('textbox', { name: 'Label value', exact: true }).fill('r26');
  await target.getByRole('button', { name: 'Add label', exact: true }).click();
  // Labels are an alternative selector; remove the broad label before saving this one-device rule.
  await target.getByRole('button', { name: 'Remove stage=r26', exact: true }).click();
  await editor.getByRole('textbox', { name: 'Title template', exact: true }).fill('High: ${alert_name}');
  await editor.getByRole('textbox', { name: 'Description template', exact: true }).fill('${host_ip} · ${asset.owner_group}');
  await editor.getByRole('textbox', { name: 'Assignment group', exact: true }).fill('${asset.owner_group}');
  await editor.getByRole('combobox', { name: 'Priority source field', exact: true }).selectOption('severity');
  await editor.getByRole('combobox', { name: /^3 = / }).selectOption('p1');
  await editor.getByRole('spinbutton', { name: 'Window limit', exact: true }).fill('3');
  await editor.getByRole('button', { name: 'Edit conditions', exact: true }).click();
  const filter = page.getByRole('dialog', { name: 'Add filter', exact: true });
  await filter.getByRole('option', { name: /severity/ }).click();
  await filter.getByRole('combobox', { name: 'Value', exact: true }).selectOption('3');
  await filter.getByRole('button', { name: 'Confirm', exact: true }).click();
  await capture(page, testInfo.outputPath('01-rule-editor.png'));
  await editor.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  const high = (await rest<{ items: DispatchRule[] }>(page.request, 'GET', '/dispatch-rules')).items[0];
  expect(high.targetDevices?.map(d => d.name)).toEqual([incident.name]);
  await rest(page.request, 'POST', '/dispatch-rules', inputRule('Medium severity to Jira', jira.id, 2));
  await page.reload();
  await page.getByRole('button', { name: 'Preview rules', exact: true }).click();
  await expect(page.getByRole('combobox', { name: 'Data kind', exact: true })).toHaveValue('alert');
  expect(JSON.parse(await page.getByRole('textbox', { name: 'Sample event (JSON)', exact: true }).inputValue())).toMatchObject({ kind: 'alert', alert_name: expect.any(String), host_ip: '192.0.2.8' });
  await page.getByText('Available fields and sample values', { exact: true }).click();
  await expect(page.locator('.dispatch-field-hints')).toContainText('severity');
  const event = { alert_name: 'Suspicious test activity', severity: 3, host_ip: '192.0.2.10', host_name: 'intentionally-mismatched-name' };
  await page.getByRole('textbox', { name: 'Sample event (JSON)', exact: true }).fill(JSON.stringify(event));
  await page.getByRole('button', { name: 'Run preview', exact: true }).click();
  await expect(page.getByText('Matched by IP', { exact: true })).toBeVisible();
  await capture(page, testInfo.outputPath('02-preview.png'));
  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).click();
  const dispatch = (key: string, fields = event) => rest<DispatchResponse>(page.request, 'POST', '/dispatches', { kind: 'alert', event: fields, reason: 'Investigate isolated security alert', idempotencyKey: key });
  const created = (await dispatch('r26-high-1')).matches[0];
  expect(created).toMatchObject({ result: 'created', enrichmentMethod: 'ip' });
  expect((await dispatch('r26-high-2')).matches[0].result).toBe('commented');
  expect((await dispatch('r26-high-3')).matches[0].result).toBe('commented');
  expect((await dispatch('r26-high-4')).matches[0].result).toBe('suppressed');
  expect((await dispatch('r26-medium', { ...event, severity: 2, host_ip: '192.0.2.20' })).matches[0]).toMatchObject({ result: 'created', deviceId: jira.id });
  // Four definite failures cannot consume a three-ticket window; the fifth attempt can succeed.
  const retryRule = await rest<DispatchRule>(page.request, 'POST', '/dispatch-rules', { ...inputRule('Retry rejected requests', incident.id, 4), template: { ...high.template, assignmentGroup: 'Missing synthetic group', description: '${host_ip}' } });
  const retryEvent = { ...event, severity: 4, host_ip: '192.0.2.88' };
  for (let attempt = 1; attempt <= 4; attempt++) {
    const failed = (await dispatch('r26-failure-' + attempt, retryEvent)).matches[0];
    expect(failed.result).toBe('failed'); expect(failed.failureCode).toBe('SF_UPSTREAM_NOT_FOUND'); expect(failed.failureMessage).toBeTruthy();
    if (failed.changeId) {
      const change = await rest<Change>(page.request, 'GET', '/changes/' + failed.changeId);
      expect(change).toMatchObject({ status: 'failed', drift: false });
      failureEvidence.push({ attempt, dispatchCode: failed.failureCode, changeId: change.id, status: change.status, error: change.error, targets: change.targets.map(target => ({ status: target.status, errorCode: target.errorCode })) });
    }
  }
  await writeFile(testInfo.outputPath('failure-codes.json'), JSON.stringify(failureEvidence, null, 2));
  await testInfo.attach('definite-failure-codes', { body: JSON.stringify(failureEvidence, null, 2), contentType: 'application/json' });
  await rest(page.request, 'PUT', '/dispatch-rules/' + retryRule.id, { ...dispatchRuleInput(retryRule), template: { ...retryRule.template, assignmentGroup: '' } });
  expect((await dispatch('r26-retry-success', retryEvent)).matches[0].result).toBe('created');
  await page.goto('/dispatch-records');
  await page.getByRole('combobox', { name: 'Rule', exact: true }).selectOption(String(retryRule.id));
  await page.getByRole('combobox', { name: 'Status', exact: true }).selectOption('failed');
  await expect(page.getByRole('table').locator('tbody tr')).toHaveCount(4);
  await expect(page.getByRole('table')).toContainText('SF_');
  await capture(page, testInfo.outputPath('03-rejected-records.png'));
  await page.getByRole('combobox', { name: 'Rule', exact: true }).selectOption(String(high.id));
  await page.getByRole('combobox', { name: 'Status', exact: true }).selectOption('');
  await expect(page.getByRole('table')).toContainText('Matched by IP');
  await expect(page.getByRole('link', { name: created.ticketNumber, exact: true }).first()).toHaveAttribute('href', /^http:\/\/127\.0\.0\.1:/);
  await capture(page, testInfo.outputPath('04-enriched-dedup-suppressed.png'));

  const approvalRule = await rest<DispatchRule>(page.request, 'POST', '/dispatch-rules', { ...inputRule('Reviewed network response', changeDesk.id, 0), type: 'change_approval', kind: 'event', ticketType: 'change', filter: {}, dedupKeyTemplate: '${object}', template: { ...high.template, title: 'Approval: ${action}', description: '${detail}', assignmentGroup: '', priorityField: '', priorityMap: {} } });
  await page.goto('/dispatch-rules');
  await page.getByRole('row').filter({ hasText: approvalRule.name }).getByRole('button', { name: 'Edit', exact: true }).click();
  await expect(page.getByRole('combobox', { name: 'Data kind', exact: true })).toBeDisabled();
  await expect(page.getByRole('combobox', { name: 'Data kind', exact: true })).toHaveValue('event');
  await page.getByRole('button', { name: 'Select Target ITSM', exact: true }).click();
  picker = page.getByRole('dialog', { name: 'Target ITSM', exact: true });
  await expect(picker.getByRole('checkbox', { name: 'Select ' + incident.name, exact: true })).toHaveCount(0);
  await expect(picker.getByRole('checkbox', { name: 'Select ' + changeDesk.name, exact: true })).toBeVisible();
  await picker.getByRole('button', { name: 'Confirm', exact: true }).click();
  await page.getByRole('button', { name: 'Cancel', exact: true }).click();
  const source = await rest<Change>(page.request, 'POST', '/changes', { capability: 'network.block_ip', selector: { deviceIds: [firewall.id] }, input: { ip: '198.51.100.0/23' }, reason: 'Investigate isolated network scope', ttl: '1h' });
  expect(source.status).toBe('pending_approval');
  const linked = () => rest<{ items: DispatchRecord[] }>(page.request, 'GET', `/dispatch-records?sourceChangeId=${source.id}&pageSize=100`);
  await expect.poll(async () => (await linked()).items.filter(r => r.result === 'created').length).toBe(1);
  const reviewer = await rest<{ user: { id: number } }>(page.request, 'POST', '/users', { username: 'r26.reviewer', displayName: 'Independent reviewer', password: 'fake-r26-reviewer-password' });
  const roles = await rest<{ items: { id: number; name: string }[] }>(page.request, 'GET', '/roles');
  await rest(page.request, 'POST', '/users/' + reviewer.user.id + '/bindings', { roleId: roles.items.find(role => role.name === 'admin')!.id });
  const context = await browser.newContext({ baseURL: origin });
  try {
    const review = await context.newPage();
    await review.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); });
    await rest(review.request, 'POST', '/auth/login', { username: 'r26.reviewer', password: 'fake-r26-reviewer-password' });
    await rest(review.request, 'POST', '/auth/change-password', { currentPassword: 'fake-r26-reviewer-password', newPassword: 'fake-r26-reviewer-changed' });
    await approve(review, source.id);
    await expect(review.locator('.page-header')).toContainText('Succeeded');
    await expect.poll(async () => (await linked()).items.filter(r => r.result === 'commented').length).toBe(2);
    await expect(review.getByText(/Independent reviewer/).last()).toBeVisible();
    await rollback(review, source.id);
    await expect(review.locator('.page-header')).toContainText('Rolled back');
    await expect.poll(async () => (await linked()).items.filter(r => r.result === 'commented').length).toBe(3);
  } finally { await context.close(); }
  const lifecycle = (await linked()).items.sort((a, b) => a.id - b.id);
  expect(new Set(lifecycle.map(record => record.ticketId)).size).toBe(1);
  const childChanges = await Promise.all(lifecycle.map(record => rest<Change>(page.request, 'GET', '/changes/' + record.changeId)));
  expect(childChanges[0].input.description).toContain('能力：封禁 IP（network.block_ip）');
  expect(childChanges[0].input.description).toContain('目标：198.51.100.0/23');
  expect(childChanges[0].reason).toContain(approvalRule.name);
  for (const [index, status] of ['已批准', '执行成功', '已回滚'].entries()) {
    expect(childChanges[index + 1].input.body).toContain(status);
    expect(childChanges[index + 1].input.body).toContain('ISO：');
  }
  expect(childChanges[1].input.body).toContain('Independent reviewer');
  expect(childChanges[1].input.body).toContain('Independent review including irreversible limitations');
  await page.goto('/changes/' + source.id);
  const tickets = page.getByRole('region', { name: 'Linked tickets', exact: true });
  await expect(tickets.locator('.dispatch-match')).toHaveCount(4);
  await expect(page.locator('.page-header')).toContainText('network.block_ip');
  await expect(page.locator('.detail-grid dt').filter({ hasText: /^reason$/ })).toHaveCount(0);
  await capture(page, testInfo.outputPath('05-linked-change.png'));
  await tickets.getByRole('link', { name: 'Dispatch record #' + lifecycle[0].id, exact: true }).click();
  await expect(page).toHaveURL(new RegExp('recordId=' + lifecycle[0].id));
  await expect(page.getByRole('table').locator('tbody tr')).toHaveCount(1);
  await page.goto('/changes/' + source.id);
  await tickets.getByRole('link', { name: 'View dispatch records', exact: true }).click();
  await expect(page).toHaveURL(new RegExp('sourceChangeId=' + source.id));
  await expect(page.getByRole('table').locator('tbody tr')).toHaveCount(4);
  await page.getByRole('link', { name: 'Change #' + source.id, exact: true }).first().click();
  await expect(page).toHaveURL(new RegExp('/changes/' + source.id + '$'));
  await page.getByRole('button', { name: 'Switch language', exact: true }).click();
  await page.getByRole('button', { name: '切换主题', exact: true }).click();
  await expect(page.getByRole('region', { name: '联动工单', exact: true })).toBeVisible();
  await capture(page, testInfo.outputPath('06-linked-change-zh-dark.png'));
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  expect(errors).toEqual([]);
});
