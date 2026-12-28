import { useSubscription } from '@apollo/client/react'
import { useState } from 'react'
import { ServerStatsSubscription } from '../api/serverStats'
import { EMPTY_TREND, nextTrend } from '../lib/bridge'

/**
 * How hard a pod's memory pulls its sonar blip toward the middle, from 0
 * to 1, updated with each live reading (about once a second). A stopped
 * pod has no readings, so its pull is 0 and it drifts home.
 */
export function useMemoryPull(id: string, running: boolean) {
  const [trend, setTrend] = useState(EMPTY_TREND)

  // onData runs once per reading, like an event handler, so it's the
  // place to add to state. The functional update always builds on the
  // newest trend.
  useSubscription(ServerStatsSubscription, {
    variables: { id },
    skip: !running,
    onData: ({ data }) => {
      const stats = data.data?.serverStats
      if (stats) setTrend((t) => nextTrend(t, stats.memoryUsed, stats.memoryLimit ?? null))
    },
  })

  return running ? trend.pull : 0
}
