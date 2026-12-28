import { Link } from 'react-router'
import { Gauge } from '../../components/Gauge/Gauge'
import { Panel } from '../../components/Panel/Panel'
import { useHostStats } from '../../hooks/useHostStats'
import { formatBytes, formatPercent } from '../../lib/format'
import { percentOf } from '../../lib/host'
import styles from './BridgeScreen.module.css'

/** CPU, memory and disk now, reusing the Gauge from the Host page. */
export function MachinePanel() {
  const { latest, error } = useHostStats()

  if (error) {
    return (
      <Panel label="Machine">
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      </Panel>
    )
  }

  if (!latest) {
    return (
      <Panel label="Machine">
        <p className={styles.muted}>Reading the machine...</p>
      </Panel>
    )
  }

  const memory = percentOf(latest.memoryUsed, latest.memoryTotal)
  const disk = percentOf(latest.diskUsed, latest.diskTotal)

  return (
    <Panel label="Machine">
      <div className={styles.gauges}>
        <Gauge
          label="CPU"
          percent={latest.cpuPercent}
          value={formatPercent(latest.cpuPercent)}
          detail={`${latest.cpuCount} cores`}
        />
        <Gauge
          label="Memory"
          percent={memory}
          value={formatPercent(memory)}
          detail={`${formatBytes(latest.memoryUsed)} of ${formatBytes(latest.memoryTotal)}`}
        />
        <Gauge
          label="Disk"
          percent={disk}
          value={formatPercent(disk)}
          detail={`${formatBytes(latest.diskFree)} free`}
        />
      </div>
      <Link className={styles.more} to="/host">
        Host details ›
      </Link>
    </Panel>
  )
}
