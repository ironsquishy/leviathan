import { useState } from 'react'
import { Button } from '../../components/Button/Button'
import { Panel } from '../../components/Panel/Panel'
import { RoleBadge } from '../../components/RoleBadge/RoleBadge'
import type { Role } from '../../api/gql/graphql'
import { useCrewActions, type Handover } from '../../hooks/useCrew'
import { hasPermission } from '../../lib/permissions'
import { outranks, ROLE_LABELS, rolesBelow } from '../../lib/roles'
import { formatDateTime } from '../../lib/time'
import styles from './CrewScreen.module.css'

type Member = { id: string; username: string; role: Role; createdAt: string }
type Me = { id: string; role: Role; permissions: string[] }

type CrewTableProps = {
  users: Member[]
  me: Me
  onHandover: (handover: Handover) => void
}

/** Every account in a table, with controls on the rows you may manage. */
export function CrewTable({ users, me, onHandover }: CrewTableProps) {
  return (
    <Panel label={`Crew · ${users.length}`}>
      {/* Wide tables scroll inside this box on phones instead of the page. */}
      <div className={styles.scroll}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th scope="col">Callsign</th>
              <th scope="col">Rank</th>
              <th scope="col">Joined</th>
              <th scope="col">
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {users.map((member) => (
              <CrewRow key={member.id} member={member} me={me} onHandover={onHandover} />
            ))}
          </tbody>
        </table>
      </div>
    </Panel>
  )
}

type CrewRowProps = {
  member: Member
  me: Me
  onHandover: (handover: Handover) => void
}

/**
 * One account. Each row keeps its own state (busy, confirm, error), so
 * working on one person doesn't touch the others.
 */
function CrewRow({ member, me, onHandover }: CrewRowProps) {
  const { setRole, resetPassphrase, remove } = useCrewActions()
  const [busy, setBusy] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const isMe = member.id === me.id
  // The same rules Go checks: users.manage, not yourself, and only people
  // ranked below you (so never the Admiral). Go still has the final say.
  const canManage =
    hasPermission(me.permissions, 'users.manage') && !isMe && outranks(me.role, member.role)

  /** Run one action with the busy flag and error message handled. */
  async function run(action: () => Promise<void>) {
    setBusy(true)
    setError(null)
    try {
      await action()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'That didn’t work.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <tr>
      <td className={styles.name}>
        {member.username}
        {isMe && <span className={styles.you}>you</span>}
        {error && (
          <span className={styles.rowError} role="alert">
            {error}
          </span>
        )}
      </td>
      <td>
        {canManage ? (
          <select
            className={styles.select}
            aria-label={`Rank for ${member.username}`}
            value={member.role}
            disabled={busy}
            onChange={(e) => run(() => setRole(member.id, e.target.value as Role))}
          >
            {rolesBelow(me.role).map((role) => (
              <option key={role} value={role}>
                {ROLE_LABELS[role]}
              </option>
            ))}
          </select>
        ) : (
          <RoleBadge role={member.role} />
        )}
      </td>
      <td className={styles.date}>{formatDateTime(member.createdAt)}</td>
      <td>
        {canManage && (
          <div className={styles.rowActions}>
            {confirming ? (
              // Keep lands where Remove was, so a double-click on Remove
              // can't confirm by accident.
              <>
                <Button
                  variant="danger"
                  disabled={busy}
                  aria-label={`Confirm remove ${member.username}`}
                  onClick={() => run(() => remove(member.id))}
                >
                  Confirm
                </Button>
                <Button variant="ghost" onClick={() => setConfirming(false)}>
                  Keep
                </Button>
              </>
            ) : (
              <>
                <Button
                  variant="ghost"
                  disabled={busy}
                  aria-label={`Reset passphrase for ${member.username}`}
                  onClick={() => run(async () => onHandover(await resetPassphrase(member.id)))}
                >
                  Reset
                </Button>
                <Button
                  variant="ghost"
                  disabled={busy}
                  aria-label={`Remove ${member.username}`}
                  onClick={() => setConfirming(true)}
                >
                  Remove
                </Button>
              </>
            )}
          </div>
        )}
      </td>
    </tr>
  )
}
