import { Button } from './components/Button/Button'
import { Panel } from './components/Panel/Panel'
import { useAuth } from './hooks/useAuth'
import { useServerInfo } from './hooks/useServerInfo'
import { LoginScreen } from './screens/LoginScreen/LoginScreen'

// The gate: nobody sees the dashboard until `me` says who they are.
// F5 replaces the style check below with real routes and an app shell.
export default function App() {
  const { user, loading, logout } = useAuth()
  const { info } = useServerInfo()

  if (loading) {
    return <p style={{ padding: 32, color: 'var(--color-muted)' }}>Connecting...</p>
  }

  if (!user) {
    return <LoginScreen />
  }

  return (
    <main style={{ maxWidth: 720, margin: '0 auto', padding: 32, display: 'grid', gap: 24 }}>
      <h1 style={{ color: 'var(--color-accent)', fontSize: 48 }}>LEVIATHAN</h1>

      <Panel label="Signed in" accent>
        <div style={{ display: 'flex', gap: 16, alignItems: 'center', flexWrap: 'wrap' }}>
          <p style={{ margin: 0, flex: 1, fontFamily: 'var(--font-mono)' }}>
            {user.username} · {user.role}
          </p>
          <Button variant="ghost" onClick={logout}>
            Log out
          </Button>
        </div>
      </Panel>

      <Panel label="System">
        <p style={{ margin: 0, fontFamily: 'var(--font-mono)' }}>
          {info ? `Leviathan ${info.version} · commit ${info.commit}` : 'Contacting server...'}
        </p>
      </Panel>
    </main>
  )
}
