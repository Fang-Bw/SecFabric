import type { ReactNode } from 'react'
export function Permission({
  permissions,
  required,
  children,
}: {
  permissions: readonly string[]
  required?: string
  children: ReactNode
}) {
  return !required || permissions.includes(required) ? <>{children}</> : null
}
