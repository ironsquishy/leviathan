import { Route, Routes } from 'react-router'
import { AppShell } from './components/AppShell/AppShell'
import { Can } from './components/Can/Can'
import { useAuth } from './hooks/useAuth'
import { CrewScreen } from './screens/CrewScreen/CrewScreen'
import { LoginScreen } from './screens/LoginScreen/LoginScreen'
import { NewPodScreen } from './screens/NewPodScreen/NewPodScreen'
import { NoAccessScreen } from './screens/NoAccessScreen/NoAccessScreen'
import { NotFoundScreen } from './screens/NotFoundScreen/NotFoundScreen'
import { PodDetailScreen } from './screens/PodDetailScreen/PodDetailScreen'
import { PodsScreen } from './screens/PodsScreen/PodsScreen'
import { SettingsScreen } from './screens/SettingsScreen/SettingsScreen'
import { AuditScreen } from './screens/AuditScreen/AuditScreen'
import { HostScreen } from './screens/HostScreen/HostScreen'
import { BridgeScreen } from './screens/BridgeScreen/BridgeScreen'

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
        <Route index element={<BridgeScreen />} />
        <Route
          path="pods"
          element={
            <Can permission="server.view" otherwise={<NoAccessScreen />}>
              <PodsScreen />
            </Can>
          }
        />
        <Route
          path="pods/new"
          element={
            <Can permission="server.create" otherwise={<NoAccessScreen />}>
              <NewPodScreen />
            </Can>
          }
        />
        <Route
          path="pods/:id"
          element={
            <Can permission="server.view" otherwise={<NoAccessScreen />}>
              <PodDetailScreen />
            </Can>
          }
        />
        <Route
          path="host"
          element={
            <Can permission="host.view" otherwise={<NoAccessScreen />}>
              <HostScreen />
            </Can>
          }
        />
        {/* Hiding the nav link isn't enough: someone could type /crew. */}
        <Route
          path="crew"
          element={
            <Can permission="users.view" otherwise={<NoAccessScreen />}>
              <CrewScreen />
            </Can>
          }
        />
        <Route
          path="audit"
          element={
            <Can permission="audit.view" otherwise={<NoAccessScreen />}>
              <AuditScreen />
            </Can>
          }
        />
        <Route path="settings" element={<SettingsScreen />} />
        <Route path="*" element={<NotFoundScreen />} />
      </Route>
    </Routes>
  )
}
