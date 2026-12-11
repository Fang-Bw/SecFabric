import { createContext, useContext } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { api, ApiError } from './api'
import type { Me } from './types'
import { ErrorNotice, Loading } from '../components/shared'
const AuthContext = createContext<Me | null>(null)
export function RequireAuth() {
  const location = useLocation()
  const query = useQuery({
    queryKey: ['me'],
    queryFn: () => api<Me>('/auth/me'),
    retry: false,
    staleTime: 0,
  })
  if (query.isPending) return <Loading />
  // 未登录直接访问受保护深链（如 /packages?tab=catalog）时，通过前端路由同步跳回登录页，避免停留在 401 错误提示条。
  if (
    query.error instanceof ApiError &&
    (query.error.status === 401 || query.error.code === 'SF_UNAUTHENTICATED')
  ) {
    const target = location.pathname + location.search
    const loginPath =
      target &&
      target !== '/' &&
      target.startsWith('/') &&
      !target.startsWith('//') &&
      !target.startsWith('/login') &&
      !target.startsWith('/change-password')
        ? '/login?redirect=' + encodeURIComponent(target)
        : '/login'
    return <Navigate to={loginPath} replace />
  }
  if (query.error) return <ErrorNotice error={query.error} onRetry={() => void query.refetch()} />
  if (query.data.user.mustChangePassword && location.pathname !== '/change-password')
    return <Navigate to="/change-password" replace />
  return (
    <AuthContext.Provider value={query.data}>
      <Outlet />
    </AuthContext.Provider>
  )
}
export function useMe() {
  const me = useContext(AuthContext)
  if (!me) throw new Error('Authentication context is missing')
  return me
}
