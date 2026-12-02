import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import App from '../App';
import { ResultsTable } from '../data-search/table';
import type { DataField } from '../data-search/types';
import i18n from '../lib/i18n';
import '../data-search/i18n';

const field = (key: string): DataField => ({ key, title: { en: key, zh: key }, type: 'STRING', tier: 'core', facet: true, default_column: true, operators: ['eq', 'ne', 'exists'] });
const rule = {
  id: 1, name: 'Security routing', enabled: true, order: 1, type: 'event', kind: 'event',
  filter: { field: 'host_ip', op: 'exists' }, target: { deviceIds: [7] }, cmdb: {}, ticketType: 'incident',
  template: { title: 'Alert ${host_ip}', description: '${host_name}', priority: 'p2', priorityMap: {}, assignmentGroup: '${asset.owner_group}', category: '', assignee: '' },
  dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 10, suppressionSeconds: 300, continueMatching: false,
  createdAt: '2026-10-19T00:00:00Z', updatedAt: '2026-10-19T00:00:00Z',
};
const match = { ruleId: 1, ruleName: 'Security routing', deviceId: 7, ticket: { title: 'Alert 192.0.2.8', priority: 'p2', assignment_group: 'Security' }, dedupKey: '192.0.2.8', result: 'preview', changeId: 0, ticketId: '', ticketNumber: '', ticketUrl: '', enrichmentError: '', suppressedCount: 0 };
let permissions: string[], requests: { path: string; method: string; body: Record<string, unknown> }[];
let rules: typeof rule[];
let previewMatches: typeof match[];
beforeEach(async () => {
  await i18n.changeLanguage('en');
  permissions = ['dispatch:read', 'dispatch:write', 'dispatch:execute', 'change:create', 'change:read', 'data:search', 'device:read'];
  requests = []; rules = [structuredClone(rule), { ...structuredClone(rule), id: 2, name: 'Fallback routing', order: 2 }];
  previewMatches = [match];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input).replace('/api/v1', '').split('?')[0], method = init?.method ?? 'GET';
    const body = init?.body ? JSON.parse(String(init.body)) : {};
    requests.push({ path, method, body });
    if (path === '/auth/me') return Response.json({ user: { id: 1, username: 'operator', mustChangePassword: false }, permissions, scope: { all: true, selectors: [] } });
    if (path === '/dispatch-rules/order') { rules = (body.ids as number[]).map(id => rules.find(r => r.id === id)!); return Response.json({}); }
    if (path === '/dispatch-rules/1' && method === 'PUT') { rules[0] = { ...rules[0], ...body }; return Response.json(rules[0]); }
    if (path === '/dispatch-rules/1' && method === 'DELETE') { rules = rules.filter(r => r.id !== 1); return Response.json({}); }
    if (path === '/dispatch-rules/1') return Response.json(rules.find(r => r.id === 1));
    if (path === '/dispatch-rules') return Response.json({ items: rules, total: rules.length });
    if (path === '/dispatches/preview') return Response.json({ matches: previewMatches });
    if (path === '/dispatches') return Response.json({ matches: [{ ...match, result: 'created', changeId: 42, ticketNumber: 'INC0042' }] });
    if (path === '/dispatch-records') return Response.json({ items: [{ ...match, id: 1, sourceChangeId: 0, result: 'suppressed', suppressedCount: 3, createdAt: rule.createdAt }], total: 1 });
    if (path === '/data/kinds') return Response.json({ items: [{ key: 'event', title: { en: 'Events' }, fields: [field('host_ip'), field('host_name')], data_types: [], reserved: false }, { key: 'asset', fields: [field('owner_group'), field('raw')], title: { en: 'Assets' }, data_types: [], reserved: false }] });
    if (path === '/devices' || path === '/changes/devices' || path === '/dispatch-targets') return Response.json({ items: [{ id: 7, name: 'Test ITSM', vendor: 'Example', capabilities: ['ticket.create'], ticketTypes: ['incident', 'change'], labels: { role: 'itsm' }, enabled: true, healthStatus: 'healthy' }], total: 1 });
    return Response.json({ items: [] });
  }));
});
afterEach(() => vi.unstubAllGlobals());
function wrapper({ children }: { children: React.ReactNode }) {
  return <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter>{children}</MemoryRouter></QueryClientProvider>;
}
function mount(path: string) {
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter initialEntries={[path]}><App /></MemoryRouter></QueryClientProvider>);
}

it('R23 edits an ownership condition using the shared filter editor and preserves dispatch controls', async () => {
  const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click((await screen.findAllByRole('button', { name: 'Edit' }))[0]);
  await user.click(screen.getByRole('button', { name: 'Edit conditions' }));
  await user.click(screen.getByRole('option', { name: /asset.owner_group/ }));
  expect(screen.queryByRole('option', { name: /asset.raw/ })).not.toBeInTheDocument();
  await user.type(screen.getByLabelText('Value'), 'Security');
  await user.click(screen.getByRole('button', { name: 'Confirm' }));
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.path === '/dispatch-rules/1' && r.method === 'PUT')?.body).toMatchObject({
    filter: { field: 'asset.owner_group', op: 'eq', value: 'Security' }, target: { deviceIds: [7] },
    template: { assignmentGroup: '${asset.owner_group}', priority: 'p2' }, windowSeconds: 3600, windowLimit: 10,
  }));
  const payload = requests.find(r => r.path === '/dispatch-rules/1' && r.method === 'PUT')!.body;
  for (const readonly of ['id', 'createdAt', 'updatedAt']) expect(payload).not.toHaveProperty(readonly);
});
it('R23 persists the ordered rule IDs and confirms deletion', async () => {
  const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click(await screen.findByRole('button', { name: 'Move Security routing down' }));
  await waitFor(() => expect(requests.find(r => r.path === '/dispatch-rules/order')?.body).toEqual({ ids: [2, 1] }));
  const row = screen.getByText('Security routing').closest('tr')!;
  await user.click(within(row).getByRole('button', { name: 'Delete' }));
  expect(requests.some(r => r.method === 'DELETE')).toBe(false);
  await user.click(screen.getByRole('button', { name: 'Confirm' }));
  await waitFor(() => expect(screen.queryByText('Security routing')).not.toBeInTheDocument());
});
it('R23 preview validates sample JSON, renders matched ticket and never executes from the rule page', async () => {
  const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click(await screen.findByRole('button', { name: 'Preview rules' }));
  const sample = screen.getByLabelText('Sample event (JSON)');
  await user.clear(sample); await user.type(sample, 'invalid');
  await user.click(screen.getByRole('button', { name: 'Run preview' }));
  expect(await screen.findByText('Enter a JSON object.')).toBeVisible();
  expect(requests.some(r => r.path === '/dispatches/preview')).toBe(false);
  await user.clear(sample); await user.paste('{"host_ip":"192.0.2.8"}');
  await user.click(screen.getByRole('button', { name: 'Run preview' }));
  expect(await screen.findByText('Alert 192.0.2.8')).toBeVisible();
  expect(screen.queryByRole('button', { name: 'Confirm dispatch' })).not.toBeInTheDocument();
  expect(requests.some(r => r.path === '/dispatches')).toBe(false);
});
function results() {
  render(<ResultsTable rows={[{ host_ip: '192.0.2.8', host_name: 'test-host', raw: { secret: 'fake-sensitive' } }]} fields={[field('host_ip'), field('host_name')]} columns={['host_ip']} sort={[]} onSort={() => {}} capabilities={[]} permissions={permissions} reason="Investigate test alert" onInvestigate={() => {}} />, { wrapper });
}
it('R23 result-row dispatch previews first, requires a reason and only executes the confirmed event', async () => {
  const user = userEvent.setup(); results();
  await user.click(screen.getByRole('button', { name: 'Dispatch' }));
  expect(await screen.findByText('Alert 192.0.2.8')).toBeVisible();
  expect(requests.some(r => r.path === '/dispatches')).toBe(false);
  const reason = screen.getByLabelText('Reason');
  await user.clear(reason);
  expect(screen.getByRole('button', { name: 'Confirm dispatch' })).toBeDisabled();
  await user.type(reason, 'Investigate test alert');
  await user.click(screen.getByRole('button', { name: 'Confirm dispatch' }));
  expect(await screen.findByText('INC0042')).toBeVisible();
  expect(screen.getByRole('link', { name: 'Change #42' })).toHaveAttribute('href', '/changes/42');
  expect(requests.find(r => r.path === '/dispatches')?.body).toMatchObject({ kind: 'event', event: { host_ip: '192.0.2.8', host_name: 'test-host' }, reason: 'Investigate test alert' });
  expect((requests.find(r => r.path === '/dispatches')?.body.event as object)).not.toHaveProperty('raw');
});
it('R23 expanded result detail also offers dispatch and empty preview cannot execute', async () => {
  previewMatches = []; const user = userEvent.setup(); results();
  await user.click(screen.getByRole('button', { name: 'Expand row 1' }));
  await user.click(within(document.querySelector('.ds-row-detail')!).getByRole('button', { name: 'Dispatch' }));
  expect(await screen.findByText('No rules matched. Adjust the event or rule conditions.')).toBeVisible();
  expect(screen.getByRole('button', { name: 'Confirm dispatch' })).toBeDisabled();
});
it.each([{ granted: ['dispatch:execute'] }, { granted: ['change:create'] }, { granted: ['dispatch:read'] }])('R23 result dispatch requires both execute and change permissions: $granted', ({ granted }) => {
  permissions = granted; results();
  expect(screen.queryByRole('button', { name: 'Dispatch' })).not.toBeInTheDocument();
});
it('R23 read-only rules hide mutations and records show suppression counts', async () => {
  permissions = ['dispatch:read']; mount('/dispatch-records');
  expect(await screen.findByText('Suppressed', { selector: '.badge' })).toBeVisible();
  expect(screen.getByText('3')).toBeVisible();
  await userEvent.click(screen.getByRole('link', { name: 'Dispatch rules' }));
  await screen.findByText('Security routing');
  expect(screen.queryByRole('button', { name: 'New rule' })).not.toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Preview rules' })).not.toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
});
it('R23 result detail drawer provides the same preview-first dispatch flow', async () => {
  const user = userEvent.setup(); results();
  await user.click(screen.getByRole('button', { name: 'Expand row 1' }));
  await user.click(screen.getByRole('button', { name: 'Details' }));
  const drawer = screen.getByRole('dialog', { name: 'Details' });
  expect(within(drawer).getByText('test-host')).toBeVisible();
  await user.click(within(drawer).getByRole('button', { name: 'Dispatch' }));
  expect(await screen.findByText('Alert 192.0.2.8')).toBeVisible();
  expect(requests.some(r => r.path === '/dispatches')).toBe(false);
});
it('R23 new approval rule fixes the event kind and change ticket type, and saves flood controls', async () => {
  const user = userEvent.setup(); mount('/dispatch-rules');
  await user.click(await screen.findByRole('button', { name: 'New rule' }));
  const editor = screen.getByRole('dialog', { name: 'New rule' });
  await user.type(within(editor).getByLabelText('Name'), 'Approval routing');
  await user.selectOptions(within(editor).getByLabelText('Rule type'), 'change_approval');
  expect(within(editor).getByLabelText('Data kind')).toBeDisabled();
  expect(within(editor).getByLabelText('Ticket type')).toHaveValue('change');
  const target = within(editor).getByRole('group', { name: 'Target ITSM' });
  await user.click(within(target).getByRole('button', { name: 'Select Target ITSM' }));
  const picker = screen.getByRole('dialog', { name: 'Target ITSM' });
  await user.click(within(picker).getByRole('checkbox', { name: 'Select Test ITSM' }));
  await user.click(within(picker).getByRole('button', { name: 'Confirm' }));
  await user.click(within(editor).getByLabelText('Continue matching later rules'));
  await user.click(within(editor).getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(requests.find(r => r.path === '/dispatch-rules' && r.method === 'POST')?.body).toMatchObject({
    name: 'Approval routing', type: 'change_approval', kind: 'event', ticketType: 'change', target: { deviceIds: [7] }, continueMatching: true,
    windowSeconds: 3600, windowLimit: 10, suppressionSeconds: 300,
  }));
  expect(requests.find(r => r.path === '/dispatch-rules' && r.method === 'POST')!.body).not.toHaveProperty('id');
});
it.each(['en', 'zh-CN'])('R23 dispatch permission labels and records are localized in %s', async language => {
  await i18n.changeLanguage(language); mount('/dispatch-records');
  expect(await screen.findByRole('heading', { name: language === 'en' ? 'Dispatch records' : '派单记录', level: 1 })).toBeVisible();
  expect(await screen.findByText(language === 'en' ? 'Suppressed' : '已抑制', { selector: '.badge' })).toBeVisible();
});

it('R23 rules recover from a list error and show next-step guidance when empty', async () => {
  const original = globalThis.fetch;
  let unavailable = true;
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).includes('/dispatch-rules') && unavailable) {
      return Promise.resolve(Response.json({ code: 'SF_INTERNAL', message: 'Synthetic list outage', details: {}, requestId: 'fake-r23' }, { status: 500 }));
    }
    return original(input, init);
  }));
  rules = []; mount('/dispatch-rules');
  expect(await screen.findByRole('alert')).toBeVisible();
  expect(screen.getByText(/fake-r23/)).toBeVisible();
  unavailable = false;
  await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
  expect(await screen.findByText(i18n.t('dispatch.empty'))).toBeVisible();
  expect(screen.getByText(i18n.t('dispatch.emptyHelp'))).toBeVisible();
  expect(screen.getByRole('button', { name: 'New rule' })).toBeEnabled();
});

it('R23 record loading resolves to an empty state with next-step guidance', async () => {
  const original = globalThis.fetch;
  let complete!: (value: Response) => void;
  const pending = new Promise<Response>(resolve => { complete = resolve; });
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) =>
    String(input).includes('/dispatch-records') ? pending : original(input, init)));
  mount('/dispatch-records');
  await screen.findByRole('heading', { name: 'Dispatch records', level: 1 });
  expect((await screen.findAllByLabelText('Loading…'))[0]).toBeVisible();
  complete(Response.json({ items: [], total: 0 }));
  expect(await screen.findByText(i18n.t('dispatch.recordsEmpty'))).toBeVisible();
  expect(screen.getByText(i18n.t('dispatch.recordsEmptyHelp'))).toBeVisible();
});

it('R23 uncertain execution retries preserve the previewed event and idempotency key', async () => {
  const original = globalThis.fetch, attempts: Record<string, unknown>[] = [];
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).endsWith('/dispatches')) {
      attempts.push(JSON.parse(String(init?.body)));
      if (attempts.length === 1) return Promise.reject(new Error('Synthetic connection lost'));
    }
    return original(input, init);
  }));
  const user = userEvent.setup(); results();
  await user.click(screen.getByRole('button', { name: 'Dispatch' }));
  await screen.findByText('Alert 192.0.2.8');
  await user.click(screen.getByRole('button', { name: 'Confirm dispatch' }));
  expect(await screen.findByText(i18n.t('common.error'))).toBeVisible();
  await user.click(screen.getByRole('button', { name: 'Confirm dispatch' }));
  expect(await screen.findByText('INC0042')).toBeVisible();
  expect(attempts).toHaveLength(2);
  expect(attempts[0].idempotencyKey).toEqual(expect.any(String));
  expect(attempts[1]).toEqual(attempts[0]);
});

it.each(['en', 'zh-CN'])('R23 blocked lifecycle delivery explains the current initiator access failure in %s', async language => {
  const original = globalThis.fetch;
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).includes('/dispatch-records')) return Promise.resolve(Response.json({
      items: [{ ...match, id: 1, sourceChangeId: 12, result: 'blocked', failureCode: 'SF_FORBIDDEN', createdAt: rule.createdAt }], total: 1,
    }));
    return original(input, init);
  }));
  await i18n.changeLanguage(language); mount('/dispatch-records');
  expect(await screen.findByText(language === 'en' ? 'Blocked by current access' : '当前权限阻止', { selector: '.badge' })).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'The initiator no longer has the required permission or device scope.' : '发起人当前权限或设备范围不再允许投递。')).toBeVisible();
  expect(screen.getByRole('link', { name: language === 'en' ? 'Change #12' : '变更 #12' })).toHaveAttribute('href', '/changes/12');
});
