import type { Role } from '../../api/gql/graphql'
import { cx } from '../../lib/cx'
import { ROLE_LABELS } from '../../lib/roles'
import styles from './RoleBadge.module.css'

/** A small chamfered tag showing a user's rank, colored by rank. */
export function RoleBadge({ role }: { role: Role }) {
  return <span className={cx(styles.badge, styles[role])}>{ROLE_LABELS[role]}</span>
}
