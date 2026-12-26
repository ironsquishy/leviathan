import { useMutation, useQuery } from '@apollo/client/react'
import { DeleteModMutation, ModsQuery } from '../api/mods'

/** The files in a pod's mods folder. Only ask for games with hasMods. */
export function useMods(serverId: string) {
  const { data, loading, error } = useQuery(ModsQuery, { variables: { serverId } })
  return { mods: data?.mods ?? [], loading, error }
}

/** Delete one mod file, then refetch the list. Returns true when it worked. */
export function useDeleteMod(serverId: string) {
  const [mutate, { loading, error }] = useMutation(DeleteModMutation, {
    refetchQueries: [{ query: ModsQuery, variables: { serverId } }],
    awaitRefetchQueries: true,
  })

  async function remove(name: string) {
    try {
      await mutate({ variables: { serverId, name } })
      return true
    } catch {
      return false
    }
  }

  return { remove, deleting: loading, error }
}
