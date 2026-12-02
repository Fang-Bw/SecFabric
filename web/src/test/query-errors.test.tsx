import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, it } from 'vitest'
import i18n from '../lib/i18n'
import { QueryResults } from '../components/query-results'
import type { QueryResponse } from '../lib/resources'

beforeEach(async () => {
  await i18n.changeLanguage('zh-CN')
})
function failure(code: string): QueryResponse {
  return {
    capability: 'blocklist.read',
    partial: true,
    truncated: false,
    latencyMs: 10,
    summary: { matched: 1, ok: 0, failed: 1, timeout: 0, unsupported: 0 },
    results: [
      {
        deviceId: 1,
        deviceName: 'fw-1',
        status: 'error',
        latencyMs: 10,
        error: { code, message: 'original device diagnostic', details: {} },
        redacted: false,
        insecureTLS: false,
        truncated: false,
      },
    ],
  }
}
it('localizes failures and expands the original diagnostic in details and device tabs', async () => {
  const user = userEvent.setup()
  render(<QueryResults response={failure('SF_UPSTREAM_AUTH')} />)
  expect(screen.getByText('设备认证失败，请检查设备凭证。')).toBeVisible()
  expect(screen.getByText('original device diagnostic')).not.toBeVisible()
  await user.click(screen.getByText('详情'))
  expect(screen.getByText('original device diagnostic')).toBeVisible()
  await user.click(screen.getByRole('tab', { name: 'fw-1' }))
  expect(
    within(screen.getByRole('tabpanel')).getByText(
      '设备认证失败，请检查设备凭证。',
    ),
  ).toBeVisible()
})
it.each([
  [
    'SF_UPSTREAM_AUTH',
    '设备认证失败，请检查设备凭证。',
    'Device authentication failed. Check the device credentials.',
  ],
  [
    'SF_UPSTREAM_HTTP',
    '无法连接设备或设备返回 HTTP 错误。',
    'The device could not be reached or returned an HTTP error.',
  ],
  [
    'SF_UPSTREAM_TIMEOUT',
    '设备请求超时，请稍后重试。',
    'The device request timed out. Try again later.',
  ],
  [
    'SF_UPSTREAM_PROTOCOL',
    '设备响应不符合预期协议。',
    'The device response does not match the expected protocol.',
  ],
  ['SF_UPSTREAM_ERROR', '设备拒绝了请求。', 'The device rejected the request.'],
  [
    'SF_EGRESS_DENIED',
    '设备请求被出站访问策略拒绝。',
    'The device request was blocked by the egress policy.',
  ],
  [
    'SF_RATE_LIMITED',
    '设备请求达到速率或并发上限，请稍后重试。',
    'The device rate or concurrency limit was reached. Try again later.',
  ],
  [
    'SF_OUTPUT_SCHEMA',
    '设备结果不符合能力输出格式。',
    'The device result does not match the capability output schema.',
  ],
  [
    'SF_SECRET_UNRESOLVED',
    '设备凭证环境变量未设置或为空，请联系管理员。',
    'The device credential environment variable is unset or empty. Contact an administrator.',
  ],
  [
    'SF_SECRET_REF_DENIED',
    '设备凭证引用不在允许的环境变量范围内。',
    'The device credential reference is outside the allowed environment namespace.',
  ],
  [
    'SF_SECRET_INVALID',
    '设备凭证无法解密，请联系管理员。',
    'The device credentials could not be decrypted. Contact an administrator.',
  ],
  [
    'SF_PACKAGE_DISABLED',
    '设备使用的包已禁用。',
    'The device package is disabled.',
  ],
  [
    'SF_PACKAGE_CORRUPT',
    '设备包内容校验失败，请联系管理员。',
    'The device package failed integrity validation. Contact an administrator.',
  ],
  ['SF_DEVICE_DISABLED', '设备已禁用。', 'The device is disabled.'],
  [
    'SF_CAPABILITY_UNSUPPORTED',
    '设备不支持此能力。',
    'The device does not support this capability.',
  ],
  [
    'SF_CAPABILITY_NOT_FOUND',
    '能力定义不可用。',
    'The capability definition is unavailable.',
  ],
  [
    'SF_OPERATION_NOT_FOUND',
    '设备操作不可用。',
    'The device operation is unavailable.',
  ],
  [
    'SF_INPUT_INVALID',
    '请求参数不符合输入格式。',
    'The request parameters do not match the input schema.',
  ],
  [
    'SF_EXPR_EVAL',
    '包表达式求值失败。',
    'A package expression could not be evaluated.',
  ],
  [
    'SF_EXPR_LIMIT',
    '包表达式超出执行限制。',
    'A package expression exceeded its execution limit.',
  ],
  [
    'SF_MUTATION_REQUIRES_CHANGE',
    '写操作需要通过受治理的变更流程执行。',
    'Write operations require the governed change workflow.',
  ],
  [
    'SF_SCOPE_DENIED',
    '请求的设备超出当前授权范围。',
    'The requested devices are outside your authorized scope.',
  ],
  [
    'SF_NOT_FOUND',
    '请求的资源不可用。',
    'The requested resource is unavailable.',
  ],
  [
    'SF_INTERNAL',
    '服务未能完成此请求。',
    'The service could not complete this request.',
  ],
  [
    'SF_PROBE_ASSERT',
    '设备连接测试未通过结果校验。',
    'The device connection test failed its result assertion.',
  ],
  [
    'SF_PROBE_VERSION',
    '无法获取设备版本。',
    'The device version could not be determined.',
  ],
])('explains %s in both languages', async (code, zh, en) => {
  const view = render(<QueryResults response={failure(code)} />)
  expect(screen.getByText(zh)).toBeVisible()
  await i18n.changeLanguage('en')
  view.rerender(<QueryResults response={failure(code)} />)
  expect(screen.getByText(en)).toBeVisible()
  expect(screen.getByText('original device diagnostic')).not.toBeVisible()
})
it('shows a localized fallback and preserves unknown diagnostics in details', () => {
  render(<QueryResults response={failure('SF_FUTURE_UNKNOWN')} />)
  expect(screen.getByText('original device diagnostic')).not.toBeVisible()
  expect(screen.getByText('详情')).toBeVisible()
})
