import type { HostStatsFieldsFragment } from '../../api/gql/graphql'
import { Gauge } from '../../components/Gauge/Gauge'
import { formatBytes, formatPercent } from '../../lib/format'
import { percentOf } from '../../lib/host'
import styles from './HostScreen.module.css'

/** CPU, memory and disk as gauges. */
export function HostGauges({ stats }: { stats: HostStatsFieldsFragment }) {
  const memory = percentOf(stats.memoryUsed, stats.memoryTotal)
  const disk = percentOf(stats.diskUsed, stats.diskTotal)

  return (
    <div className={styles.grid}>
      <Gauge
        label="CPU"
        percent={stats.cpuPercent}
        value={formatPercent(stats.cpuPercent)}
        detail={`${stats.cpuCount} cores`}
      />
      <Gauge
        label="Memory"
        percent={memory}
        value={formatPercent(memory)}
        detail={`${formatBytes(stats.memoryUsed)} of ${formatBytes(stats.memoryTotal)}`}
      />
      <Gauge
        label="Disk"
        percent={disk}
        value={formatPercent(disk)}
        detail={`${formatBytes(stats.diskFree)} free of ${formatBytes(stats.diskTotal)}`}
      />
    </div>
  )
}
