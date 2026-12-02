import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import App from '../App';
import i18n from '../lib/i18n';

const requirements = ['指派必须同时提供团队和处理人数字 ID / Assignment requires team and agent IDs'];
const devices = ['supported', 'unsupported', 'constrained'].map((status, i) => ({ id: i + 1, name: 'Desk ' + status, vendor: 'Example', labels: { role: 'itsm' }, capabilities: ['ticket.create'], ticketTypes: ['incident'], assignment: { incident: { assignment_group: { status, requirements: status === 'constrained' ? requirements : [] }, assignee: { status, requirements: status === 'constrained' ? requirements : [] } } } }));
const rule = { id: 1, name: 'Routing', enabled: true, order: 1, type: 'event', kind: 'event', filter: {}, target: { labels: { role: 'itsm' } }, cmdb: {}, ticketType: 'incident', template: { title: 'Alert', description: '${detail}', priority: 'p3', priorityMap: {}, assignmentGroup: '${asset.owner_group}', assignee: '${asset.owner}', category: '' }, dedupKeyTemplate: '${host_ip}', windowSeconds: 3600, windowLimit: 3, suppressionSeconds: 0, continueMatching: false };
let saved = 0;
beforeEach(async () => {
  saved = 0; await i18n.changeLanguage('en');
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(String(input), 'http://localhost').pathname.replace('/api/v1', '');
    if (path === '/auth/me') return Response.json({ user: { id: 1, username: 'operator', mustChangePassword: false }, permissions: ['dispatch:read', 'dispatch:write', 'dispatch:execute', 'change:create', 'change:read', 'data:search'], scope: { all: true, selectors: [] } });
    if (path === '/dispatch-targets') return Response.json({ items: devices, total: devices.length });
    if (path === '/dispatch-rules/1' && init?.method === 'PUT') { saved++; return Response.json({ ...rule, warnings: [{ deviceId: 3, deviceName: devices[2].name, fields: ['assignment_group', 'assignee'], requirements, message: 'Runtime check required' }] }); }
    if (path === '/dispatch-rules') return Response.json({ items: [rule], total: 1 });
    if (path === '/dispatch-records') return Response.json({ items: [{ id: 3, sourceChangeId: 9, changeId: 10, result: 'commented', eventStatus: 'canceled', comment: 'secfabric 变更 #9：已取消\n操作人：撤回操作员\n撤回备注：已结束', createdAt: '2026-10-29T01:00:00Z' }], total: 1 });
    if (path === '/data/kinds') return Response.json({ items: [{ key: 'event', title: { en: 'Event' }, fields: [], data_types: [] }] });
    return Response.json({ items: [], total: 0 });
  }));
});
afterEach(() => vi.unstubAllGlobals());
function mount(path: string) { render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter initialEntries={[path]}><App /></MemoryRouter></QueryClientProvider>); }
it.each(['en', 'zh-CN'])('R27 assignment hints cover every label-selected target in %s', async language => {
  await i18n.changeLanguage(language); mount('/dispatch-rules');
  await userEvent.click(await screen.findByRole('button', { name: language === 'en' ? 'Edit' : '编辑' }));
  const dialog = screen.getByRole('dialog');
  expect((await within(dialog).findAllByText(language === 'en' ? /Desk unsupported: Unsupported; leave blank for ITSM assignment/ : /Desk unsupported：不支持，留空由 ITSM 分派/)).length).toBe(2);
  expect(within(dialog).getAllByText(language === 'en' ? /Assignment requires team and agent IDs/ : /指派必须同时提供团队和处理人数字 ID/)).toHaveLength(2);
  expect(within(dialog).getAllByText(language === 'en' ? /Desk supported: Supported/ : /Desk supported：支持/)).toHaveLength(2);
});
it('R27 saves once and keeps the returned warning visible', async () => {
  mount('/dispatch-rules'); await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
  await userEvent.click(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByText('Rule saved with warnings. Check rendered assignment values before dispatch.')).toBeVisible();
  await userEvent.click(screen.getByRole('button', { name: 'Done' })); expect(saved).toBe(1);
});
it.each(['en', 'zh-CN'])('R27 page explanations and cancellation comment in %s', async language => {
  await i18n.changeLanguage(language); mount('/dispatch-rules');
  expect(await screen.findByText(language === 'en' ? 'Decide which alerts become tickets, which ITSM receives them, which group or person handles them, and how repeated alerts are merged or suppressed. Rules are evaluated from top to bottom; the first match stops unless the rule continues matching.' : '决定哪些告警要建工单、发到哪个 ITSM、交给哪个组或人，以及重复告警如何合并或抑制。规则从上到下依次匹配，命中第一条即停止，可设为继续匹配。')).toBeVisible();
  expect(screen.getByText(language === 'en' ? /Rules never scan alerts on their own/ : /规则不会自动扫描告警/)).toBeVisible();
  await userEvent.click(screen.getByRole('link', { name: language === 'en' ? 'Dispatch records' : '派单记录' }));
  expect(await screen.findByText(language === 'en' ? 'The outcome of every dispatch — created, commented, duplicate, suppressed or failed — with its ticket, change and failure reason. Event contents are not stored.' : '每次派单的结果：新建、追加评论、重复、抑制或失败，以及对应的工单、变更与失败原因。不保存事件原文。')).toBeVisible();
  expect(await screen.findByText(/撤回备注：已结束/)).toBeVisible();
});
