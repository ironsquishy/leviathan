import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { Button } from '../../components/Button/Button'
import { LinkButton } from '../../components/Button/LinkButton'
import { Field } from '../../components/Field/Field'
import { SettingField } from '../../components/Field/SettingField'
import { Panel } from '../../components/Panel/Panel'
import { useCreateServer } from '../../hooks/useCreateServer'
import {
  changedSettings,
  defaultValues,
  minMemoryLimitMB,
  toLimits,
  validate,
  type Game,
} from '../../lib/serverForm'
import styles from './NewPodScreen.module.css'

/**
 * The form for one game. NewPodScreen gives it `key={game.key}`, so picking
 * another game throws this away and starts a fresh one with that game's
 * defaults, instead of carrying old values over.
 */
export function PodForm({ game }: { game: Game }) {
  const navigate = useNavigate()
  const { create, creating, error } = useCreateServer()

  const [name, setName] = useState('')
  // One state object for every setting, keyed by setting key.
  const [values, setValues] = useState(() => defaultValues(game))
  const [memoryMB, setMemoryMB] = useState('')
  const [cpuCores, setCpuCores] = useState('')
  const [problem, setProblem] = useState<string | null>(null)

  function setValue(key: string, value: string) {
    // Copy the object with one key changed. React only re-renders when
    // state is a new object, so never edit the old one in place.
    setValues((prev) => ({ ...prev, [key]: value }))
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const limits = toLimits(memoryMB, cpuCores)
    const found = validate(game, name, values, limits)
    setProblem(found)
    if (found) return

    const server = await create({
      name,
      game: game.key,
      settings: changedSettings(game, values),
      limits,
    })
    if (server) navigate('/pods')
  }

  const message = problem ?? error?.message

  return (
    <form className={styles.form} onSubmit={handleSubmit} noValidate>
      <Panel label="Identity">
        <Field
          label="Pod name *"
          hint="Lowercase letters, digits and dashes. It can't be changed later."
          autoCapitalize="none"
          spellCheck={false}
          autoFocus
          value={name}
          onChange={(e) => setName(e.target.value.toLowerCase())}
        />
        <p className={styles.muted}>
          The pod gets its own port: {game.name}’s usual one if it’s free, otherwise the next free
          one. You’ll see the address to share once it’s created.
        </p>
      </Panel>

      <Panel label={`${game.name} settings`}>
        <div className={styles.grid}>
          {game.settings.map((setting) => (
            <SettingField
              key={setting.key}
              setting={setting}
              value={values[setting.key]}
              onChange={(value) => setValue(setting.key, value)}
            />
          ))}
        </div>
      </Panel>

      <Panel label="Limits">
        <div className={styles.grid}>
          <Field
            label="Memory (MB)"
            hint={`Empty for no limit. At least ${minMemoryLimitMB(values)} MB.`}
            type="number"
            inputMode="numeric"
            min={minMemoryLimitMB(values)}
            step={256}
            value={memoryMB}
            onChange={(e) => setMemoryMB(e.target.value)}
          />
          <Field
            label="CPU (cores)"
            hint="Empty for no limit. 0.5 is half a core."
            type="number"
            inputMode="decimal"
            min={0.1}
            step={0.1}
            value={cpuCores}
            onChange={(e) => setCpuCores(e.target.value)}
          />
        </div>
      </Panel>

      {message && (
        <p className={styles.error} role="alert">
          {message}
        </p>
      )}

      <div className={styles.actions}>
        <Button type="submit" disabled={creating}>
          {creating ? 'Creating...' : 'Create pod'}
        </Button>
        <LinkButton to="/pods" variant="ghost">
          Cancel
        </LinkButton>
        {creating && (
          <p className={styles.muted} role="status">
            Downloading the game image can take a few minutes the first time.
          </p>
        )}
      </div>
    </form>
  )
}
