import { useState, type FormEvent } from 'react'
import type { ServerDetailQuery } from '../../api/gql/graphql'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { Panel } from '../../components/Panel/Panel'
import { useServerConfig } from '../../hooks/useServerConfig'
import {
  minMemoryLimitMB,
  savedValues,
  toLimits,
  validateLimits,
  type Game,
} from '../../lib/serverForm'
import styles from './PodDetailScreen.module.css'

type Server = ServerDetailQuery['servers'][number]

/** '' for no limit, otherwise the number as text, for an input's value. */
const asText = (n: number | null) => (n == null ? '' : String(n))

/**
 * Edit the memory and CPU limits. Go replaces both at once, so both are
 * always sent. Keyed on the saved limits by PodDetailScreen, like settings.
 */
export function LimitsPanel({ server, game }: { server: Server; game: Game }) {
  const { updateLimits, savingLimits, limitsError } = useServerConfig(server.id)

  const [memoryMB, setMemoryMB] = useState(asText(server.limits.memoryMB))
  const [cpuCores, setCpuCores] = useState(asText(server.limits.cpuCores))
  const [problem, setProblem] = useState<string | null>(null)

  // The memory floor depends on the game's memory setting, so use the saved settings.
  const values = savedValues(game, server.settings)
  const changed =
    memoryMB !== asText(server.limits.memoryMB) || cpuCores !== asText(server.limits.cpuCores)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const limits = toLimits(memoryMB, cpuCores)
    const found = validateLimits(values, limits)
    setProblem(found)
    if (found) return
    await updateLimits(limits)
  }

  const message = problem ?? limitsError?.message

  return (
    <Panel label="Limits">
      <form className={styles.form} onSubmit={handleSubmit} noValidate>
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

        {server.status === 'RUNNING' && (
          <p className={styles.muted}>Saving restarts the pod, so players will be disconnected.</p>
        )}

        {message && (
          <p className={styles.error} role="alert">
            {message}
          </p>
        )}

        <div className={styles.actions}>
          <Button type="submit" disabled={savingLimits || !changed}>
            {savingLimits ? 'Saving...' : 'Save limits'}
          </Button>
        </div>
      </form>
    </Panel>
  )
}
