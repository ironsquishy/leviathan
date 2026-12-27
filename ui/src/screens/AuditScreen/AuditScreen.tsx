import { useState } from 'react'
import { Panel } from '../../components/Panel/Panel'
import type { AuditFilter } from '../../hooks/useAuditLog'
import { AuditFilters } from './AuditFilters'
import { AuditTable } from './AuditTable'
import styles from './AuditScreen.module.css'

/** Who did what, and when. Admiral and Captain only (audit.view). */
export function AuditScreen() {
  const [filter, setFilter] = useState<AuditFilter>({ action: '', actor: '' })

  return (
    <section className={styles.screen}>
      <h1 className={styles.title}>Audit log</h1>

      <Panel label="Filter">
        <AuditFilters value={filter} onChange={setFilter} />
      </Panel>

      {/* A new filter is a new list: the key starts the table fresh, so
          its paging starts again from the newest event. */}
      <AuditTable key={`${filter.action}|${filter.actor}`} filter={filter} />
    </section>
  )
}
