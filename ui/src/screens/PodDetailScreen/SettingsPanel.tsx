import { useState, type FormEvent } from 'react'
import type { ServerDetailQuery } from '../../api/gql/graphql'
import { Button } from '../../components/Button/Button'
import { SettingField } from '../../components/Field/SettingField'
import { Panel } from '../../components/Panel/Panel'
import { useServerConfig } from '../../hooks/useServerConfig'
import { editedSettings, savedValues, validateSettings, type Game } from '../../lib/serverForm'
import styles from './PodDetailScreen.module.css'

type Server = ServerDetailQuery['servers'][number]

/**
 * Edit the game settings. The same SettingField as the new pod form, but
 * starting from the saved values, and sending only what you changed.
 * PodDetailScreen keys this on the saved settings, so after a save (or a
 * change from someone else) it starts again from the new values.
 */
export function SettingsPanel({ server, game }: { server: Server; game: Game }) {
  const { updateSettings, savingSettings, settingsError } = useServerConfig(server.id)

  const saved = savedValues(game, server.settings)
  const [values, setValues] = useState(saved)
  const [problem, setProblem] = useState<string | null>(null)

  const edits = editedSettings(values, saved)
  const running = server.status === 'RUNNING'

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const found = validateSettings(game, values, true)
    setProblem(found)
    if (found) return
    await updateSettings(edits)
  }

  const message = problem ?? settingsError?.message

  return (
    <Panel label="Settings">
      <form className={styles.form} onSubmit={handleSubmit} noValidate>
        <div className={styles.grid}>
          {game.settings.map((setting) => (
            <SettingField
              key={setting.key}
              setting={setting}
              value={values[setting.key]}
              onChange={(value) => setValues((prev) => ({ ...prev, [setting.key]: value }))}
            />
          ))}
        </div>

        <p className={styles.muted}>
          Passwords aren’t shown. Leave one empty to keep it.
          {running && ' Saving restarts the pod, so players will be disconnected.'}
        </p>

        {message && (
          <p className={styles.error} role="alert">
            {message}
          </p>
        )}

        <div className={styles.actions}>
          <Button type="submit" disabled={savingSettings || edits.length === 0}>
            {savingSettings ? 'Saving...' : 'Save settings'}
          </Button>
          <Button variant="ghost" disabled={edits.length === 0} onClick={() => setValues(saved)}>
            Undo changes
          </Button>
        </div>
      </form>
    </Panel>
  )
}
