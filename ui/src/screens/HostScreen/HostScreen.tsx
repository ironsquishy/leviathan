import { Panel } from '../../components/Panel/Panel'
import { useHostStats } from '../../hooks/useHostStats'
import { HostFacts } from './HostFacts'
import { HostGauges } from './HostGauges'
import { HostHistory } from './HostHistory'
import styles from './HostScreen.module.css'

/** How busy the machine is: now, and over the last hour. Operator and up. */
export function HostScreen() {
  const { latest, history, loading, error } = useHostStats()

  return (
    <section className={styles.screen}>
      <h1 className={styles.title}>Host</h1>

      {error ? (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      ) : !latest ? (
        <p className={styles.muted}>{loading ? 'Reading the machine...' : 'No readings yet.'}</p>
      ) : (
        <>
          <Panel label="Now" accent>
            <HostGauges stats={latest} />
          </Panel>
          <Panel label="Machine">
            <HostFacts stats={latest} />
          </Panel>
          <Panel label="Last hour">
            <HostHistory history={history} />
          </Panel>
        </>
      )}
    </section>
  )
}
