import type { ResourceError } from '../lib/resources'
import { APIErrorMessage } from './api-error'
export function QueryError({ error }: { error: ResourceError }) {
  return <APIErrorMessage error={error} context="query" />
}
