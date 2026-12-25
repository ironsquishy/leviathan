import type { ServerStatus } from '../../api/gql/graphql'
import { cx } from '../../lib/cx'
import { STATUS_STYLE } from '../../lib/serverStatus'
import styles from './StatusLight.module.css'

/** A colored diamond plus the status in words, so color is never the only signal. */
export function StatusLight({ status }: { status: ServerStatus }) {
  const { label, tone } = STATUS_STYLE[status]
  return (
    <span className={cx(styles.light, styles[tone])}>
      <span className={styles.dot} aria-hidden="true" />
      {label}
    </span>
  )
}
