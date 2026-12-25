import { graphql } from './gql'

// About one measurement a second while the server runs. Ends when it stops.
const subscription = /* GraphQL */ `
  subscription ServerStats($id: ID!) {
    serverStats(id: $id) {
      at
      cpuCores
      memoryUsed
      memoryLimit
    }
  }
`

export const ServerStatsSubscription = graphql(subscription)
