import { useSubscription } from '@apollo/client/react'
import { ServerStatsSubscription } from '../api/serverStats'

/**
 * Live CPU and memory for one server while it runs. `skip` stops the
 * subscription for a stopped server; when it starts again, skip turns
 * false and Apollo subscribes afresh.
 */
export function useServerStats(id: string, running: boolean) {
  const { data } = useSubscription(ServerStatsSubscription, {
    variables: { id },
    skip: !running,
  })

  // Keep showing nothing once it stops, instead of the last old numbers.
  return running ? (data?.serverStats ?? null) : null
}
