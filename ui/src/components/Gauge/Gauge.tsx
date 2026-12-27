import { cx } from '../../lib/cx'
import { meterTone } from '../../lib/host'
import styles from './Gauge.module.css'

type GaugeProps = {
  label: string
  /** 0 to 100. */
  percent: number
  /** The big number, e.g. "42%". */
  value: string
  /** The small line under it, e.g. "6.1 GB of 16 GB". */
  detail: string
}

// The bar is drawn as separate blocks, like a hardware level meter.
const SEGMENTS = 20

/** One reading as a big number and a segmented bar that turns amber, then red. */
export function Gauge({ label, percent, value, detail }: GaugeProps) {
  const clamped = Math.min(Math.max(percent, 0), 100)
  const lit = Math.round((clamped / 100) * SEGMENTS)
  const tone = meterTone(clamped)

  return (
    <figure className={cx(styles.gauge, styles[tone])}>
      <figcaption className={styles.label}>{label}</figcaption>
      <div className={styles.value}>{value}</div>
      {/* role="meter" lets screen readers announce it as a level. */}
      <div
        className={styles.bar}
        role="meter"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(clamped)}
        aria-valuetext={`${value}, ${detail}`}
      >
        {Array.from({ length: SEGMENTS }, (_, i) => (
          <span key={i} className={cx(styles.segment, i < lit && styles.lit)} />
        ))}
      </div>
      <div className={styles.detail}>{detail}</div>
    </figure>
  )
}
