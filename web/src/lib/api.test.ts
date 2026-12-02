import { describe, it, expect, vi } from 'vitest'
import { createClient, ApiError } from './api'
function client(response: Response, pathname = '/users') {
  const fetcher = vi.fn<typeof fetch>().mockResolvedValue(response)
  const redirect = vi.fn()
  return {
    request: createClient({
      fetch: fetcher,
      redirect,
      pathname: () => pathname,
    }),
    fetcher,
    redirect,
  }
}
describe('browser API boundary', () => {
  it('sends cookie credentials and JSON on an empty DELETE', async () => {
    const c = client(Response.json({ ok: true }))
    await c.request('/auth/tokens/4', 'DELETE')
    expect(c.fetcher).toHaveBeenCalledWith(
      '/api/v1/auth/tokens/4',
      expect.objectContaining({
        method: 'DELETE',
        credentials: 'include',
        headers: expect.objectContaining({
          'Content-Type': 'application/json',
        }),
        body: '{}',
      }),
    )
  })
  it('preserves business errors and request IDs', async () => {
    const c = client(
      Response.json(
        {
          code: 'SF_CONFLICT',
          message: 'Cannot delete last admin',
          requestId: 'trace-123',
        },
        { status: 409 },
      ),
    )
    await expect(c.request('/users/1', 'DELETE')).rejects.toMatchObject({
      code: 'SF_CONFLICT',
      message: 'Cannot delete last admin',
      requestId: 'trace-123',
    })
    expect(c.redirect).not.toHaveBeenCalled()
  })
  it('redirects expired sessions to login', async () => {
    const c = client(
      Response.json(
        { code: 'SF_UNAUTHENTICATED', message: 'Sign in', requestId: 'r1' },
        { status: 401 },
      ),
    )
    await expect(c.request('/auth/me')).rejects.toBeInstanceOf(ApiError)
    expect(c.redirect).toHaveBeenCalledWith('/login')
  })
  it('keeps failed login on its form without a redirect loop', async () => {
    const c = client(
      Response.json(
        { code: 'SF_UNAUTHENTICATED', message: 'Bad credentials' },
        { status: 401 },
      ),
      '/login',
    )
    await expect(c.request('/auth/login', 'POST', {})).rejects.toBeInstanceOf(
      ApiError,
    )
    expect(c.redirect).not.toHaveBeenCalled()
  })
  it('routes a forced password change once', async () => {
    const response = () =>
      Response.json(
        { code: 'SF_PASSWORD_CHANGE_REQUIRED', message: 'Change password' },
        { status: 403 },
      )
    const c = client(response())
    await expect(c.request('/users')).rejects.toBeInstanceOf(ApiError)
    expect(c.redirect).toHaveBeenCalledWith('/change-password')
    const changed = client(response(), '/change-password')
    await expect(
      changed.request('/auth/change-password', 'POST', {}),
    ).rejects.toBeInstanceOf(ApiError)
    expect(changed.redirect).not.toHaveBeenCalled()
  })
  it('returns a safe error for non-JSON proxy errors', async () => {
    const c = client(
      new Response('<html>private gateway content</html>', {
        status: 502,
        headers: { 'X-Request-ID': 'proxy-id' },
      }),
    )
    await expect(c.request('/auth/me')).rejects.toMatchObject({
      code: 'SF_UNAVAILABLE',
      requestId: 'proxy-id',
    })
  })
})
it('redirects a non-JSON expired-session response without displaying gateway content', async () => {
  const c = client(new Response('<html>gateway detail</html>', { status: 401 }))
  await expect(c.request('/auth/me')).rejects.toBeInstanceOf(ApiError)
  expect(c.redirect).toHaveBeenCalledWith('/login')
})

it('uploads multipart with CSRF and preserves structured import diagnostics', async () => {
  const form = new FormData()
  form.append('file', new Blob(['fake archive']), 'demo.sfpkg')
  const fetcher = vi.fn().mockResolvedValue(
    Response.json(
      {
        code: 'SF_PACKAGE_INVALID',
        message: 'invalid',
        requestId: 'r3',
        details: {
          validation: { errors: [{ path: 'connector', message: 'invalid' }] },
        },
      },
      { status: 400 },
    ),
  )
  const client = createClient({
    fetch: fetcher,
    redirect: vi.fn(),
    pathname: () => '/packages',
  })
  await expect(client('/packages/import', 'POST', form)).rejects.toMatchObject({
    details: {
      validation: { errors: [{ path: 'connector', message: 'invalid' }] },
    },
  })
  expect(fetcher).toHaveBeenCalledWith(
    '/api/v1/packages/import',
    expect.objectContaining({ headers: { 'X-SF-CSRF': '1' }, body: form }),
  )
})
