import { useTranslation } from 'react-i18next'
import {
  localizedAPIError,
  type DisplayAPIError,
  type ErrorContext,
} from '../lib/api-error'
export function APIErrorMessage({
  error,
  context,
}: {
  error: DisplayAPIError
  context?: ErrorContext
}) {
  const { t } = useTranslation()
  const detail = error.details ?? {}
  return (
    <div className="query-error">
      <p>{localizedAPIError(error, t, context)}</p>
      <code>{error.code}</code>
      {error.code === 'SF_GUARD_PROTECTED' &&
        typeof detail.value === 'string' && (
          <p>
            {t('errors.protectedContext', {
              value: detail.value,
              reason:
                typeof detail.reason === 'string' && detail.reason
                  ? detail.reason
                  : t('common.none'),
            })}
          </p>
        )}
      {error.code === 'SF_GUARD_TARGET_BROAD' &&
        typeof detail.prefix === 'number' &&
        typeof detail.rejectPrefix === 'number' &&
        typeof detail.escalatePrefix === 'number' && (
          <>
            <p>
              {t('errors.prefixContext', {
                prefix: detail.prefix,
                rejectPrefix: detail.rejectPrefix,
                escalatePrefix: detail.escalatePrefix,
                family: detail.family === 'IPv6' ? 'IPv6' : 'IPv4',
              })}
            </p>
            <p>{t('errors.prefixHelp')}</p>
          </>
        )}
      {error.message && (
        <details>
          <summary>{t('common.details')}</summary>
          <p>{error.message}</p>
        </details>
      )}
    </div>
  )
}
