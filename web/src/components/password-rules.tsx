import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api } from '../lib/api'
import { ErrorNotice } from './shared'
export type PasswordPolicy = {
  minLength: number
  maxLength: number
  commonPasswords: string[]
}
export function passwordRules(username: string, password: string, policy: PasswordPolicy) {
  const rules: string[] = []
  if ([...password].length < policy.minLength) rules.push('min_length')
  if (new TextEncoder().encode(password).length > policy.maxLength) rules.push('max_bytes')
  if (username && password.toLowerCase().includes(username.toLowerCase()))
    rules.push('username')
  if (policy.commonPasswords.some((weak) => weak.toLowerCase() === password.toLowerCase()))
    rules.push('common_password')
  return rules
}
export function usePasswordPolicy() {
  return useQuery({
    queryKey: ['password-policy'],
    queryFn: () => api<PasswordPolicy>('/auth/password-policy'),
    staleTime: 60000,
  })
}
export function PasswordRules({
  username,
  password,
  policy,
  optional = false,
}: {
  username: string
  password: string
  policy: ReturnType<typeof usePasswordPolicy>
  optional?: boolean
}) {
  const { t } = useTranslation(),
    data = policy.data
  const rules = data ? passwordRules(username, password, data) : []
  return (
    <section aria-label={t('identity.rules')} aria-live="polite">
      <strong>{t('identity.rules')}</strong>
      <ErrorNotice error={policy.error} onRetry={() => void policy.refetch()} />
      <ul>
        {['min_length', 'max_bytes', 'username', 'common_password'].map((rule) => (
          <li
            key={rule}
            data-valid={data ? (!password && optional) || !rules.includes(rule) : false}
          >
            {password && data ? (rules.includes(rule) ? '○ ' : '✓ ') : ''}
            {t(`identity.${rule}`, {
              min: data?.minLength ?? 12,
              max: data?.maxLength ?? 1024,
            })}
          </li>
        ))}
      </ul>
    </section>
  )
}
