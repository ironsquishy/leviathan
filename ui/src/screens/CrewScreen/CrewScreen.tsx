import { useState } from 'react'
import { Can } from '../../components/Can/Can'
import { Panel } from '../../components/Panel/Panel'
import { useAuth } from '../../hooks/useAuth'
import { useCrew, type Handover } from '../../hooks/useCrew'
import { AddCrewPanel } from './AddCrewPanel'
import { CrewTable } from './CrewTable'
import { HandoverPanel } from './HandoverPanel'
import { RanksPanel } from './RanksPanel'
import styles from './CrewScreen.module.css'

/**
 * Dashboard accounts. Everyone with users.view sees the list and the ranks
 * table; Captains and the Admiral can add people, change ranks below their
 * own, reset passphrases and remove accounts.
 */
export function CrewScreen() {
  const { user } = useAuth()
  const { users, roles, loading, error } = useCrew()
  // A passphrase to hand over, after adding someone or resetting theirs.
  const [handover, setHandover] = useState<Handover | null>(null)

  return (
    <section className={styles.screen}>
      <h1 className={styles.title}>Crew</h1>

      {handover && <HandoverPanel handover={handover} onDone={() => setHandover(null)} />}

      {loading && users.length === 0 ? (
        <p className={styles.muted}>Loading crew...</p>
      ) : error ? (
        <Panel label="Signal lost">
          <p className={styles.error} role="alert">
            {error.message}
          </p>
        </Panel>
      ) : (
        user && <CrewTable users={users} me={user} onHandover={setHandover} />
      )}

      <Can permission="users.manage">
        {user && <AddCrewPanel myRole={user.role} onHandover={setHandover} />}
      </Can>

      <RanksPanel roles={roles} />
    </section>
  )
}
