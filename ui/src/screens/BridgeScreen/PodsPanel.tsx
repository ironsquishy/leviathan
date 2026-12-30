import { Link } from 'react-router'
import type { ServersQuery } from '../../api/gql/graphql'
import { Button } from '../../components/Button/Button'
import { Can } from '../../components/Can/Can'
import { ConnectAddress } from '../../components/ConnectAddress/ConnectAddress'
import { Panel } from '../../components/Panel/Panel'
import { StatusLight } from '../../components/StatusLight/StatusLight'
import { useServerControl } from '../../hooks/useServerControl'
import { canStart, canStop } from '../../lib/serverStatus'
import styles from './BridgeScreen.module.css'

type Server = ServersQuery['servers'][number]

type PodsPanelProps = {
  servers: Server[]
  gameNames: Map<string, string>
  loading: boolean
  error?: { message: string }
}

/** Every pod on one line each, with Start or Stop. */
export function PodsPanel({ servers, gameNames, loading, error }: PodsPanelProps) {
  return (
    <Panel label="Pods">
      {error ? (
        <p className={styles.error} role="alert">
          Couldn’t load the pods: {error.message}
        </p>
      ) : loading && servers.length === 0 ? (
        <p className={styles.muted}>Scanning for pods...</p>
      ) : servers.length === 0 ? (
        <p className={styles.muted}>No pods yet.</p>
      ) : (
        <ul className={styles.list}>
          {servers.map((server) => (
            <PodRow
              key={server.id}
              server={server}
              gameName={gameNames.get(server.game) ?? server.game}
            />
          ))}
        </ul>
      )}
      <Link className={styles.more} to="/pods">
        All pods ›
      </Link>
    </Panel>
  )
}

/**
 * One pod. It's its own component because each row needs its own
 * useServerControl, and hooks can't be called inside a loop.
 */
function PodRow({ server, gameName }: { server: Server; gameName: string }) {
  const { start, stop, pending, error } = useServerControl(server.id)

  return (
    <li className={styles.row}>
      <StatusLight status={server.status} />
      <div className={styles.main}>
        <Link className={styles.name} to={`/pods/${server.id}`}>
          {server.name}
        </Link>
        <span className={styles.sub}>{gameName}</span>
        <ConnectAddress ports={server.ports} podName={server.name} gameName={gameName} />
        {error && (
          <span className={styles.sub} role="alert" style={{ color: 'var(--color-danger)' }}>
            {error.message}
          </span>
        )}
      </div>
      <Can permission="server.control">
        <div className={styles.actions}>
          {canStop(server.status) ? (
            <Button variant="ghost" onClick={stop} disabled={pending}>
              Stop
            </Button>
          ) : (
            <Button onClick={start} disabled={pending || !canStart(server.status)}>
              Start
            </Button>
          )}
        </div>
      </Can>
    </li>
  )
}
