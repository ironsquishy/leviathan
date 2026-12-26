import { graphql } from './gql'

// There's no single-server query, so the detail page asks for the full
// list with everything it shows, and picks its server out by id. Each
// server is stored once in Apollo's cache, so the grid and this page
// always agree.
const detailQuery = /* GraphQL */ `
  query ServerDetail {
    servers {
      id
      name
      game
      status
      createdAt
      ports {
        hostPort
        containerPort
        protocol
      }
      settings {
        key
        value
      }
      limits {
        memoryMB
        cpuCores
      }
    }
    games {
      key
      name
      hasConsole
      hasMods
      modsHelp
      settings {
        key
        label
        help
        type
        default
        required
        secret
        accept
        options
        min
        max
      }
    }
  }
`

// Use over time: one point per 5 minutes (DAY) or 30 minutes (WEEK).
const chartQuery = /* GraphQL */ `
  query ServerChart($id: ID!, $range: ChartRange!) {
    serverChart(id: $id, range: $range) {
      at
      cpuCores
      cpuPeak
      memoryUsed
    }
  }
`

// Both updates recreate the container and return the server, so the cache
// picks up the new settings, limits and status by itself.
const settingsMutation = /* GraphQL */ `
  mutation UpdateServerSettings($id: ID!, $settings: [SettingInput!]!) {
    updateServerSettings(id: $id, settings: $settings) {
      id
      status
      settings {
        key
        value
      }
    }
  }
`

const limitsMutation = /* GraphQL */ `
  mutation UpdateServerLimits($id: ID!, $limits: LimitsInput!) {
    updateServerLimits(id: $id, limits: $limits) {
      id
      status
      limits {
        memoryMB
        cpuCores
      }
    }
  }
`

const deleteMutation = /* GraphQL */ `
  mutation DeleteServer($id: ID!, $deleteData: Boolean!) {
    deleteServer(id: $id, deleteData: $deleteData)
  }
`

export const ServerDetailQuery = graphql(detailQuery)
export const ServerChartQuery = graphql(chartQuery)
export const UpdateServerSettingsMutation = graphql(settingsMutation)
export const UpdateServerLimitsMutation = graphql(limitsMutation)
export const DeleteServerMutation = graphql(deleteMutation)
