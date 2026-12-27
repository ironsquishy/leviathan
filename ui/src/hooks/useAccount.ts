import { useMutation, useQuery } from '@apollo/client/react'
import {
  BeginTwoFactorMutation,
  ChangePassphraseMutation,
  ConfirmTwoFactorMutation,
  DisableTwoFactorMutation,
  TwoFactorQuery,
} from '../api/account'
import { useAuth } from './useAuth'

/** Your two-factor status. */
export function useTwoFactor() {
  const { data, loading, error } = useQuery(TwoFactorQuery)
  return { status: data?.twoFactor ?? null, loading, error }
}

/**
 * Changes to your own account. Each one throws Go's message on failure,
 * so the form that called it can show the error.
 */
export function useAccountActions() {
  const { logout } = useAuth()
  // Turning 2FA on or off changes the status, so refetch it after.
  const refetch = { refetchQueries: [{ query: TwoFactorQuery }], awaitRefetchQueries: true }
  const [changeMutate] = useMutation(ChangePassphraseMutation)
  const [beginMutate] = useMutation(BeginTwoFactorMutation)
  const [confirmMutate] = useMutation(ConfirmTwoFactorMutation, refetch)
  const [disableMutate] = useMutation(DisableTwoFactorMutation, refetch)

  /** Go ends every session, so this logs out here too, back to the login screen. */
  async function changePassphrase(current: string, newPassphrase: string) {
    await changeMutate({ variables: { current, newPassphrase } })
    await logout()
  }

  async function beginTwoFactor(passphrase: string) {
    const { data } = await beginMutate({ variables: { passphrase } })
    if (!data) throw new Error('No answer from the server.')
    return data.beginTwoFactor
  }

  /** Returns the ten recovery codes. */
  async function confirmTwoFactor(code: string) {
    const { data } = await confirmMutate({ variables: { code } })
    if (!data) throw new Error('No answer from the server.')
    return data.confirmTwoFactor
  }

  async function disableTwoFactor(passphrase: string, code: string) {
    await disableMutate({ variables: { passphrase, code } })
  }

  return { changePassphrase, beginTwoFactor, confirmTwoFactor, disableTwoFactor }
}
