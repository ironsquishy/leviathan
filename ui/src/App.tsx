import { Navigate, Route, Routes } from 'react-router'
import { AppShell } from './components/AppShell/AppShell'
import { useAuth } from './hooks/useAuth'
import { CrewScreen } from './screens/CrewScreen/CrewScreen'
import { LoginScreen } from './screens/LoginScreen/LoginScreen'
import { NotFoundScreen } from './screens/NotFoundScreen/NotFoundScreen'
import { PodsScreen } from './screens/PodsScreen/PodsScreen'
import { SettingsScreen } from './screens/SettingsScreen/SettingsScreen'

export default function App() {
  const { user, loading } = useAuth()

  if (loading) {
    return <p style={{ padding: 32, color: 'var(--color-muted)' }}>Connecting...</p>
  }

  // The gate stays: logged out, every address shows the login screen. The
  // URL is kept, so after logging in you land on the page you asked for.
  if (!user) {
    return <LoginScreen />
  }

  return (
    <Routes>
      {/* AppShell draws the frame; the child route fills its <Outlet />. */}
      <Route element={<AppShell />}>
        <Route index element={<Navigate to="/pods" replace />} />
        <Route path="pods" element={<PodsScreen />} />
        <Route path="crew" element={<CrewScreen />} />
        <Route path="settings" element={<SettingsScreen />} />
        <Route path="*" element={<NotFoundScreen />} />
      </Route>
    </Routes>
  )
}
