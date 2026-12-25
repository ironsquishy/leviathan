import { useMutation } from '@apollo/client/react'
import { StartServerMutation, StopServerMutation } from '../api/servers'

/**
 * Start and stop for one server. While a request is in flight the card
 * shows "Working" straight away (an optimistic response); when Go answers,
 * the real status replaces it. If the request fails, Apollo puts the old
 * status back by itself.
 */
export function useServerControl(id: string) {
  const [startMutation, start] = useMutation(StartServerMutation, {
    optimisticResponse: { startServer: { __typename: 'GameServer', id, status: 'RESTARTING' } },
  })
  const [stopMutation, stop] = useMutation(StopServerMutation, {
    optimisticResponse: { stopServer: { __typename: 'GameServer', id, status: 'RESTARTING' } },
  })

  return {
    // The error is shown on the card, so don't let it become an
    // unhandled promise rejection here.
    start: () => startMutation({ variables: { id } }).catch(() => {}),
    stop: () => stopMutation({ variables: { id } }).catch(() => {}),
    pending: start.loading || stop.loading,
    error: start.error ?? stop.error,
  }
}
