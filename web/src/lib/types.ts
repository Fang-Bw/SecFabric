// Browser DTOs follow internal/app/restful/api/secfabric.api.
export interface User {
  id: number
  username: string
  displayName: string
  email: string
  status: 'active' | 'disabled'
  mustChangePassword: boolean
  createdAt: string
  updatedAt: string
  lastLoginAt: string | null
}
export interface Selector {
  labels?: Record<string, string[]>
}
export interface Me {
  user: User
  permissions: string[]
  scope: { all: boolean; selectors: Selector[] }
}
export interface Role {
  id: number
  name: string
  displayName: string
  description: string
  builtin: boolean
  permissions: string[]
  createdAt: string
  updatedAt: string
}
export interface Binding {
  id: number
  userId: number
  roleId: number
  scope: Selector | null
  createdAt: string
}
export interface Token {
  id: number
  userId: number
  name: string
  prefix: string
  scopes: string[]
  selector: Selector | null
  expiresAt: string | null
  lastUsedAt: string | null
  revokedAt: string | null
  createdAt: string
}
export interface Session {
  id: number
  ip: string
  userAgent: string
  createdAt: string
  lastSeenAt: string
  expiresAt: string
  revokedAt: string | null
  current: boolean
}
export interface AuditEvent {
  id: number
  ts: string
  actorKind: string
  actorId: number
  actorName: string
  action: string
  resourceKind: string
  resourceId: string
  result: string
  detail: Record<string, unknown>
  ip: string
  requestId: string
  prevHash: string
  hash: string
}
export interface Items<T> {
  items: T[]
}
export interface Page<T> extends Items<T> {
  total: number
  page: number
  pageSize: number
}
export interface UserCredential {
  user: User
  temporaryPassword?: string
}
export interface CreatedToken {
  token: Token
  secret: string
}
export interface Verify {
  ok: boolean
  checked: number
  brokenAt: number
}
