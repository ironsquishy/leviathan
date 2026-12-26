import { graphql } from './gql'

// The last `tail` lines of the pod's console, then each new line as it's
// printed, one line per message. Ends when the pod stops.
const logsSubscription = /* GraphQL */ `
  subscription ServerLogs($id: ID!, $tail: Int!) {
    serverLogs(id: $id, tail: $tail)
  }
`

// Runs one command on a running pod (only games with hasConsole) and
// returns what it printed.
const commandMutation = /* GraphQL */ `
  mutation SendCommand($id: ID!, $command: String!) {
    sendCommand(id: $id, command: $command)
  }
`

export const ServerLogsSubscription = graphql(logsSubscription)
export const SendCommandMutation = graphql(commandMutation)
