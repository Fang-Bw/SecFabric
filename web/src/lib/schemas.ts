import { z } from 'zod'
import type { Selector } from './types'
const bytes = (value: string) => new TextEncoder().encode(value).length
const limited = (max: number) =>
  z.string().refine((value) => bytes(value) <= max, 'validation.tooLong')
const name = z.string().regex(/^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$/, 'validation.name')
const password = limited(1024).min(1, 'validation.required')
const email = limited(254).refine(
  (value) => value === '' || z.email().safeParse(value).success,
  'validation.email',
)
export const loginSchema = z.object({
  username: z.string().min(1, 'validation.required'),
  password,
})
export const userSchema = z.object({
  username: name,
  displayName: limited(128),
  email,
  password: limited(1024),
})
export const profileSchema = z.object({
  displayName: limited(128),
  email,
  status: z.enum(['active', 'disabled']),
})
export const passwordSchema = z
  .object({ currentPassword: password, newPassword: password, confirmPassword: password })
  .refine((value) => value.newPassword === value.confirmPassword, {
    message: 'validation.match',
    path: ['confirmPassword'],
  })
  .refine((value) => value.newPassword !== value.currentPassword, {
    message: 'validation.different',
    path: ['newPassword'],
  })
const selectorObject = z
  .object({
    labels: z
      .record(z.string().trim().min(1), z.array(z.string().trim().min(1)).min(1))
      .refine((labels) => Object.keys(labels).length > 0),
  })
  .strict()
export const selectorSchema = z.string().refine((value) => {
  if (!value.trim() || value.trim() === 'null') return true
  try {
    return selectorObject.safeParse(JSON.parse(value)).success
  } catch {
    return false
  }
}, 'validation.selector')
export function parseSelector(value: string): Selector | null {
  return value.trim() ? (JSON.parse(value) as Selector) : null
}
export const roleSchema = z.object({
  name,
  displayName: limited(128),
  description: limited(2048),
  permissions: z.array(z.string()),
})
export const tokenSchema = z.object({
  name: limited(128).refine((value) => value.trim().length > 0, 'validation.required'),
  scopes: z.array(z.string()),
  selector: selectorSchema,
  expiresAt: z
    .string()
    .refine((value) => !value || Date.parse(value) > Date.now(), 'validation.future'),
})
export const bindingSchema = z.object({
  roleId: z.string().regex(/^[1-9]\d*$/, 'validation.required'),
  scope: selectorSchema,
})
