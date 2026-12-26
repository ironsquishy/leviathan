import { useMutation } from '@apollo/client/react'
import { SendCommandMutation } from '../api/console'

/**
 * Run a console command. Resolves to the command's output, or throws with
 * Go's message (no permission, pod stopped, game has no console...).
 */
export function useSendCommand(id: string) {
  const [mutate, { loading }] = useMutation(SendCommandMutation)

  async function send(command: string) {
    const { data } = await mutate({ variables: { id, command } })
    return data?.sendCommand ?? ''
  }

  return { send, sending: loading }
}
