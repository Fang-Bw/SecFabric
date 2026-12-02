import { expect, test, type APIRequestContext, type Page } from '@playwright/test';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { captureFullPage as capture } from '../e2e-support/capture.mjs';
import type { DispatchRecord, DispatchRule } from '../src/lib/dispatch';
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
    name: label, packageName: name, packageVersion: entry.version, labels: { stage: 'r27' },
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

test('R27 assignment rejection, saved warning and canceled approval comment', async ({ page }, info) => {
  const errors: string[] = []; page.on('pageerror', error => errors.push(error.message));
  const origin = `http://127.0.0.1:${process.env.SF_E2E_PORT}`;
  await page.route('**/*', route => new URL(route.request().url()).origin === origin ? route.continue() : route.abort());
  await page.addInitScript(() => { localStorage.setItem('secfabric-language', 'en'); localStorage.setItem('secfabric-theme', 'light'); });
  await rest(page.request, 'POST', '/auth/login', { username: 'admin', password: 'fake-e2e-bootstrap-password' });
  await rest(page.request, 'POST', '/auth/change-password', { currentPassword: 'fake-e2e-bootstrap-password', newPassword: 'fake-r27-changed-password' });
  const jira = await install(page.request, 'jira-cloud-v3', 'itsm/jira-cloud-v3', 'api_token', { email: 'fake-jira@example.invalid', project_key: 'SF' }, 'Jira assignment test');
  const itop = await install(page.request, 'itop-itsm-v3', 'itsm/itop-itsm-v3', 'password', { username: 'demo', organization_id: '1', caller_id: '1', service_id: '1', ticket_class: 'Incident' }, 'iTop assignment test');
  const desk = await install(page.request, 'servicenow-itsm', 'itsm/servicenow-itsm', 'password', { username: 'demo', table: 'change_request' }, 'Change desk');
  const fw = await install(page.request, 'demo-firewall', 'demo/demo-firewall', 'password', { username: 'demo' }, 'Cancellation target');
  await page.goto('/dispatch-rules');
  await expect(page.getByText(/Rules never scan alerts on their own/)).toBeVisible();
  await page.getByRole('button', { name: 'New rule', exact: true }).click();
  const editor = page.getByRole('dialog', { name: 'New rule', exact: true });
  await editor.getByRole('textbox', { name: 'Name', exact: true }).fill('R27 assignment');
  await selectDevice(page, 'Target ITSM', jira.name);
  await expect(editor.getByText(/Jira assignment test: Unsupported; leave blank for ITSM assignment/)).toBeVisible();
  await editor.getByRole('textbox', { name: 'Title template', exact: true }).fill('Assignment check');
  await editor.getByRole('textbox', { name: 'Description template', exact: true }).fill('Assignment test');
  await editor.getByRole('textbox', { name: 'Assignment group', exact: true }).fill('Operations');
  const refused = page.waitForResponse(response => response.url().endsWith('/dispatch-rules') && response.request().method() === 'POST');
  await editor.getByRole('button', { name: 'Save', exact: true }).click();
  expect((await refused).status()).toBe(400);
  await expect(editor.getByText('SF_PRECHECK_FAILED', { exact: true })).toBeVisible();
  await capture(page, info.outputPath('01-assignment-rejected.png'));
  await editor.getByRole('button', { name: 'Select Target ITSM', exact: true }).click();
  const picker = page.getByRole('dialog', { name: 'Target ITSM', exact: true });
  await picker.getByRole('checkbox', { name: 'Select ' + jira.name, exact: true }).uncheck();
  await picker.getByRole('checkbox', { name: 'Select ' + itop.name, exact: true }).check();
  await picker.getByRole('button', { name: 'Confirm', exact: true }).click();
  await expect(editor.getByText(/Assignment requires team and agent IDs/).first()).toBeVisible();
  await editor.getByRole('textbox', { name: 'Assignment group', exact: true }).fill('${asset.owner_group}');
  await editor.getByRole('textbox', { name: 'Assignee', exact: true }).fill('${asset.owner}');
  const accepted = page.waitForResponse(response => response.url().endsWith('/dispatch-rules') && response.request().method() === 'POST');
  await editor.getByRole('button', { name: 'Save', exact: true }).click();
  const response = await accepted; expect(response.status()).toBe(200); expect((await response.json()).warnings).toHaveLength(1);
  await expect(page.getByText('Rule saved with warnings. Check rendered assignment values before dispatch.', { exact: true })).toBeVisible();
  await capture(page, info.outputPath('02-assignment-warning.png'));
  await page.getByRole('button', { name: 'Done', exact: true }).click();
  const rules = await rest<{ items: DispatchRule[] }>(page.request, 'GET', '/dispatch-rules'); expect(rules.items).toHaveLength(1);
  await rest(page.request, 'POST', '/dispatch-rules', {
    name: 'Cancellation linkage', enabled: true, type: 'change_approval', kind: 'event', target: { deviceIds: [desk.id] }, ticketType: 'change', template: { title: 'Approval: ${action}', description: '${detail}', priority: 'p3' }, dedupKeyTemplate: '${object}', windowSeconds: 3600, windowLimit: 10,
  });
  const change = await rest<{ id: number; status: string }>(page.request, 'POST', '/changes', { capability: 'network.block_ip', selector: { deviceIds: [fw.id] }, input: { ip: '198.51.100.0/23' }, reason: 'Isolated cancellation test', ttl: '1h' });
  expect(change.status).toBe('pending_approval');
  const records = () => rest<{ items: DispatchRecord[] }>(page.request, 'GET', '/dispatch-records?sourceChangeId=' + change.id);
  await expect.poll(async () => (await records()).items.filter(r => r.result === 'created').length).toBe(1);
  const canceled = await rest<{ status: string }>(page.request, 'POST', `/changes/${change.id}/cancel`, { comment: '演练结束，撤回处置' }); expect(canceled.status).toBe('canceled');
  await expect.poll(async () => (await records()).items.filter(r => r.eventStatus === 'canceled' && r.result === 'commented').length).toBe(1);
  const comment = (await records()).items.find(r => r.eventStatus === 'canceled')!;
  expect(comment.comment).toContain('已取消'); expect(comment.comment).toContain('撤回备注：演练结束，撤回处置'); expect(comment.comment).toContain('ISO：');
  await page.goto('/changes/' + change.id);
  await expect(page.getByRole('region', { name: 'Linked tickets', exact: true }).getByText(/撤回备注：演练结束，撤回处置/)).toBeVisible();
  await capture(page, info.outputPath('03-canceled-linked-ticket.png'));
  await page.goto('/dispatch-records?sourceChangeId=' + change.id);
  await expect(page.getByText(/撤回备注：演练结束，撤回处置/)).toBeVisible();
  await capture(page, info.outputPath('04-canceled-dispatch-record.png'));
  await page.getByRole('button', { name: 'Switch language', exact: true }).click();
  await page.getByRole('button', { name: '切换主题', exact: true }).click();
  await expect(page.getByText(/每次派单的结果：新建、追加评论、重复、抑制或失败/)).toBeVisible();
  await capture(page, info.outputPath('05-canceled-zh-dark.png'));
  expect(errors).toEqual([]);
});
