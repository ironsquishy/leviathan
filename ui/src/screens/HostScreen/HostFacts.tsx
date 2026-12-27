import type { HostStatsFieldsFragment } from '../../api/gql/graphql'
import { formatBytes, formatRate } from '../../lib/format'
import { formatUptime } from '../../lib/time'
import styles from './HostScreen.module.css'

/** The numbers that don't need a gauge: load, swap, network, uptime. */
export function HostFacts({ stats }: { stats: HostStatsFieldsFragment }) {
  // A load above the core count means work is queueing for the CPU.
  const overloaded = stats.load1 > stats.cpuCount

  return (
    <dl className={styles.facts}>
      <dt>Load</dt>
      <dd className={overloaded ? styles.hot : undefined}>
        {stats.load1.toFixed(2)} · {stats.load5.toFixed(2)} · {stats.load15.toFixed(2)}
        <span className={styles.muted}> (1, 5, 15 min; {stats.cpuCount} cores)</span>
      </dd>

      <dt>Swap</dt>
      <dd>
        {stats.swapTotal > 0
          ? `${formatBytes(stats.swapUsed)} of ${formatBytes(stats.swapTotal)}`
          : 'None'}
      </dd>

      <dt>Network</dt>
      <dd>
        ↓ {formatRate(stats.networkReceived)} · ↑ {formatRate(stats.networkSent)}
      </dd>

      <dt>Up for</dt>
      <dd>{formatUptime(stats.uptimeSeconds)}</dd>
    </dl>
  )
}
