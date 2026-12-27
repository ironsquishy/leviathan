import { useState, type FormEvent } from 'react'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { SelectField } from '../../components/Field/SelectField'
import { Panel } from '../../components/Panel/Panel'
import type { Role } from '../../api/gql/graphql'
import { useCrewActions, type Handover } from '../../hooks/useCrew'
import { rolesBelow } from '../../lib/roles'
import styles from './CrewScreen.module.css'

type AddCrewPanelProps = {
  myRole: Role
  onHandover: (handover: Handover) => void
}

/** Add an account. Go makes up the passphrase; you pick the name and rank. */
export function AddCrewPanel({ myRole, onHandover }: AddCrewPanelProps) {
  const { create } = useCrewActions()
  // You can only hand out ranks below your own. The lowest is the default.
  const choices = rolesBelow(myRole)
  const [username, setUsername] = useState('')
  const [role, setRole] = useState<Role>(choices[choices.length - 1])
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaving(true)
    setError(null)
    try {
      onHandover(await create(username.trim(), role))
      setUsername('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not add them.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Panel label="Add crew">
      <form className={styles.form} onSubmit={handleSubmit}>
        <div className={styles.grid}>
          <Field
            label="Callsign"
            hint="Their username. No spaces."
            autoCapitalize="none"
            autoComplete="off"
            spellCheck={false}
            required
            maxLength={32}
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <SelectField
            label="Rank"
            hint="Only ranks below yours."
            options={choices}
            value={role}
            onChange={(e) => setRole(e.target.value as Role)}
          />
        </div>

        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}

        <div className={styles.actions}>
          <Button type="submit" disabled={saving || !username.trim()}>
            {saving ? 'Adding...' : 'Add to crew'}
          </Button>
        </div>
      </form>
    </Panel>
  )
}
