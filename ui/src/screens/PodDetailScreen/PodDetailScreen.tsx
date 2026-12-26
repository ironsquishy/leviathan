import { Link, useParams } from 'react-router'
import { LinkButton } from '../../components/Button/LinkButton'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { useServerDetail } from '../../hooks/useServerDetail'
import { ConsolePanel } from './ConsolePanel'
import { DeletePanel } from './DeletePanel'
import { HistoryPanel } from './HistoryPanel'
import { LimitsPanel } from './LimitsPanel'
import { ModsPanel } from './ModsPanel'
import { OverviewPanel } from './OverviewPanel'
import { SettingsPanel } from './SettingsPanel'
import styles from './PodDetailScreen.module.css'

/** One pod: overview, console, history, mods, then settings, limits and delete by permission. */
export function PodDetailScreen() {
  // The :id part of the address, e.g. "3" for /pods/3.
  const { id = '' } = useParams()
  const { server, game, loading, error } = useServerDetail(id)

  if (!server || !game) {
    return (
      <section className={styles.screen}>
        <Link to="/pods" className={styles.back}>
          ← Pods
        </Link>
        {loading ? (
          <p className={styles.muted}>Loading pod...</p>
        ) : (
          <Panel label={error ? 'Signal lost' : 'Not found'}>
            <p className={styles.muted} role="alert">
              {error ? error.message : 'There’s no pod at this address. It may have been deleted.'}
            </p>
            <LinkButton to="/pods" variant="ghost">
              Back to Pods
            </LinkButton>
          </Panel>
        )}
      </section>
    )
  }

  // When the saved values change (your save, or someone else's), the key
  // changes, and React starts that form fresh from the new values.
  const settingsKey = server.settings.map((s) => `${s.key}=${s.value}`).join('&')
  const limitsKey = `${server.limits.memoryMB}/${server.limits.cpuCores}`
  const running = server.status === 'RUNNING'

  return (
    <section className={styles.screen}>
      <Link to="/pods" className={styles.back}>
        ← Pods
      </Link>
      <h1 className={styles.title}>{server.name}</h1>

      <OverviewPanel server={server} gameName={game.name} />
      {/* A stopped pod's log stream ends; the key remounts the console when
          it starts again, so a fresh stream begins. */}
      <ConsolePanel
        key={running ? 'live' : 'stopped'}
        id={server.id}
        running={running}
        hasConsole={game.hasConsole}
      />
      <HistoryPanel id={server.id} memoryLimitMB={server.limits.memoryMB ?? null} />
      {/* Only games with a mods folder get the panel. */}
      {game.hasMods && <ModsPanel id={server.id} running={running} help={game.modsHelp} />}

      <Can permission="server.config">
        <SettingsPanel key={settingsKey} server={server} game={game} />
        <LimitsPanel key={limitsKey} server={server} game={game} />
      </Can>

      <Can permission="server.delete">
        <DeletePanel id={server.id} name={server.name} />
      </Can>
    </section>
  )
}
