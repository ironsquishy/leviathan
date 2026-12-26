import { useQuery } from '@apollo/client/react'
import { ServerChartQuery } from '../api/serverDetail'
import type { ChartRange } from '../api/gql/graphql'

/** Use over time for one server. Go saves a point a minute, so ask again each minute. */
export function useServerChart(id: string, range: ChartRange) {
  const { data, loading, error } = useQuery(ServerChartQuery, {
    variables: { id, range },
    pollInterval: 60_000,
  })
  return { points: data?.serverChart ?? [], loading, error }
}
