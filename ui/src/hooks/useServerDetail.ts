import { useQuery } from '@apollo/client/react'
import { ServerDetailQuery } from '../api/serverDetail'

/**
 * One server and its game template, refreshed every 5 seconds like the
 * grid. `server` is undefined while loading and when the id doesn't exist.
 */
export function useServerDetail(id: string) {
  const { data, loading, error } = useQuery(ServerDetailQuery, { pollInterval: 5000 })

  const server = data?.servers.find((s) => s.id === id)
  const game = data?.games.find((g) => g.key === server?.game)

  return { server, game, loading, error }
}
