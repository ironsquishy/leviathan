import { useMutation } from '@apollo/client/react'
import { CreateServerMutation } from '../api/games'
import type { CreateServerInput } from '../api/gql/graphql'
import { ServersQuery } from '../api/servers'

/**
 * useCreateServer creates a server, then refetches the pod list so the new
 * card is there when you get back to Pods. Returns the new server, or null
 * if it failed (the error is in `error`).
 */
export function useCreateServer() {
  const [mutate, { loading, error }] = useMutation(CreateServerMutation, {
    refetchQueries: [{ query: ServersQuery }],
    awaitRefetchQueries: true,
  })

  async function create(input: CreateServerInput) {
    try {
      const { data } = await mutate({ variables: { input } })
      return data?.createServer ?? null
    } catch {
      return null
    }
  }

  return { create, creating: loading, error }
}
