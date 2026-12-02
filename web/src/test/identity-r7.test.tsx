import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import i18n from '../lib/i18n'
import { ScopeEditor } from '../components/scope-editor'
import { passwordRules } from '../components/password-rules'
import { roleText } from '../lib/identity-i18n'

it('validates password rules before submitting, including username and common passwords', () => {
  const policy = {
    minLength: 12,
    maxLength: 1024,
    commonPasswords: ['password123456'],
  }
  expect(passwordRules('alice', 'x', policy)).toContain('min_length')
  expect(passwordRules('alice', 'fake-ALICE-secret', policy)).toContain('username')
  expect(passwordRules('alice', 'password123456', policy)).toContain('common_password')
  expect(passwordRules('alice', 'fake-correct-secret', policy)).toEqual([])
})
it('edits multi-value label scopes and retains advanced JSON', async () => {
  await i18n.changeLanguage('en')
  let value = ''
  const { rerender } = render(
    <ScopeEditor
      value={value}
      onChange={(next) => {
        value = next
      }}
    />,
  )
  await userEvent.click(screen.getByRole('checkbox', { name: 'All devices' }))
  rerender(
    <ScopeEditor
      value={value}
      onChange={(next) => {
        value = next
      }}
    />,
  )
  await userEvent.type(screen.getByLabelText('Label key'), 'zone')
  await userEvent.type(screen.getByLabelText('Values (comma separated)'), 'east, west')
  await userEvent.click(screen.getByRole('button', { name: 'Add label' }))
  expect(JSON.parse(value)).toEqual({ labels: { zone: ['east', 'west'] } })
  rerender(
    <ScopeEditor
      value={value}
      onChange={(next) => {
        value = next
      }}
    />,
  )
  await userEvent.click(screen.getByText('Advanced JSON'))
  expect(screen.getByLabelText('Scope JSON')).toHaveValue(value)
})
it('localizes built-in role display names and descriptions without altering custom roles', async () => {
  await i18n.changeLanguage('zh-CN')
  expect(
    roleText(
      {
        name: 'admin',
        displayName: 'Admin',
        description: 'All',
        builtin: true,
      },
      i18n.t,
    ),
  ).toEqual({ name: '管理员', description: '管理平台全部功能与权限。' })
  expect(
    roleText(
      {
        name: 'custom',
        displayName: 'My team',
        description: 'Custom',
        builtin: false,
      },
      i18n.t,
    ).name,
  ).toBe('My team')
})
it('keeps invalid advanced selector JSON editable without crashing', () => {
  expect(() =>
    render(<ScopeEditor value={'{"labels":{"zone":"bad"}}'} onChange={() => {}} />),
  ).not.toThrow()
})
it('accepts advanced null consistently with the all-device switch',async()=>{
 const {selectorSchema,parseSelector}=await import('../lib/schemas')
 await i18n.changeLanguage('en')
 render(<ScopeEditor value="null" onChange={()=>{}} />)
 expect(screen.getByRole('checkbox',{name:'All devices'})).toBeChecked()
 expect(selectorSchema.safeParse('null').success).toBe(true)
 expect(parseSelector('null')).toBeNull()
})
