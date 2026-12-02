import { render, screen } from '@testing-library/react';
import { it, expect } from 'vitest';
import i18n from '../lib/i18n';
import { DeviceSupport } from '../components/device-support';

it.each(['en', 'zh-CN'])('explains irreversible and submission-only support in %s', async (language) => {
  await i18n.changeLanguage(language);
  render(<DeviceSupport support={{ verification: 'octobus-impl', verificationNote: { en: 'Request facts only', zh: '仅请求事实' }, deviceStatus: false, unboundOperations: [], datasets: [{id:'asset-host',kind:'asset'}], capabilities: [{ id: 'endpoint.scan', title: { en: 'Scan endpoint', zh: '终端扫描' }, kind: 'mutation', risk: 'L2', reversible: false, verified: false, irreversible: { en: 'No cancel method', zh: '无取消方法' } }] }} />);
  expect(screen.getByText(language === 'en' ? 'Irreversible' : '不可回滚')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'Submission only' : '仅确认提交')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'Request facts only' : '仅请求事实')).toBeVisible();
  expect(screen.getByText('asset-host')).toBeVisible();
  expect(screen.getByText('L2')).toBeVisible();
});

it.each(['en', 'zh-CN'])('shows laboratory write evidence and irreversible limits in %s', async language => {
  await i18n.changeLanguage(language);
  render(<DeviceSupport support={{ verification: 'device', deviceStatus: false, unboundOperations: [], datasets: [], capabilities: [{ id: 'ticket.comment', title: { en: 'Comment', zh: '评论' }, kind: 'mutation', risk: 'L2', reversible: false, verified: true, irreversible: { en: 'Comment cannot be removed', zh: '评论无法撤销' }, verification: 'device', deviceVersions: ['11.0.11'] }] }} />);
  expect(screen.getByText(language === 'en' ? 'Laboratory write verified: 11.0.11' : '实验室写能力已验证：11.0.11')).toBeVisible();
  expect(screen.getByText(language === 'en' ? 'Irreversible' : '不可回滚')).toBeVisible();
});
