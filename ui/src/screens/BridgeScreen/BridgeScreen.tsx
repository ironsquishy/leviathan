import { LinkButton } from '../../components/Button/LinkButton'
import { Can } from '../../components/Can/Can'
import { useAuth } from '../../hooks/useAuth'
import { useServers } from '../../hooks/useServers'
import { ActivityPanel } from './ActivityPanel'
import { MachinePanel } from './MachinePanel'
import { PodsPanel } from './PodsPanel'
import { SonarPanel } from './SonarPanel'
import styles from './BridgeScreen.module.css'

/**
 * The home page: pods and the machine at a glance. Each panel checks its
 * own permission, so every rank sees only what it's allowed to.
 */
export function BridgeScreen() {
  const { user } = useAuth()
  const { servers, gameNames, loading, error } = useServers()

  return (
    <section className={styles.screen}>
      <header className={styles.header}>
        <div>
          <h1 className={styles.title}>Bridge</h1>
          {user && <p className={styles.welcome}>Welcome aboard, {user.username}.</p>}
        </div>
        <Can permission="server.create">
          <LinkButton to="/pods/new">New pod</LinkButton>
        </Can>
      </header>

      <div className={styles.top}>
        <SonarPanel pods={servers} />
        <Can permission="host.view">
          <MachinePanel />
        </Can>
      </div>

      <PodsPanel servers={servers} gameNames={gameNames} loading={loading} error={error} />

      <Can permission="audit.view">
        <ActivityPanel />
      </Can>
    </section>
  )
}
