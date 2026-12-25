import { useQuery } from '@apollo/client/react'
import { GamesQuery } from '../api/games'

/** Every game template, with its settings. They only change on upgrade. */
export function useGames() {
  const { data, loading, error } = useQuery(GamesQuery)
  return { games: data?.games ?? [], loading, error }
}
