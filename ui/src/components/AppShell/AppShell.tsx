import { NavLink, Outlet } from 'react-router'
import { useAuth } from '../../hooks/useAuth'
import { useServerInfo } from '../../hooks/useServerInfo'
import { cx } from '../../lib/cx'
import { hasPermission, type Permission } from '../../lib/permissions'
import { Button } from '../Button/Button'
import { RoleBadge } from '../RoleBadge/RoleBadge'
import styles from './AppShell.module.css'

type NavItem = { to: string; label: string; permission?: Permission; end?: boolean }

// A link with a permission only shows for ranks that have it.
const NAV: NavItem[] = [
  // end: only light up on exactly "/", not on every page under it.
  { to: '/', label: 'Bridge', end: true },
  { to: '/pods', label: 'Pods', permission: 'server.view' },
  { to: '/host', label: 'Host', permission: 'host.view' },
  { to: '/crew', label: 'Crew', permission: 'users.view' },
  { to: '/audit', label: 'Audit', permission: 'audit.view' },
  { to: '/settings', label: 'Settings' },
]

/**
 * The frame around every logged-in screen: top bar, side navigation, and
 * an <Outlet /> where the current route's screen is drawn.
 */
export function AppShell() {
  const { user, logout } = useAuth()
  const { info } = useServerInfo()

  // Hooks can't be called inside a loop, so filter with the plain helper.
  const links = NAV.filter(
    (item) => !item.permission || hasPermission(user?.permissions, item.permission),
  )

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
        {links.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.end}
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
