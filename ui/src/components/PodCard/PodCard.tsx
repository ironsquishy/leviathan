import { Link } from 'react-router'
import type { ServersQuery } from '../../api/gql/graphql'
import { useServerControl } from '../../hooks/useServerControl'
import { useServerStats } from '../../hooks/useServerStats'
import { cx } from '../../lib/cx'
import { formatBytes, formatCores } from '../../lib/format'
import { canStart, canStop } from '../../lib/serverStatus'
import { Button } from '../Button/Button'
import { Can } from '../Can/Can'
import { Panel } from '../Panel/Panel'
import { StatusLight } from '../StatusLight/StatusLight'
import styles from './PodCard.module.css'
import { ConnectAddress } from '../ConnectAddress/ConnectAddress'

// The type of one server in the Servers query, taken from codegen's output.
type Server = ServersQuery['servers'][number]

type PodCardProps = {
  server: Server
  gameName: string
}

/** One pod: name, game, status, address, ports live usage, and start/stop. */
export function PodCard({ server, gameName }: PodCardProps) {
  const { start, stop, pending, error } = useServerControl(server.id)
  const stats = useServerStats(server.id, server.status === 'RUNNING')

  const memoryShare =
    stats?.memoryLimit != null ? Math.min(stats.memoryUsed / stats.memoryLimit, 1) : null

  return (
    <Panel label={gameName} accent={server.status === 'RUNNING'}>
      <div className={styles.head}>
        <h2 className={styles.name}>
          {/* The name opens the pod's own page. */}
          <Link to={`/pods/${server.id}`}>{server.name}</Link>
        </h2>
        <StatusLight status={server.status} />
      </div>

      <dl className={styles.facts}>
        <dt>Connect</dt>
        <dd>
          <ConnectAddress ports={server.ports} podName={server.name} gameName={gameName} />
        </dd>

        <dt>Ports</dt>
        <dd>
          {server.ports.length > 0
            ? server.ports.map((p) => `${p.hostPort}/${p.protocol}`).join(', ')
            : 'None'}
        </dd>

        <dt>CPU</dt>
        <dd>{stats ? formatCores(stats.cpuCores) : '—'}</dd>

        <dt>Memory</dt>
        <dd>
          {stats ? (
            <>
              {formatBytes(stats.memoryUsed)}
              {stats.memoryLimit != null && ` of ${formatBytes(stats.memoryLimit)}`}
              {memoryShare != null && (
                <div className={styles.bar}>
                  <div
                    className={cx(styles.fill, memoryShare > 0.9 && styles.high)}
                    style={{ width: `${memoryShare * 100}%` }}
                  />
                </div>
              )}
            </>
          ) : (
            '—'
          )}
        </dd>
      </dl>

      {/* Everyone sees the buttons; ranks without server.control get them disabled. */}
      <Can permission="server.control">
        {(allowed) => (
          <div className={styles.actions}>
            <Button onClick={start} disabled={!allowed || pending || !canStart(server.status)}>
              Start
            </Button>
            <Button
              variant="ghost"
              onClick={stop}
              disabled={!allowed || pending || !canStop(server.status)}
            >
              Stop
            </Button>
          </div>
        )}
      </Can>

      {error && (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      )}
    </Panel>
  )
}
