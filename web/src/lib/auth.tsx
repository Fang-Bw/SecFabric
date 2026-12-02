import { createContext, useContext } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { api } from './api'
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
