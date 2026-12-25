import { Panel } from '../../components/Panel/Panel'

// Placeholder until its own step fills it in.
export function PodsScreen() {
  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Pods</h1>
      <Panel label="Coming soon">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          Your game servers will appear here as a grid of cards. Built in F7.
        </p>
      </Panel>
    </section>
  )
}
