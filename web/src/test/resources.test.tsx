import { useState } from 'react'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, it } from 'vitest'
import i18n from '../lib/i18n'
import { SchemaFields, validateSchema } from '../components/schema-form'
import { LabelSelector } from '../components/resource-widgets'
import { QueryResults } from '../components/query-results'
import type { JsonSchema, QueryResponse } from '../lib/resources'

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
const schema: JsonSchema = {
  type: 'object',
  required: ['url', 'password'],
  properties: {
    url: { type: 'string', format: 'uri', title: 'Device URL' },
    password: { type: 'string', 'x-sf-secret': true, title: 'Password' },
    count: { type: 'number', title: 'Count', minimum: 1 },
    enabled: { type: 'boolean', title: 'Enabled' },
    mode: { type: 'string', enum: ['one', 'two'], title: 'Mode' },
    targets: { type: 'array', items: { type: 'string' }, title: 'Targets' },
    nested: {
      type: 'object',
      title: 'Nested',
      properties: { name: { type: 'string', title: 'Name' } },
    },
  },
}
function Form() {
  const [value, setValue] = useState<Record<string, unknown>>({
    url: 'http://127.0.0.1',
    count: 2,
    enabled: true,
    mode: 'one',
    targets: ['a'],
    nested: { name: 'nested' },
  })
  return (
    <>
      <SchemaFields
        schema={schema}
        value={value}
        onChange={setValue}
        storedSecrets={{ password: 'set' }}
        errors={{ url: 'schema.invalid' }}
      />
      <output data-testid="value">{JSON.stringify(value)}</output>
    </>
  )
}
it('renders supported schema fields and retains, replaces or explicitly clears stored secrets', async () => {
  const user = userEvent.setup()
  render(<Form />)
  expect(screen.getByLabelText('Device URL')).toHaveValue('http://127.0.0.1')
  expect(screen.getByRole('alert')).toHaveTextContent('Invalid value')
  expect(screen.getByLabelText('Count')).toHaveValue(2)
  expect(screen.getByLabelText('Enabled')).toBeChecked()
  expect(screen.getByLabelText('Mode')).toHaveValue('one')
  expect(screen.getByLabelText('Targets')).toHaveValue('a')
  expect(screen.getByLabelText('Name')).toHaveValue('nested')
  expect(screen.queryByLabelText('Password')).not.toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: 'Reset Password' }))
  await user.type(screen.getByLabelText('Password'), 'fake-new-secret')
  expect(screen.getByTestId('value')).toHaveTextContent('fake-new-secret')
  await user.click(
    screen.getByRole('button', { name: 'Keep existing Password' }),
  )
  expect(screen.getByTestId('value')).not.toHaveTextContent('password')
  await user.click(screen.getByRole('button', { name: 'Clear Password' }))
  expect(screen.getByTestId('value')).toHaveTextContent('"password":null')
})
it('maps schema validation to fields including formats, arrays and nested objects', () => {
  const formats: JsonSchema = {
    type: 'object',
    required: ['url'],
    properties: {
      url: { type: 'string', format: 'uri' },
      v4: { type: 'string', format: 'ipv4' },
      v6: { type: 'string', format: 'ipv6' },
      duration: { type: 'string', format: 'duration' },
      number: { type: 'number', minimum: 1 },
      list: { type: 'array', items: { type: 'string' } },
      nested: {
        type: 'object',
        required: ['name'],
        properties: { name: { type: 'string', minLength: 2 } },
      },
    },
  }
  const errors = validateSchema(formats, {
    url: 'invalid',
    v4: 'bad',
    v6: 'bad',
    duration: 'later',
    number: 0,
    list: [1],
    nested: { name: 'x' },
  })
  expect(Object.keys(errors)).toEqual(
    expect.arrayContaining([
      'url',
      'v4',
      'v6',
      'duration',
      'number',
      'list.0',
      'nested.name',
    ]),
  )
  expect(
    validateSchema(formats, {
      url: 'https://example.test',
      v4: '192.0.2.1',
      v6: '2001:db8::1',
      duration: '1h30m',
      number: 2,
      list: ['a'],
      nested: { name: 'ok' },
    }),
  ).toEqual({})
})
it('adds and removes label chips and shows the current match count', async () => {
  function Selector() {
    const [labels, setLabels] = useState<Record<string, string>>({})
    return (
      <LabelSelector
        value={labels}
        onChange={setLabels}
        matched={labels.zone === 'boundary' ? 2 : 3}
      />
    )
  }
  const user = userEvent.setup()
  render(<Selector />)
  await user.type(screen.getByLabelText('Label key'), 'zone')
  await user.type(screen.getByLabelText('Label value'), 'boundary')
  await user.click(screen.getByRole('button', { name: 'Add label' }))
  expect(screen.getByText('2 matching devices')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: 'Remove zone=boundary' }))
  expect(screen.getByText('3 matching devices')).toBeInTheDocument()
})
it('renders partial failures, per-device results, redaction and insecure TLS warnings', async () => {
  const response: QueryResponse = {
    capability: 'blocklist.read',
    summary: { matched: 3, ok: 2, failed: 1, timeout: 0, unsupported: 0 },
    partial: true,
    truncated: false,
    latencyMs: 25,
    results: [
      {
        deviceId: 1,
        deviceName: 'fw-1',
        status: 'ok',
        latencyMs: 5,
        data: { items: [{ target: '192.0.2.1', kind: 'ip', raw: {} }] },
        redacted: true,
        insecureTLS: true,
        truncated: false,
      },
      {
        deviceId: 2,
        deviceName: 'fw-2',
        status: 'ok',
        latencyMs: 5,
        data: { items: [] },
        redacted: false,
        insecureTLS: false,
        truncated: false,
      },
      {
        deviceId: 3,
        deviceName: 'fw-3',
        status: 'error',
        latencyMs: 25,
        error: {
          code: 'SF_UPSTREAM_HTTP',
          message: 'device unavailable',
          details: {},
        },
        redacted: false,
        insecureTLS: false,
        truncated: false,
      },
    ],
  }
  const user = userEvent.setup()
  render(<QueryResults response={response} />)
  expect(screen.getByText('Partial results')).toBeInTheDocument()
  expect(screen.getByText('192.0.2.1')).toBeInTheDocument()
  expect(screen.getByRole('tab', { name: 'fw-3' })).toBeInTheDocument()
  expect(screen.getByText('device unavailable')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: 'fw-1' }))
  const panel = screen.getByRole('tabpanel')
  expect(
    within(panel).getByText('Some values were redacted'),
  ).toBeInTheDocument()
  expect(
    within(panel).getByText('TLS certificate was not verified'),
  ).toBeInTheDocument()
})

it('localizes schema labels and exposes original field names on hover', async () => {
  const definition = {
    type: 'object',
    properties: {
      target: { type: 'string', 'x-sf-title': { zh: '目标', en: 'Target' } },
    },
  }
  await i18n.changeLanguage('zh-CN')
  const view = render(
    <SchemaFields schema={definition} value={{}} onChange={() => {}} />,
  )
  expect(screen.getByLabelText('目标')).toBeInTheDocument()
  expect(screen.getByText('目标')).toHaveAttribute('title', 'target')
  await i18n.changeLanguage('en')
  view.rerender(
    <SchemaFields schema={definition} value={{}} onChange={() => {}} />,
  )
  expect(screen.getByLabelText('Target')).toBeInTheDocument()
})

it('orders localized result columns by the output schema and lets users reveal raw data', async () => {
  await i18n.changeLanguage('zh-CN')
  const response: QueryResponse = {
    capability: 'blocklist.read',
    partial: false,
    truncated: false,
    latencyMs: 2,
    summary: { matched: 1, ok: 1, failed: 0, timeout: 0, unsupported: 0 },
    results: [
      {
        deviceId: 1,
        deviceName: 'fw-1',
        status: 'ok',
        latencyMs: 2,
        redacted: false,
        insecureTLS: false,
        truncated: false,
        data: {
          items: [
            {
              expiresAt: null,
              kind: 'ip',
              raw: { vendor: 'fake-vendor' },
              target: '192.0.2.1',
            },
          ],
        },
      },
    ],
  }
  const outputSchema = {
    type: 'object',
    properties: {
      items: {
        type: 'array',
        items: {
          type: 'object',
          'x-sf-order': ['target', 'kind', 'expiresAt', 'raw'],
          properties: {
            expiresAt: { 'x-sf-title': { zh: '过期时间', en: 'Expires at' } },
            kind: { 'x-sf-title': { zh: '类型', en: 'Kind' } },
            raw: { 'x-sf-title': { zh: '原始数据', en: 'Raw data' } },
            target: { 'x-sf-title': { zh: '目标', en: 'Target' } },
          },
        },
      },
    },
  }
  const user = userEvent.setup()
  render(<QueryResults response={response} outputSchema={outputSchema} />)
  expect(screen.getAllByRole('columnheader').map((c) => c.textContent)).toEqual(
    ['设备', '目标', '类型', '过期时间'],
  )
  expect(screen.getByRole('columnheader', { name: '目标' })).toHaveAttribute(
    'title',
    'target',
  )
  expect(screen.queryByText(/fake-vendor/)).not.toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '显示列' }))
  await user.click(screen.getByRole('menuitemcheckbox', { name: '原始数据' }))
  await user.keyboard('{Escape}')
  expect(
    screen.getByRole('columnheader', { name: '原始数据' }),
  ).toBeInTheDocument()
  expect(screen.getByText(/fake-vendor/)).toBeInTheDocument()
})
