import { Link } from 'react-router'
import { Panel } from '../../components/Panel/Panel'

/** Shown for any path that doesn't match a route. */
export function NotFoundScreen() {
  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Off the chart</h1>
      <Panel label="404">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          Nothing lives at this address. <Link to="/pods">Back to Pods</Link>
        </p>
      </Panel>
    </section>
  )
}
