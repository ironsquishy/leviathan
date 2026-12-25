import { graphql } from './gql'

// Every game Leviathan can host, with the settings its form is built from.
const gamesQuery = /* GraphQL */ `
  query Games {
    games {
      key
      name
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

// Creating pulls the game's image first, so this can take minutes the
// first time. The new server comes back stopped.
const createMutation = /* GraphQL */ `
  mutation CreateServer($input: CreateServerInput!) {
    createServer(input: $input) {
      id
      name
    }
  }
`

export const GamesQuery = graphql(gamesQuery)
export const CreateServerMutation = graphql(createMutation)
