import { graphql } from './gql'

// Every pod for the grid, plus the game list so cards can say
// "Minecraft (Java)" instead of the key "minecraft".
const serversQuery = /* GraphQL */ `
  query Servers {
    servers {
      id
      name
      game
      status
      ports {
        hostPort
        protocol
      }
    }
    games {
      key
      name
    }
  }
`

// Both mutations return the server's id and new status. Apollo's cache
// matches __typename + id ("GameServer:3") and updates that card on its
// own. __typename is asked for by name so the optimistic response in
// useServerControl can include it.
const startMutation = /* GraphQL */ `
  mutation StartServer($id: ID!) {
    startServer(id: $id) {
      __typename
      id
      status
    }
  }
`

const stopMutation = /* GraphQL */ `
  mutation StopServer($id: ID!) {
    stopServer(id: $id) {
      __typename
      id
      status
    }
  }
`

export const ServersQuery = graphql(serversQuery)
export const StartServerMutation = graphql(startMutation)
export const StopServerMutation = graphql(stopMutation)
