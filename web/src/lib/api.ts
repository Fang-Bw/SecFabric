import { clearSearchSessions } from './data-search-sessions'
export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public requestId: string,
    public details: Record<string, unknown> = {},
    public status = 0,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}
type Options = {
  fetch: typeof fetch
  redirect: (path: string) => void
  pathname: () => string
  location?: () => string
}
function errorFields(value: unknown): {
  code?: string
  message?: string
  requestId?: string
  details?: Record<string, unknown>
} {
  if (!value || typeof value !== 'object') return {}
  const fields = value as Record<string, unknown>
  return {
    code: typeof fields.code === 'string' ? fields.code : undefined,
    message: typeof fields.message === 'string' ? fields.message : undefined,
    requestId:
      typeof fields.requestId === 'string' ? fields.requestId : undefined,
    details:
      fields.details && typeof fields.details === 'object'
        ? (fields.details as Record<string, unknown>)
        : {},
  }
}
export function createClient(options: Options) {
  return async function request<T>(
    path: string,
    method = 'GET',
    body?: unknown,
  ): Promise<T> {
    const writing = !['GET', 'HEAD'].includes(method)
    const multipart = body instanceof FormData
    const response = await options.fetch('/api/v1' + path, {
      method,
      credentials: 'include',
      headers: multipart
        ? { 'X-SF-CSRF': '1' }
        : writing
          ? { 'Content-Type': 'application/json' }
          : {},
      body: multipart ? body : writing ? JSON.stringify(body ?? {}) : undefined,
    })
    const current = options.pathname()
    if (response.status === 401 || (response.ok && ['/auth/logout', '/auth/login'].includes(path)))
      clearSearchSessions()
    if (response.status === 401 && current !== '/login') {
      const target = options.location?.()
      const redirect =
        target &&
        target !== '/' &&
        target.startsWith('/') &&
        !target.startsWith('//') &&
        !target.startsWith('/login') &&
        !target.startsWith('/change-password')
          ? '/login?redirect=' + encodeURIComponent(target)
          : '/login'
      options.redirect(redirect)
    }
    let data: unknown
    try {
      data = await response.json()
    } catch {
      throw new ApiError(
        'SF_UNAVAILABLE',
        '',
        response.headers.get('X-Request-ID') ?? '',
        {},
        response.status,
      )
    }
    if (response.ok) return data as T
    const error = errorFields(data)
    if (
      error.code === 'SF_PASSWORD_CHANGE_REQUIRED' &&
      current !== '/change-password'
    )
      options.redirect('/change-password')
    throw new ApiError(
      error.code ?? 'SF_UNAVAILABLE',
      error.message ?? '',
      error.requestId ?? response.headers.get('X-Request-ID') ?? '',
      error.details,
      response.status,
    )
  }
}
export const api = createClient({
  fetch: (...args) => fetch(...args),
  redirect: (path) => window.location.assign(path),
  pathname: () => window.location.pathname,
  location: () => window.location.pathname + window.location.search,
})
export function queryString(
  values: Record<string, string | number | undefined>,
) {
  const query = new URLSearchParams()
  Object.entries(values).forEach(([key, value]) => {
    if (value !== undefined && value !== '') query.set(key, String(value))
  })
  return query.toString() ? '?' + query.toString() : ''
}
