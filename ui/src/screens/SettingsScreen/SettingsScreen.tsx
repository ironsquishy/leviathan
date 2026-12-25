import { Panel } from '../../components/Panel/Panel'

// Placeholder until its own step fills it in.
export function SettingsScreen() {
  return (
    <section style={{ display: 'grid', gap: 24 }}>
      <h1 style={{ fontSize: 36 }}>Settings</h1>
      <Panel label="Coming soon">
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>
          Your account, passphrase and two-factor login. Built in F13.
        </p>
      </Panel>
    </section>
  )
}
