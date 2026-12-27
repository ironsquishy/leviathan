import { useState } from 'react'
import { useQuery } from '@apollo/client/react'
import { AUDIT_PAGE_SIZE, AuditActionsQuery, AuditLogQuery } from '../api/audit'
import { UsersQuery } from '../api/crew'

export type AuditFilter = { action: string; actor: string }

/**
 * The audit log, one page at a time. `loadMore` asks for the page after
 * the last event shown and adds it to the end of the list. Changing the
 * filter changes the variables, so Apollo starts again from page one.
 */
export function useAuditLog(filter: AuditFilter) {
  const [loadingMore, setLoadingMore] = useState(false)
  // Set when a "load more" comes back short: there's nothing older left.
  const [reachedEnd, setReachedEnd] = useState(false)

  const { data, loading, error, fetchMore } = useQuery(AuditLogQuery, {
    variables: {
      limit: AUDIT_PAGE_SIZE,
      // An empty filter means "all", which Go wants as null.
      action: filter.action || null,
      actor: filter.actor || null,
    },
    // Show what's cached at once, but always ask Go too, so it's current.
    fetchPolicy: 'cache-and-network',
  })
  const events = data?.auditLog ?? []
  // A list that isn't a whole number of pages has hit the end.
  const hasMore = !reachedEnd && events.length > 0 && events.length % AUDIT_PAGE_SIZE === 0

  async function loadMore() {
    const last = events.at(-1)
    if (!last) return
    setLoadingMore(true)
    try {
      const { data: page } = await fetchMore({
        variables: { before: last.id },
        // Glue the new page onto the end of what's already in the cache.
        updateQuery: (previous, { fetchMoreResult }) => ({
          auditLog: [...previous.auditLog, ...fetchMoreResult.auditLog],
        }),
      })
      if ((page?.auditLog.length ?? 0) < AUDIT_PAGE_SIZE) setReachedEnd(true)
    } finally {
      setLoadingMore(false)
    }
  }

  return { events, loading, error, hasMore, loadMore, loadingMore }
}

/**
 * Choices for the filters: every action name, and every username plus
 * "cli" (commands run on the machine itself). Both come from Go.
 */
export function useAuditFilterOptions() {
  const actions = useQuery(AuditActionsQuery)
  const users = useQuery(UsersQuery)
  return {
    actions: actions.data?.auditActions ?? [],
    actors: [...(users.data?.users ?? []).map((u) => u.username), 'cli'],
  }
}
