import { render, screen } from '@testing-library/react';
import { it, expect } from 'vitest';
import i18n from '../lib/i18n';
import { ResponseIntent } from '../components/response-intent';
import type { Change } from '../lib/governance';

it.each(['en', 'zh-CN'])('does not promise manual recovery for irreversible plans in %s', async language => {
  await i18n.changeLanguage(language);
  const plan = {
    capability: 'identity.session.kickout', risk: 'L2', approvalsRequired: 1,
    reason: 'Disconnect compromised session', plan: [{ deviceId: 1, deviceName: 'aTrust demo',
      irreversible: { en: 'Terminated sessions cannot be restored', zh: '已终止的会话无法恢复' },
      rollbackSteps: [], riskReasons: ['irreversible'] }],
  } as unknown as Change;
  render(<ResponseIntent plan={plan} />);
  expect(screen.getByText(language === 'en' ? 'No TTL: this response includes irreversible actions.' : '无 TTL：此响应包含不可回滚操作。')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'Terminated sessions cannot be restored' : '已终止的会话无法恢复')).toBeVisible();
  expect(screen.queryByText(language === 'en' ? 'No TTL; recovery is manual.' : '未设置有效期，需手动回滚。')).not.toBeInTheDocument();
  expect(screen.queryByText(/On TTL expiry or manual rollback|TTL 到期或手动回滚时/)).not.toBeInTheDocument();
});
