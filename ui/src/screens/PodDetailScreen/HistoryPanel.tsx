import { useState } from 'react'
import type { ChartRange } from '../../api/gql/graphql'
import { Button } from '../../components/Button/Button'
import { Panel } from '../../components/Panel/Panel'
import { Sparkline } from '../../components/Sparkline/Sparkline'
import { useServerChart } from '../../hooks/useServerChart'
import { cx } from '../../lib/cx'
import { formatBytes, formatCores } from '../../lib/format'
import styles from './PodDetailScreen.module.css'

const RANGES: { value: ChartRange; label: string }[] = [
  { value: 'DAY', label: '24 hours' },
  { value: 'WEEK', label: '7 days' },
]

type HistoryPanelProps = {
  id: string
  /** The memory limit in MB, used as the top of the memory chart. */
  memoryLimitMB: number | null
}

/** CPU and memory over the last day or week. */
export function HistoryPanel({ id, memoryLimitMB }: HistoryPanelProps) {
  const [range, setRange] = useState<ChartRange>('DAY')
  const { points, error } = useServerChart(id, range)

  return (
    <Panel label="History">
      {/* aria-pressed tells screen readers which range is showing. */}
      <div className={styles.toggle} role="group" aria-label="Range">
        {RANGES.map((r) => (
          <Button
            key={r.value}
            variant="ghost"
            aria-pressed={range === r.value}
            onClick={() => setRange(r.value)}
          >
            {r.label}
          </Button>
        ))}
      </div>

      {error ? (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      ) : (
        <div className={styles.grid}>
          <Sparkline label="CPU peak" values={points.map((p) => p.cpuPeak)} format={formatCores} />
          <Sparkline
            label="Memory"
            values={points.map((p) => p.memoryUsed)}
            format={formatBytes}
            max={memoryLimitMB != null ? memoryLimitMB * 1024 * 1024 : undefined}
          />
        </div>
      )}

      <p className={cx(styles.muted, styles.footnote)}>
        Times when the pod was stopped are left out, so the line joins across them.
      </p>
    </Panel>
  )
}
