import { readFileSync } from 'node:fs';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import App from '../App';
import i18n from '../lib/i18n';

const field = (key: string, extra = {}) => ({ key, title: { en: key, zh: key }, type: 'STRING', tier: 'core', facet: true, default_column: true, operators: ['eq', 'exists'], ...extra });
const devices = [
  { id: 7, name: 'Incident desk', vendor: 'Example', labels: {}, capabilities: ['ticket.create'], ticketTypes: ['incident'] },
  { id: 8, name: 'Change desk', vendor: 'Example', labels: {}, capabilities: ['ticket.create'], ticketTypes: ['change'] },
  { id: 9, name: 'Asset inventory', vendor: 'Example', labels: {}, capabilities: ['asset.lookup'], ticketTypes: [] },
];
const rule = { id: 1, name: 'Security routing', enabled: true, order: 1, type: 'event', kind: 'event', filter: { field: 'severity', op: 'eq', value: 3 }, target: { deviceIds: [7] }, cmdb: {}, ticketType: 'incident', template: { title: '${host_name}', description: '${detail}', priority: 'p3', priorityField: 'severity', priorityMap: { '3': 'p1' }, assignmentGroup: '', category: '', assignee: '' }, dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 3, suppressionSeconds: 300, continueMatching: false, targetDevices: [devices[0]], hits24h: 12, failures24h: 2 };
const record = { id: 21, ruleId: 1, ruleName: rule.name, deviceId: 7, deviceName: devices[0].name, deviceVendor: devices[0].vendor, dedupKey: '192.0.2.8', result: 'failed', changeId: 42, sourceChangeId: 11, ticketNumber: 'INC0042', ticketId: '42', ticketUrl: 'https://example.test/tickets/42', failureCode: 'SF_UPSTREAM_HTTP', failureMessage: 'The ticket service rejected the request.', enrichmentError: 'SF_ASSET_LOOKUP_EMPTY', enrichmentMethod: '', suppressedCount: 0, createdAt: '2026-10-28T01:00:00Z' };
let rules = [rule], records = [record], requests: { url: URL; method: string; body: Record<string, unknown> }[];
beforeEach(async () => {
  await i18n.changeLanguage('en'); rules = [structuredClone(rule)]; records = [structuredClone(record)]; requests = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'http://localhost'), path = url.pathname.replace('/api/v1', ''), method = init?.method ?? 'GET', body = init?.body ? JSON.parse(String(init.body)) : {};
    requests.push({ url, method, body });
    if (path === '/auth/me') return Response.json({ user: { id: 1, username: 'operator', mustChangePassword: false }, permissions: ['dispatch:read', 'dispatch:write', 'dispatch:execute', 'change:create', 'change:read', 'device:read', 'data:search'], scope: { all: true, selectors: [] } });
    if (path === '/dispatch-rules/1' && method === 'PUT') return Response.json({ ...rule, ...body });
    if (path === '/dispatch-rules') return Response.json({ items: rules, total: rules.length });
    if (path === '/dispatch-targets') return Response.json({ items: devices, total: devices.length });
    if (path === '/dispatch-records') {
      const selected = url.searchParams.has('recordId') ? records.filter(record => String(record.id) === url.searchParams.get('recordId')) : records;
      const size = Number(url.searchParams.get('pageSize') ?? 20), page = Number(url.searchParams.get('page') ?? 1);
      return Response.json({ items: selected.slice((page - 1) * size, page * size), total: selected.length });
    }
    if (path === '/dispatches/preview') return Response.json({ matches: [] });
    if (path === '/data/kinds') return Response.json({ items: [
      { key: 'event', title: { en: 'Events', zh: '事件' }, fields: [field('host_ip'), field('host_name'), field('severity', { type: 'NUMBER', enum: [{ value: 3, title: { en: 'High', zh: '高危' } }] })], data_types: [], reserved: false },
      { key: 'alert', title: { en: 'Alerts', zh: '告警' }, fields: [field('alert_name'), field('severity', { type: 'NUMBER', enum: [{ value: 3, title: { en: 'High', zh: '高危' } }] })], data_types: [], reserved: false },
    ] });
    if (path === '/changes/11') return Response.json({ id: 11, capability: 'network.block_ip', capabilityTitle: { en: 'Block IP', zh: '封禁 IP' }, input: { ip: '192.0.2.8', reason: 'Investigate alert' }, reason: 'Investigate alert', risk: 'L2', status: 'succeeded', requesterName: 'Analyst', requesterUserId: 1, approvalsRequired: 1, createdAt: record.createdAt, plan: [], targets: [], timeline: [], approvals: [{ approverId: 2, approverName: 'Security reviewer', decision: 'approved', comment: 'Reviewed', createdAt: record.createdAt }] });
    return Response.json({ items: [], total: 0 });
  }));
});
afterEach(() => vi.unstubAllGlobals());
function mount(path: string) { render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter initialEntries={[path]}><App /></MemoryRouter></QueryClientProvider>); }
async function editor() { mount('/dispatch-rules'); await userEvent.click((await screen.findAllByRole('button', { name: 'Edit' }))[0]); return screen.getByRole('dialog', { name: 'Edit dispatch rule' }); }

it('R26 rule list shows device vendor, condition, type and 24 hour counts', async () => {
  mount('/dispatch-rules');
  const row = (await screen.findByText(rule.name)).closest('tr')!;
  expect(within(row).getByText('Incident desk · Example')).toBeVisible();
  expect(within(row).getByText(/severity.*High/)).toBeVisible();
  expect(within(row).getByText('Incident')).toBeVisible();
  expect(within(row).getByText('12')).toBeVisible(); expect(within(row).getByText('2')).toBeVisible();
});
it('R26 searchable shared selector limits ticket types and CMDB capabilities', async () => {
  const user = userEvent.setup(), dialog = await editor();
  await user.click(within(dialog).getByRole('button', { name: 'Select Target ITSM' }));
  let picker = screen.getByRole('dialog', { name: 'Target ITSM' });
  expect(within(picker).getByRole('checkbox', { name: 'Select Incident desk' })).toBeVisible();
  expect(within(picker).queryByRole('checkbox', { name: 'Select Change desk' })).not.toBeInTheDocument();
  expect(within(picker).queryByRole('checkbox', { name: 'Select Asset inventory' })).not.toBeInTheDocument();
  await user.type(within(picker).getByRole('searchbox'), 'missing'); expect(within(picker).queryByRole('checkbox')).not.toBeInTheDocument();
  await user.click(within(picker).getByRole('button', { name: 'Confirm' }));
  await user.click(within(dialog).getByRole('button', { name: 'Select CMDB enrichment' }));
  picker = screen.getByRole('dialog', { name: 'CMDB enrichment' });
  expect(within(picker).getByRole('checkbox', { name: 'Select Asset inventory' })).toBeVisible();
  expect(within(picker).queryByRole('checkbox', { name: 'Select Incident desk' })).not.toBeInTheDocument();
});
it('R26 changing ticket type clears incompatible explicit targets and approval locks event', async () => {
  const user = userEvent.setup(), dialog = await editor();
  await user.selectOptions(within(dialog).getByLabelText('Data kind'), 'alert');
  await user.selectOptions(within(dialog).getByLabelText('Rule type'), 'change_approval');
  expect(within(dialog).getByLabelText('Data kind')).toHaveValue('event'); expect(within(dialog).getByLabelText('Data kind')).toBeDisabled();
  await user.click(within(dialog).getByRole('button', { name: 'Select Target ITSM' }));
  const picker = screen.getByRole('dialog', { name: 'Target ITSM' });
  expect(within(picker).queryByRole('checkbox', { name: 'Select Incident desk' })).not.toBeInTheDocument();
  await user.click(within(picker).getByRole('checkbox', { name: 'Select Change desk' }));
  await user.click(within(picker).getByRole('button', { name: 'Confirm' }));
  await user.click(within(dialog).getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.method === 'PUT')?.body).toMatchObject({ kind: 'event', ticketType: 'change', target: { deviceIds: [8] } }));
});
it('R26 key value labels and enum titled priority mapping save strict DTO', async () => {
  const user = userEvent.setup(), dialog = await editor(), target = within(dialog).getByRole('group', { name: 'Target ITSM' });
  await user.type(within(target).getByLabelText('Label key'), 'role'); await user.type(within(target).getByLabelText('Label value'), 'itsm');
  await user.click(within(target).getByRole('button', { name: 'Add label' }));
  await user.selectOptions(within(dialog).getByLabelText('3 = High'), 'p2');
  await user.click(within(dialog).getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.method === 'PUT')?.body).toMatchObject({ target: { labels: { role: 'itsm' } }, template: { priorityMap: { '3': 'p2' } } }));
  for (const key of ['targetDevices', 'hits24h', 'failures24h']) expect(requests.find(r => r.method === 'PUT')!.body).not.toHaveProperty(key);
});
it.each(['en', 'zh-CN'])('R26 records show fixed failure, neutral missing assets and safe ticket links in %s', async language => {
  await i18n.changeLanguage(language); mount('/dispatch-records');
  expect((await screen.findAllByText(rule.name)).length).toBeGreaterThan(0);
  expect(screen.getByText('Incident desk · Example')).toBeVisible();
  expect(screen.getByText('SF_UPSTREAM_HTTP')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'The ticket service rejected the request.' : '工单服务拒绝了请求。')).toBeVisible();
  const empty = screen.getByText(language === 'en' ? 'No matching asset' : '未匹配到资产'); expect(empty).not.toHaveClass('field-error');
  expect(screen.getByRole('link', { name: 'INC0042' })).toHaveAttribute('href', record.ticketUrl);
});
it('R26 record filters preserve linked change and send rule, state, and RFC3339 range', async () => {
  const user = userEvent.setup(); mount('/dispatch-records?sourceChangeId=11');
  await screen.findByText('INC0042');
  await user.selectOptions(screen.getByLabelText('Rule'), '1'); await user.selectOptions(screen.getByLabelText('Status'), 'failed');
  const from = screen.getByLabelText('From'), to = screen.getByLabelText('To');
  // Native date-time inputs have deterministic change semantics in jsdom.
  const { fireEvent } = await import('@testing-library/react');
  fireEvent.change(from, { target: { value: '2026-10-27T00:00' } }); fireEvent.change(to, { target: { value: '2026-10-29T00:00' } });
  await waitFor(() => expect(requests.some(r => r.url.searchParams.get('sourceChangeId') === '11' && r.url.searchParams.get('ruleId') === '1' && r.url.searchParams.get('result') === 'failed' && r.url.searchParams.get('from')?.endsWith('Z') && r.url.searchParams.get('to')?.endsWith('Z'))).toBe(true));
});
it('R26 enrichment distinguishes failure, success method and skipped enrichment', async () => {
  records = [{ ...record, id: 1, ticketNumber: 'FAILED', enrichmentError: 'SF_ASSET_LOOKUP_FAILED' }, { ...record, id: 2, ticketNumber: 'MATCHED', enrichmentError: '', enrichmentMethod: 'hostname' }, { ...record, id: 3, ticketNumber: 'SKIPPED', enrichmentError: '', enrichmentMethod: '' }];
  mount('/dispatch-records'); await screen.findByText('SKIPPED');
  expect(within(screen.getByText('FAILED').closest('tr')!).getByText('CMDB enrichment failed; routing continued.')).toHaveClass('field-error');
  expect(within(screen.getByText('MATCHED').closest('tr')!).getByText('Matched by hostname')).toBeVisible();
  expect(within(screen.getByText('SKIPPED').closest('tr')!).queryByText(/CMDB enrichment|Matched by|No matching/)).not.toBeInTheDocument();
});
it('R26 preview defaults to the most common enabled kind and provides typed sample hints', async () => {
  rules = [{ ...rule, kind: 'alert' }, { ...rule, id: 2, kind: 'alert' }, { ...rule, id: 3, enabled: false }];
  const user = userEvent.setup(); mount('/dispatch-rules'); await user.click(await screen.findByRole('button', { name: 'Preview rules' }));
  const dialog = screen.getByRole('dialog'); expect(within(dialog).getByLabelText('Data kind')).toHaveValue('alert');
  await waitFor(() => expect(JSON.parse((within(dialog).getByLabelText('Sample event (JSON)') as HTMLTextAreaElement).value)).toMatchObject({ alert_name: expect.any(String), severity: 3 }));
  await user.click(within(dialog).getByText('Available fields and sample values'));
  expect(within(dialog).getByText(/severity.*3 = High/)).toBeVisible();
});
it('R26 change detail shows titled capability, approver name and linked records without duplicate reason input', async () => {
  mount('/changes/11'); expect(await screen.findByText('Block IP (network.block_ip)')).toBeVisible();
  expect(screen.getByText(/Security reviewer/)).toBeVisible();
  const section = await screen.findByRole('region', { name: 'Linked tickets' });
  expect(within(section).getByRole('link', { name: 'INC0042' })).toHaveAttribute('href', record.ticketUrl);
  expect(within(section).getByText('Incident desk · Example')).toBeVisible();
  expect(within(section).getByRole('link', { name: 'View dispatch records' })).toHaveAttribute('href', '/dispatch-records?sourceChangeId=11');
  expect(document.querySelector('.detail-grid dt')?.textContent).toBe('ip');
  expect(Array.from(document.querySelectorAll('.detail-grid dt')).some(el => el.textContent === 'reason')).toBe(false);
});
it('R26 invalid freeform mapping does not crash when choosing an enum field', async () => {
  const user = userEvent.setup(), dialog = await editor();
  await user.selectOptions(within(dialog).getByLabelText('Priority source field'), 'host_name');
  const mapping = within(dialog).getByLabelText('Priority mapping');
  await user.clear(mapping); await user.type(mapping, 'invalid');
  await user.selectOptions(within(dialog).getByLabelText('Priority source field'), 'severity');
  await user.selectOptions(within(dialog).getByLabelText('3 = High'), 'p2');
  await user.click(within(dialog).getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.method === 'PUT')?.body).toMatchObject({ template: { priorityMap: { '3': 'p2' } } }));
});
it('R26 new rules omit order so the server appends after existing gaps', async () => {
  rules = [{ ...rule, order: 40 }]; const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click(await screen.findByRole('button', { name: 'New rule' }));
  const dialog = screen.getByRole('dialog', { name: 'New rule' });
  await user.type(within(dialog).getByLabelText('Name'), 'Append rule');
  await user.click(within(dialog).getByRole('button', { name: 'Select Target ITSM' }));
  const picker = screen.getByRole('dialog', { name: 'Target ITSM' });
  await user.click(within(picker).getByRole('checkbox', { name: 'Select Incident desk' }));
  await user.click(within(picker).getByRole('button', { name: 'Confirm' }));
  await user.click(within(dialog).getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.method === 'POST')).toBeDefined());
  expect(requests.find(r => r.method === 'POST')!.body).not.toHaveProperty('order');
});

it('R26 record filters only offer persisted statuses accepted by the API', async () => {
  mount('/dispatch-records'); await screen.findByText('INC0042');
  expect(within(screen.getByLabelText('Status')).queryByRole('option', { name: 'Duplicate' })).not.toBeInTheDocument();
});

it('R26 real dictionaries produce kind-specific samples beyond common fields', async () => {
  const common = JSON.parse(readFileSync('../internal/datakind/dict/common.yaml', 'utf8'));
  const definitions = ['alert', 'event'].map(kind => {
    const definition = JSON.parse(readFileSync(`../internal/datakind/dict/${kind}.yaml`, 'utf8'));
    return { ...definition, fields: [...common, ...definition.fields] };
  });
  const original = globalThis.fetch;
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) => String(input).includes('/data/kinds') ? Promise.resolve(Response.json({ items: definitions })) : original(input, init)));
  rules = [{ ...rule, kind: 'alert' }]; const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click(await screen.findByRole('button', { name: 'Preview rules' }));
  const dialog = screen.getByRole('dialog'), sample = () => JSON.parse((within(dialog).getByLabelText('Sample event (JSON)') as HTMLTextAreaElement).value);
  await waitFor(() => expect(sample()).toMatchObject({ kind: 'alert', data_type: 'malware', alert_name: expect.any(String), host_ip: '192.0.2.8' }));
  expect(sample()).not.toHaveProperty('raw'); expect(sample()).not.toHaveProperty('source_device_id');
  await user.selectOptions(within(dialog).getByLabelText('Data kind'), 'event');
  expect(sample()).toMatchObject({ kind: 'event', data_type: 'process_start', action: expect.any(String), detail: expect.any(String) });
  expect(sample()).not.toHaveProperty('alert_name');
});
it('R26 a linked record older than the first page opens its exact record', async () => {
  records = Array.from({ length: 25 }, (_, index) => ({ ...record, id: 25 - index, ticketNumber: 'TICKET-' + (25 - index) }));
  const user = userEvent.setup(); mount('/changes/11');
  await user.click(await screen.findByRole('link', { name: 'Dispatch record #1' }));
  expect(await screen.findByText('TICKET-1')).toBeVisible();
  expect(screen.queryByText('TICKET-25')).not.toBeInTheDocument();
  expect(requests.some(r => r.url.pathname.endsWith('/dispatch-records') && r.url.searchParams.get('recordId') === '1')).toBe(true);
});

it.each(['en', 'zh-CN'])('R28a records identify the dispatch quota in %s', async language => {
  records = [{ ...record, failureCode: 'SF_GUARD_RATE', failureMessage: 'Dispatch rate limit reached for this caller and capability' }];
  await i18n.changeLanguage(language); mount('/dispatch-records');
  expect(await screen.findByText('SF_GUARD_RATE')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'The dispatch rate limit was reached for this caller and capability.' : '此调用者已达到该能力的派单额度上限。')).toBeVisible();
});
