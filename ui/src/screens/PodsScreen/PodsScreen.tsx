import { LinkButton } from '../../components/Button/LinkButton'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { PodCard } from '../../components/PodCard/PodCard'
import { useServers } from '../../hooks/useServers'
import styles from './PodsScreen.module.css'

export function PodsScreen() {
  const { servers, gameNames, loading, error } = useServers()

  return (
    <section className={styles.screen}>
      <header className={styles.header}>
        <h1 style={{ fontSize: 36 }}>Pods</h1>
        <Can permission="server.create">
          <LinkButton to="/pods/new">New pod</LinkButton>
        </Can>
      </header>

      {/* Only the first load shows this; polling refreshes quietly. */}
      {loading && servers.length === 0 && <p className={styles.muted}>Scanning for pods...</p>}

      {error && (
        <Panel label="Signal lost">
          <p className={styles.muted} role="alert">
            Couldn’t load the pods: {error.message}
          </p>
        </Panel>
      )}

      {!loading && !error && servers.length === 0 && (
        <Panel label="No pods yet">
          <p className={styles.muted}>No game servers yet.</p>
        </Panel>
      )}

      <div className={styles.grid}>
        {servers.map((server) => (
          <PodCard
            key={server.id}
            server={server}
            gameName={gameNames.get(server.game) ?? server.game}
          />
        ))}
      </div>
    </section>
  )
}
