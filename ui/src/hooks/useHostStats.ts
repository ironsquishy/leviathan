import { useQuery, useSubscription } from '@apollo/client/react'
import { HOST_HISTORY_LENGTH, HostHistoryQuery, HostStatsSubscription } from '../api/host'

/**
 * The machine's last hour, kept live. The query loads the history once;
 * each sample from the subscription is then added to the end of that same
 * cached list, so the charts grow without asking Go for the hour again.
 */
export function useHostStats() {
  const { data, loading, error } = useQuery(HostHistoryQuery)

  useSubscription(HostStatsSubscription, {
    onData: ({ client, data: next }) => {
      const sample = next.data?.hostStats
      if (!sample) return
      client.cache.updateQuery({ query: HostHistoryQuery }, (cached) => {
        if (!cached) return cached
        const history = cached.hostHistory
        // The first sample is often the one the history already ends with.
        if (history.at(-1)?.at === sample.at) return cached
        // Keep one hour: drop the oldest once the list is full.
        return { hostHistory: [...history, sample].slice(-HOST_HISTORY_LENGTH) }
      })
    },
  })

  const history = data?.hostHistory ?? []
  return { latest: history.at(-1) ?? null, history, loading, error }
}
