import { useState, type FormEvent } from 'react'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { SelectField } from '../../components/Field/SelectField'
import { useAuditFilterOptions, type AuditFilter } from '../../hooks/useAuditLog'
import styles from './AuditScreen.module.css'

type AuditFiltersProps = {
  value: AuditFilter
  onChange: (filter: AuditFilter) => void
}

/**
 * Pick an action and a user, then press Filter. The fields keep their own
 * draft state, so the log only reloads when you ask, not on every key.
 */
export function AuditFilters({ value, onChange }: AuditFiltersProps) {
  const { actions, actors } = useAuditFilterOptions()
  const [action, setAction] = useState(value.action)
  const [actor, setActor] = useState(value.actor)

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    onChange({ action, actor: actor.trim() })
  }

  function clear() {
    setAction('')
    setActor('')
    onChange({ action: '', actor: '' })
  }

  return (
    <form className={styles.filters} onSubmit={handleSubmit}>
      <SelectField
        label="Action"
        placeholder="All actions"
        options={actions}
        value={action}
        onChange={(e) => setAction(e.target.value)}
      />
      {/* A <datalist> suggests usernames as you type, but still allows any
          name: failed logins can come from names that don't exist. */}
      <Field
        label="User"
        placeholder="Everyone"
        list="audit-actors"
        autoCapitalize="none"
        autoComplete="off"
        spellCheck={false}
        value={actor}
        onChange={(e) => setActor(e.target.value)}
      />
      <datalist id="audit-actors">
        {actors.map((name) => (
          <option key={name} value={name} />
        ))}
      </datalist>
      <div className={styles.actions}>
        <Button type="submit">Filter</Button>
        <Button variant="ghost" onClick={clear}>
          Clear
        </Button>
      </div>
    </form>
  )
}
