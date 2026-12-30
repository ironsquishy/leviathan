import type { ServerDetailQuery } from '../../api/gql/graphql'
import { Button } from '../../components/Button/Button'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { StatusLight } from '../../components/StatusLight/StatusLight'
import { useServerControl } from '../../hooks/useServerControl'
import { useServerStats } from '../../hooks/useServerStats'
import { formatBytes, formatCores } from '../../lib/format'
import { canStart, canStop } from '../../lib/serverStatus'
import { formatDateTime } from '../../lib/time'
import styles from './PodDetailScreen.module.css'
import { ConnectAddress } from '../../components/ConnectAddress/ConnectAddress'

type Server = ServerDetailQuery['servers'][number]

/** Status, the facts about the pod, live usage, and start/stop. */
export function OverviewPanel({ server, gameName }: { server: Server; gameName: string }) {
  const { start, stop, pending, error } = useServerControl(server.id)
  const stats = useServerStats(server.id, server.status === 'RUNNING')
  const { memoryMB, cpuCores } = server.limits

  return (
    <Panel label="Overview" accent={server.status === 'RUNNING'}>
      <StatusLight status={server.status} />

      <dl className={styles.facts}>
        <dt>Game</dt>
        <dd>{gameName}</dd>

        <dt>Created</dt>
        <dd>{formatDateTime(server.createdAt)}</dd>

        <dt>Connect</dt>
        <dd>
          <ConnectAddress ports={server.ports} podName={server.name} gameName={gameName} />
        </dd>

        <dt>Ports</dt>
        <dd>
          {server.ports.length > 0
            ? server.ports.map((p) => `${p.hostPort} → ${p.containerPort}/${p.protocol}`).join(', ')
            : 'None'}
        </dd>

        <dt>Limits</dt>
        <dd>
          {memoryMB != null ? `${memoryMB} MB` : 'Any memory'},{' '}
          {cpuCores != null ? formatCores(cpuCores) : 'any CPU'}
        </dd>

        <dt>CPU now</dt>
        <dd>{stats ? formatCores(stats.cpuCores) : '—'}</dd>

        <dt>Memory now</dt>
        <dd>{stats ? formatBytes(stats.memoryUsed) : '—'}</dd>
      </dl>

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
