import { graphql } from './gql'

// The fields every host sample has. A fragment is a named list of fields
// that queries can share with ...HostStatsFields, so they can't drift apart.
const hostStatsFields = /* GraphQL */ `
  fragment HostStatsFields on HostStats {
    at
    cpuPercent
    cpuCount
    load1
    load5
    load15
    memoryTotal
    memoryUsed
    swapTotal
    swapUsed
    diskTotal
    diskUsed
    diskFree
    networkReceived
    networkSent
    uptimeSeconds
  }
`

// The last hour, one sample every 5 seconds, oldest first. Needs host.view.
const hostHistoryQuery = /* GraphQL */ `
  query HostHistory {
    hostHistory {
      ...HostStatsFields
    }
  }
`

// The newest sample straight away, then a new one about every 5 seconds.
const hostStatsSubscription = /* GraphQL */ `
  subscription HostStats {
    hostStats {
      ...HostStatsFields
    }
  }
`

export const HostStatsFields = graphql(hostStatsFields)
export const HostHistoryQuery = graphql(hostHistoryQuery)
export const HostStatsSubscription = graphql(hostStatsSubscription)

/** Go keeps an hour of samples at one per 5 seconds. */
export const HOST_HISTORY_LENGTH = 720
