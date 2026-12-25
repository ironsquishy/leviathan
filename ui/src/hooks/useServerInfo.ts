import { useQuery } from '@apollo/client/react'
import { ServerInfoQuery } from '../api/serverInfo'

/**
 * useServerInfo returns the running server's version.
 * Screens call hooks like this one, never Apollo directly, so the data
 * layer can change without touching any screen.
 */
export function useServerInfo() {
  const { data, loading, error } = useQuery(ServerInfoQuery)

  return {
    info: data?.serverInfo,
    loading,
    error,
  }
}
