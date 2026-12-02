import type { TFunction } from 'i18next'
export type DisplayAPIError = {
  code: string
  message?: string
  details?: Record<string, unknown>
}
export type ErrorContext = 'login' | 'query'
export function localizedAPIError(
  error: DisplayAPIError,
  t: TFunction,
  context?: ErrorContext,
): string {
  if (context === 'login' && error.code === 'SF_UNAUTHENTICATED')
    return t('auth.invalidCredentials')
  if (
    error.code === 'SF_INVALID_ARGUMENT' &&
    error.message === 'Invalid IP address'
  )
    return t('errors.SF_INVALID_IP')
  if (
    error.code === 'SF_INVALID_ARGUMENT' &&
    error.message === 'Invalid IP prefix'
  )
    return t('errors.SF_INVALID_PREFIX')
  const keys =
    context === 'query'
      ? ['queryErrors.' + error.code, 'errors.' + error.code]
      : ['errors.' + error.code, 'queryErrors.' + error.code]
  return t([...keys, 'common.error'])
}
