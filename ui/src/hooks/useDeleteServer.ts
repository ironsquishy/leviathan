import { useMutation } from '@apollo/client/react'
import { DeleteServerMutation } from '../api/serverDetail'
import { ServersQuery } from '../api/servers'

/**
 * Delete a server, then refetch the grid so its card is gone when you land
 * back on Pods. Returns true when it worked.
 */
export function useDeleteServer(id: string) {
  const [mutate, { loading, error }] = useMutation(DeleteServerMutation, {
    refetchQueries: [{ query: ServersQuery }],
    awaitRefetchQueries: true,
  })

  async function remove(deleteData: boolean) {
    try {
      await mutate({ variables: { id, deleteData } })
      return true
    } catch {
      return false
    }
  }

  return { remove, deleting: loading, error }
}
