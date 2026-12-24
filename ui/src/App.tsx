import { Button } from './components/Button/Button'
import { Panel } from './components/Panel/Panel'

// Temporary style check: shows each piece from F2 on one screen.
// The login screen replaces this in F4.
export default function App() {
  return (
    <main style={{ maxWidth: 720, margin: '0 auto', padding: 32, display: 'grid', gap: 24 }}>
      <h1 style={{ color: 'var(--color-accent)', fontSize: 48 }}>LEVIATHAN</h1>

      <Panel label="Reactor status" accent>
        <p style={{ margin: 0, font: '700 40px/1 var(--font-display)' }}>98.6%</p>
        <p style={{ margin: 0, color: 'var(--color-muted)' }}>All systems nominal.</p>
      </Panel>

      <Panel label="Controls">
        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
          <Button>Start</Button>
          <Button variant="ghost">Restart</Button>
          <Button variant="danger">Stop</Button>
          <Button disabled>Locked</Button>
        </div>
      </Panel>

      <Panel label="Console">
        <code style={{ fontFamily: 'var(--font-mono)', color: 'var(--color-muted)' }}>
          [12:04:11] Server started on port 25565
        </code>
      </Panel>
    </main>
  )
}