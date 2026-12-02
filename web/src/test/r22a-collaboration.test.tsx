import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import App from '../App';
import { ResponseIntent } from '../components/response-intent';
import type { Change } from '../lib/governance';
import type { Capability } from '../lib/resources';
import i18n from '../lib/i18n';

const at = '2026-10-18T08:00:00Z';
const definition: Capability & { effect: string } = {
  id: 'ticket.create', kind: 'mutation', effect: 'collaboration', risk: 'L1',
  title: { en: 'Create ticket', zh: '创建工单' },
  input: { type: 'object', properties: { title: { type: 'string', title: 'Title' }, ttl: { type: 'string' } }, required: ['title'] },
  output: {}, packageCount: 1, deviceCount: 1, packages: ['itsm@1'], devices: ['ITSM test'],
};

function change(irreversible = false): Change & { effect: string } {
  return {
    id: 42, capability: irreversible ? 'ticket.comment' : 'ticket.create', effect: 'collaboration',
    capabilityTitle: definition.title, input: { title: 'Investigate alert' },
    reason: 'Investigate security alert', risk: 'L1', status: 'succeeded',
    requesterName: 'operator', requesterUserId: 1, canApprove: false, approvalsRequired: 1,
    approvedBy: '', expireAt: null, createdAt: at, updatedAt: at, drift: false, error: '',
    plan: [{ deviceId: 1, deviceName: 'ITSM test', packageName: 'itsm', packageVersion: '1',
      risk: 'L1', status: 'planned', before: {}, steps: [{ id: 'create', operation: 'ticket.create' }],
      rollbackSteps: irreversible ? [] : [{ id: 'cancel', operation: 'ticket.cancel' }],
      irreversible: irreversible ? { en: 'Comments cannot be removed', zh: '评论不能删除' } : undefined,
      riskReasons: irreversible ? ['irreversible'] : [],
    }],
    targets: [{ id: 1, deviceId: 1, deviceName: 'ITSM test', status: 'succeeded', drift: false,
      before: {}, after: {}, attempts: 1, rollbackSteps: [],
      output: { ticket_id: 'test-ticket', number: 'INC0012345', url: 'https://example.invalid/ticket/test-ticket' },
      steps: [{ id: 'create', operation: 'ticket.create', phase: 'apply', status: 'succeeded',
        startedAt: at, finishedAt: at,
        result: { data: { sys_id: 'test-ticket', number: 'INC0012345' }, items: [], latencyMs: 0, insecureTLS: false },
      }],
    }],
    timeline: [], approvals: [], guards: ['rate', 'reason', 'scope', 'batch_size'], dryRun: false, idempotent: false,
  };
}

let detail: Change;
let requests: Record<string, unknown>[];
beforeEach(async () => {
  await i18n.changeLanguage('en');
  detail = change();
  requests = [];
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input).replace('/api/v1', '').split('?')[0];
    if (path === '/auth/me') return Response.json({
      user: { id: 1, username: 'operator', mustChangePassword: false },
      permissions: ['change:read', 'change:create', 'change:rollback', 'change:internal_target'],
      scope: { all: true, selectors: [] },
    });
    if (path === '/changes/capabilities') return Response.json({ items: [definition] });
    if (path === '/changes/devices') return Response.json({ items: [{
      id: 1, name: 'ITSM test', labels: {}, healthStatus: 'healthy', enabled: true,
      packageName: 'itsm', packageVersion: '1',
    }] });
    if (path === '/changes') {
      const body = JSON.parse(String(init?.body));
      requests.push(body);
      return Response.json({ ...detail, dryRun: body.dryRun });
    }
    if (path === '/changes/42') return Response.json(detail);
    return Response.json({ items: [] });
  }));
});
afterEach(() => vi.unstubAllGlobals());

function mount(path: string) {
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
    <MemoryRouter initialEntries={[path]}><App /></MemoryRouter>
  </QueryClientProvider>);
}

it('R22a collaboration form omits TTL and internal-target controls and still requires a reason', async () => {
  const user = userEvent.setup();
  mount('/response?capability=ticket.create');
  await user.click(await screen.findByRole('button', { name: 'Next' }));
  await user.click(screen.getByRole('checkbox', { name: 'Select ITSM test' }));
  await user.click(screen.getByRole('button', { name: 'Next' }));
  expect(screen.queryByLabelText('Time to live')).not.toBeInTheDocument();
  expect(screen.queryByRole('checkbox', { name: 'Allow private targets' })).not.toBeInTheDocument();
  expect(screen.queryByText(/protected targets always remain blocked/)).not.toBeInTheDocument();
  await user.type(screen.getByLabelText('Title'), 'Investigate alert');
  await user.click(screen.getByRole('button', { name: 'Next' }));
  expect(requests).toHaveLength(0);
  await user.type(screen.getByLabelText('Reason'), 'Investigate security alert');
  await user.click(screen.getByRole('button', { name: 'Next' }));
  expect(await screen.findByRole('button', { name: 'Execute now' })).toBeVisible();
  expect(requests[0]).toMatchObject({ capability: 'ticket.create', reason: 'Investigate security alert' });
  expect(requests[0]).not.toHaveProperty('ttl');
  expect(requests[0]).not.toHaveProperty('allowInternal');
  expect(screen.queryByText(/TTL|target and batch thresholds/)).not.toBeInTheDocument();
});

it.each(['en', 'zh-CN'])('R22a collaboration intent keeps rate and batch safeguards without promising TTL or mandatory L2 in %s', async language => {
  await i18n.changeLanguage(language);
  const plan = change(true);
  render(<ResponseIntent plan={plan} definition={definition} />);
  expect(screen.getByText(language === 'en' ? 'Irreversible' : '不可撤销')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'Comments cannot be removed' : '评论不能删除')).toBeVisible();
  expect(screen.getByText(language === 'en'
    ? 'Reason, rate limits and batch-size safeguards apply.' : '原因、速率限制与批量规模护栏继续生效。')).toBeVisible();
  expect(screen.queryByText(/TTL|L2|target and batch thresholds|目标与批量阈值/)).not.toBeInTheDocument();
});

it('R22a ticket creation detail shows the created ticket number and cancellation without an expiry field', async () => {
  mount('/changes/42');
  await screen.findByRole('heading', { name: 'Change #42' });
  expect(screen.queryByText('Expires at')).not.toBeInTheDocument();
  expect(screen.getByText('INC0012345', { selector: 'strong' })).toBeVisible();
  expect(screen.getByText('Reason, rate limits and batch-size safeguards apply.')).toBeVisible();
  expect(screen.getByRole('button', { name: 'Roll back' })).toBeVisible();
});

it('R22a pending collaboration retains batch escalation while omitting target and TTL guard information', async () => {
  detail = change(true);
  detail.status = 'pending_approval';
  detail.risk = 'L2';
  detail.plan[0].riskReasons = ['batch_size', 'irreversible'];
  mount('/changes/42');
  await screen.findByRole('heading', { name: 'Change #42' });
  expect(screen.getByText('Device count exceeds the automatic execution threshold.')).toBeVisible();
  expect(screen.getByText('Independent approval required: 1 reviewer(s).')).toBeVisible();
  expect(screen.queryByText(/TTL|Expires at|network protection|target and batch thresholds|Irreversible; L2/)).not.toBeInTheDocument();
});

it.each(['en', 'zh-CN'])('R22a irreversible collaboration detail exposes no rollback action in %s', async language => {
  await i18n.changeLanguage(language);
  detail = change(true);
  mount('/changes/42');
  await screen.findByRole('heading', { name: language === 'en' ? 'Change #42' : '变更 #42' });
  expect(screen.getAllByText(language === 'en' ? 'Irreversible' : '不可撤销')[0]).toBeVisible();
  expect(screen.queryByRole('button', { name: language === 'en' ? 'Roll back' : '回滚' })).not.toBeInTheDocument();
  expect(screen.queryByText(/TTL|Expires at|到期时间|必须经过 L2/)).not.toBeInTheDocument();
});
