import { useApolloClient, useQuery } from '@apollo/client/react'
import { login as loginRequest, logout as logoutRequest, type LoginInput } from '../api/auth'
import { MeQuery } from '../api/me'

/**
 * useAuth tells you who is logged in and gives you login and logout.
 *
 * Every component that calls it shares the same `me` result through
 * Apollo's cache, so there's no extra React context to set up.
 */
export function useAuth() {
  const client = useApolloClient()
  const { data, loading, error } = useQuery(MeQuery)

  async function login(input: LoginInput) {
    const result = await loginRequest(input)
    if (result.kind === 'ok') {
      // New session cookie: throw away cached data and refetch `me`.
      await client.resetStore()
    }
    return result
  }

  async function logout() {
    await logoutRequest()
    // Wipe everything the last user could see, then refetch `me` (null).
    await client.resetStore()
  }

  return {
    user: data?.me ?? null,
    loading,
    error,
    login,
    logout,
  }
}
