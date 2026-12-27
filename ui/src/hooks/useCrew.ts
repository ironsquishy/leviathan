import { useMutation, useQuery } from '@apollo/client/react'
import {
  CreateUserMutation,
  DeleteUserMutation,
  ResetPassphraseMutation,
  RolesQuery,
  SetUserRoleMutation,
  UsersQuery,
} from '../api/crew'
import type { Role } from '../api/gql/graphql'

/** Every account, and every rank with what it allows. */
export function useCrew() {
  const users = useQuery(UsersQuery)
  const roles = useQuery(RolesQuery)
  return {
    users: users.data?.users ?? [],
    roles: roles.data?.roles ?? [],
    loading: users.loading || roles.loading,
    error: users.error ?? roles.error,
  }
}

/** A new account or reset: who it's for, and the passphrase to hand over. */
export type Handover = { username: string; passphrase: string }

/**
 * Everything a Captain or Admiral can do to accounts. Each action throws
 * Go's message on failure, so the screen can show it next to the right row.
 */
export function useCrewActions() {
  // Adding or removing changes the list, so those refetch it. A rank change
  // returns id and role, and Apollo's cache updates that row by itself.
  const refetch = { refetchQueries: [{ query: UsersQuery }], awaitRefetchQueries: true }
  const [setRoleMutate] = useMutation(SetUserRoleMutation)
  const [createMutate] = useMutation(CreateUserMutation, refetch)
  const [resetMutate] = useMutation(ResetPassphraseMutation)
  const [deleteMutate] = useMutation(DeleteUserMutation, refetch)

  async function setRole(id: string, role: Role) {
    await setRoleMutate({ variables: { id, role } })
  }

  async function create(username: string, role: Role): Promise<Handover> {
    const { data } = await createMutate({ variables: { username, role } })
    if (!data) throw new Error('No answer from the server.')
    return { username: data.createUser.user.username, passphrase: data.createUser.passphrase }
  }

  async function resetPassphrase(id: string): Promise<Handover> {
    const { data } = await resetMutate({ variables: { id } })
    if (!data) throw new Error('No answer from the server.')
    return {
      username: data.resetPassphrase.user.username,
      passphrase: data.resetPassphrase.passphrase,
    }
  }

  async function remove(id: string) {
    await deleteMutate({ variables: { id } })
  }

  return { setRole, create, resetPassphrase, remove }
}
