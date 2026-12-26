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

  /**
   * The session changed, so wipe everything the last user could see, then
   * ask again who is logged in. clearStore + refetching only `me` is used
   * instead of resetStore: resetStore refetches every query on screen, and
   * when the new screen starts its own queries mid-reset, Apollo aborts the
   * old ones and the promise rejects with an AbortError.
   */
  async function startFresh() {
    await client.clearStore()
    await client.refetchQueries({ include: [MeQuery] })
  }

  async function login(input: LoginInput) {
    const result = await loginRequest(input)
    if (result.kind === 'ok') await startFresh()
    return result
  }

  async function logout() {
    await logoutRequest()
    await startFresh()
  }

  return {
    user: data?.me ?? null,
    loading,
    error,
    login,
    logout,
  }
}
