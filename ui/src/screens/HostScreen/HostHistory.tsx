import type { HostStatsFieldsFragment } from '../../api/gql/graphql'
import { Sparkline } from '../../components/Sparkline/Sparkline'
import { formatBytes, formatPercent, formatRate } from '../../lib/format'
import styles from './HostScreen.module.css'

/** The last hour as small charts, reusing the Sparkline from the pod page. */
export function HostHistory({ history }: { history: HostStatsFieldsFragment[] }) {
  const memoryTotal = history.at(-1)?.memoryTotal

  return (
    <div className={styles.charts}>
      <Sparkline
        label="CPU"
        values={history.map((s) => s.cpuPercent)}
        format={formatPercent}
        max={100}
      />
      <Sparkline
        label="Memory"
        values={history.map((s) => s.memoryUsed)}
        format={formatBytes}
        max={memoryTotal}
      />
      <Sparkline
        label="Download"
        values={history.map((s) => s.networkReceived)}
        format={formatRate}
      />
      <Sparkline label="Upload" values={history.map((s) => s.networkSent)} format={formatRate} />
    </div>
  )
}
