import { useState } from 'react'
import { useSubscription } from '@apollo/client/react'
import { ServerLogsSubscription } from '../api/console'

/** How many lines to keep. Older ones are dropped so a chatty pod can't fill memory. */
const MAX_LINES = 1000

/**
 * The console of one pod: past lines first, then new ones as they arrive.
 * `useSubscription` only keeps the latest message in `data`, so `onData`
 * adds each one to a list in state instead. `append` adds lines of our
 * own, like a command and its reply.
 *
 * The stream ends when the pod stops. The detail screen remounts the
 * console when the pod starts again, which starts a fresh stream.
 */
export function useConsole(id: string) {
  const [lines, setLines] = useState<string[]>([])

  function append(...more: string[]) {
    setLines((prev) => [...prev, ...more].slice(-MAX_LINES))
  }

  const { error } = useSubscription(ServerLogsSubscription, {
    variables: { id, tail: 200 },
    // Log lines aren't objects with ids, so there's nothing for the cache
    // to keep: skip it.
    fetchPolicy: 'no-cache',
    onData: ({ data }) => {
      const line = data.data?.serverLogs
      if (line != null) append(line)
    },
  })

  return { lines, append, error }
}
