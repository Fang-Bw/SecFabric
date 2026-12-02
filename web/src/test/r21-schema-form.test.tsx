import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import i18n from '../lib/i18n'
import { SchemaFields, validateSchema } from '../components/schema-form'
import type { JsonSchema } from '../lib/resources'

beforeEach(async () => {
  await i18n.changeLanguage('en')
})

const lookup: JsonSchema = {
  type: 'object',
  description: 'Provide at least one of IP address, hostname or CI ID.',
  'x-sf-description': {
    en: 'Provide at least one of IP address, hostname or CI ID.',
    zh: '请至少填写 IP 地址、主机名或 CI ID 中的一项。',
  },
  properties: {
    ip: {
      type: 'string', minLength: 1,
      anyOf: [{ format: 'ipv4' }, { format: 'ipv6' }],
    },
    hostname: { type: 'string', minLength: 1 },
    ci_id: { type: 'string', minLength: 1 },
  },
  anyOf: [{ required: ['ip'] }, { required: ['hostname'] }, { required: ['ci_id'] }],
}

describe('R21 schema anyOf constraints', () => {
  it('rejects an empty selector object and accepts any supplied selector', () => {
    expect(validateSchema(lookup, {})).not.toEqual({})
    for (const value of [
      { ip: '192.0.2.10' }, { ip: '2001:db8::10' },
      { hostname: 'example' }, { ci_id: 'ci-101' },
      { ip: '192.0.2.10', hostname: 'example' },
    ]) {
      expect(validateSchema(lookup, value)).toEqual({})
    }
  })

  it('applies field anyOf without weakening the surrounding constraints', () => {
    expect(validateSchema(lookup, { ip: 'not-an-ip' })).toHaveProperty('ip')
    expect(validateSchema(lookup, { ip: '', hostname: 'example' })).toHaveProperty('ip')
    const bounded: JsonSchema = {
      type: 'object',
      properties: {
        value: {
          type: 'string', minLength: 4,
          anyOf: [{ pattern: '^a' }, { pattern: '^b' }],
        },
      },
    }
    expect(validateSchema(bounded, { value: 'abc' })).toHaveProperty('value')
    expect(validateSchema(bounded, { value: 'cccc' })).toHaveProperty('value')
    expect(validateSchema(bounded, { value: 'abcd' })).toEqual({})
  })

  it('enforces required-only alternatives inside nested objects', () => {
    const nested: JsonSchema = {
      type: 'object', required: ['target'], properties: { target: lookup },
    }
    expect(validateSchema(nested, { target: {} })).toHaveProperty('target')
    expect(validateSchema(nested, { target: { ci_id: 'ci-101' } })).toEqual({})
  })

  it('renders root guidance and an anyOf validation error', () => {
    render(
      <SchemaFields schema={lookup} value={{}} onChange={() => {}}
        errors={validateSchema(lookup, {})} />,
    )
    expect(screen.getByText('Provide at least one of IP address, hostname or CI ID.')).toBeVisible()
    expect(screen.getByRole('alert')).toBeVisible()
  })

  it('renders the localized root guidance', async () => {
    await i18n.changeLanguage('zh')
    render(<SchemaFields schema={lookup} value={{}} onChange={() => {}} />)
    expect(screen.getByText('请至少填写 IP 地址、主机名或 CI ID 中的一项。')).toBeVisible()
  })

  it('uses a plain description when localized guidance is absent', () => {
    render(
      <SchemaFields schema={{ type: 'object', description: 'Choose a target.' }}
        value={{}} onChange={() => {}} />,
    )
    expect(screen.getByText('Choose a target.')).toBeVisible()
  })
})
