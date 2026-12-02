import { it, expect } from 'vitest'
import { passwordSchema, selectorSchema, userSchema, tokenSchema } from './schemas'
it('rejects invalid user names and emails but accepts auto-generated passwords', () => {
  expect(
    userSchema.safeParse({
      username: 'bad name',
      displayName: '',
      email: 'invalid',
      password: '',
    }).success,
  ).toBe(false)
  expect(
    userSchema.safeParse({
      username: 'new.user',
      displayName: 'New',
      email: 'u@example.test',
      password: '',
    }).success,
  ).toBe(true)
})
it('requires matching changed passwords and enforces the server byte limit', () => {
  expect(
    passwordSchema.safeParse({
      currentPassword: 'fake-old',
      newPassword: 'fake-new',
      confirmPassword: 'different',
    }).success,
  ).toBe(false)
  expect(
    passwordSchema.safeParse({
      currentPassword: 'fake-old',
      newPassword: 'fake-old',
      confirmPassword: 'fake-old',
    }).success,
  ).toBe(false)
  expect(
    passwordSchema.safeParse({
      currentPassword: 'fake-old',
      newPassword: '中'.repeat(400),
      confirmPassword: '中'.repeat(400),
    }).success,
  ).toBe(false)
  expect(
    passwordSchema.safeParse({
      currentPassword: 'fake-old',
      newPassword: 'fake-new',
      confirmPassword: 'fake-new',
    }).success,
  ).toBe(true)
})
it('accepts only valid label selector objects with string array values', () => {
  for (const input of ['[]', '{"labels":{"zone":"boundary"}}', '{"other":{}}', '{'])
    expect(selectorSchema.safeParse(input).success).toBe(false)
  expect(selectorSchema.safeParse('{"labels":{"zone":["boundary"]}}').success).toBe(true)
  expect(selectorSchema.safeParse('').success).toBe(true)
})
it('rejects empty token names and past expiry without requiring expiration', () => {
  expect(
    tokenSchema.safeParse({ name: '', scopes: [], selector: '', expiresAt: '' }).success,
  ).toBe(false)
  expect(
    tokenSchema.safeParse({
      name: 'Automation',
      scopes: ['audit:read'],
      selector: '',
      expiresAt: '2000-01-01T00:00',
    }).success,
  ).toBe(false)
  expect(
    tokenSchema.safeParse({ name: 'Automation', scopes: [], selector: '', expiresAt: '' })
      .success,
  ).toBe(true)
})
it('requires labels after disabling all-device scope instead of silently granting all devices', () => {
  expect(selectorSchema.safeParse('{"labels":{}}').success).toBe(false)
  expect(selectorSchema.safeParse('{}').success).toBe(false)
})
