import { Panel } from '../../components/Panel/Panel'

// Placeholder until its own step fills it in.
export function CrewScreen() {
  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Crew</h1>
      <Panel label="Coming soon">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          Dashboard users and their ranks. Built in F12.
        </p>
      </Panel>
    </section>
  )
}
