import { NavLink, Outlet } from 'react-router'
import { useAuth } from '../../hooks/useAuth'
import { useServerInfo } from '../../hooks/useServerInfo'
import { cx } from '../../lib/cx'
import { Button } from '../Button/Button'
import { RoleBadge } from '../RoleBadge/RoleBadge'
import styles from './AppShell.module.css'

const NAV = [
  { to: '/pods', label: 'Pods' },
  { to: '/crew', label: 'Crew' },
  { to: '/settings', label: 'Settings' },
]

/**
 * The frame around every logged-in screen: top bar, side navigation, and
 * an <Outlet /> where the current route's screen is drawn.
 */
export function AppShell() {
  const { user, logout } = useAuth()
  const { info } = useServerInfo()

  return (
    <div className={styles.shell}>
      <header className={styles.top}>
        <span className={styles.logo}>LEVIATHAN</span>
        {user && (
          <div className={styles.user}>
            <span>{user.username}</span>
            <RoleBadge role={user.role} />
          </div>
        )}
        <Button variant="ghost" onClick={logout}>
          Log out
        </Button>
      </header>

      <nav className={styles.nav} aria-label="Main">
        {NAV.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) => cx(styles.link, isActive && styles.active)}
          >
            {item.label}
          </NavLink>
        ))}
        {info && <span className={styles.version}>{info.version}</span>}
      </nav>

      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  )
}
