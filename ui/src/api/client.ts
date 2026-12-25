import { ApolloClient, ApolloLink, HttpLink, InMemoryCache } from '@apollo/client'
import { GraphQLWsLink } from '@apollo/client/link/subscriptions'
import { getMainDefinition } from '@apollo/client/utilities'
import { createClient } from 'graphql-ws'

type ClientOptions = {
  /** Where queries and mutations go, e.g. "/graphql". */
  httpUrl: string
  /** Where subscriptions go, e.g. "ws://localhost:5173/graphql". */
  wsUrl: string
}

/**
 * createApolloClient builds the one Apollo client the app uses.
 *
 * The URLs are passed in rather than read from window.location, so this
 * file has no browser APIs and a React Native app can reuse it.
 */
export function createApolloClient({ httpUrl, wsUrl }: ClientOptions) {
  // Queries and mutations: normal POST requests. The browser sends the
  // session cookie on its own because the UI and API share an origin.
  const httpLink = new HttpLink({ uri: httpUrl, credentials: 'same-origin' })

  // Subscriptions (live console, status): one WebSocket, opened lazily
  // the first time something subscribes.
  const wsLink = new GraphQLWsLink(createClient({ url: wsUrl }))

  // Send each operation down the right pipe.
  const link = ApolloLink.split(
    ({ query }) => {
      const def = getMainDefinition(query)
      return def.kind === 'OperationDefinition' && def.operation === 'subscription'
    },
    wsLink,
    httpLink,
  )

  return new ApolloClient({ link, cache: new InMemoryCache() })
}
