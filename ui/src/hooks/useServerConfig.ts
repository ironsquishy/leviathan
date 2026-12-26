import { useMutation } from '@apollo/client/react'
import { UpdateServerLimitsMutation, UpdateServerSettingsMutation } from '../api/serverDetail'
import type { LimitsInput, SettingInput } from '../api/gql/graphql'

/**
 * Change a server's settings or limits. Both recreate the container, so a
 * running server restarts. Each function returns true when it worked; the
 * error to show is in settingsError / limitsError.
 */
export function useServerConfig(id: string) {
  const [settingsMutation, settings] = useMutation(UpdateServerSettingsMutation)
  const [limitsMutation, limits] = useMutation(UpdateServerLimitsMutation)

  async function updateSettings(changed: SettingInput[]) {
    try {
      await settingsMutation({ variables: { id, settings: changed } })
      return true
    } catch {
      return false
    }
  }

  async function updateLimits(next: LimitsInput) {
    try {
      await limitsMutation({ variables: { id, limits: next } })
      return true
    } catch {
      return false
    }
  }

  return {
    updateSettings,
    savingSettings: settings.loading,
    settingsError: settings.error,
    updateLimits,
    savingLimits: limits.loading,
    limitsError: limits.error,
  }
}
