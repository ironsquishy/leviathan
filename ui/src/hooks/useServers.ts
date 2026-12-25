import { useQuery } from '@apollo/client/react'
import { ServersQuery } from '../api/servers'

/**
 * useServers lists every pod. There's no live status feed from the server
 * yet, so it asks again every 5 seconds to catch crashes and changes made
 * by other people.
 */
export function useServers() {
  const { data, loading, error } = useQuery(ServersQuery, { pollInterval: 5000 })

  // key → display name, e.g. minecraft → "Minecraft (Java)".
  const gameNames = new Map(data?.games.map((g) => [g.key, g.name]))

  return { servers: data?.servers ?? [], gameNames, loading, error }
}
