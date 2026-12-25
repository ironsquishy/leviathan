import { Link } from 'react-router'
import { Panel } from '../../components/Panel/Panel'
import { useAuth } from '../../hooks/useAuth'
import { ROLE_LABELS } from '../../lib/roles'

/** Shown in place of a page the user's rank can't open. */
export function NoAccessScreen() {
  const { user } = useAuth()
  const rank = user ? ROLE_LABELS[user.role] : 'your rank'

  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Restricted</h1>
      <Panel label="No clearance">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          The {rank} rank doesn’t have clearance for this page. Ask the Admiral if you need it.{' '}
          <Link to="/pods">Back to Pods</Link>
        </p>
      </Panel>
    </section>
  )
}
