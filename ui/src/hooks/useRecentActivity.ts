import { useQuery } from '@apollo/client/react'
import { AuditLogQuery } from '../api/audit'

/**
 * The newest few audit events, for the Bridge. Reuses the audit log query
 * from F14 with a small limit, and asks again every 30 seconds.
 */
export function useRecentActivity(count = 5) {
  const { data, loading, error } = useQuery(AuditLogQuery, {
    variables: { limit: count },
    pollInterval: 30_000,
  })
  return { events: data?.auditLog ?? [], loading, error }
}
