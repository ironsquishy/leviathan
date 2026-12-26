import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { Button } from '../../components/Button/Button'
import { CheckField } from '../../components/Field/CheckField'
import { Field } from '../../components/Field/Field'
import { Panel } from '../../components/Panel/Panel'
import { useDeleteServer } from '../../hooks/useDeleteServer'
import styles from './PodDetailScreen.module.css'

/**
 * Delete the pod. Typing its name first makes a slip of the mouse
 * harmless. Saves are kept unless the box is ticked; a new pod with the
 * same name picks kept saves back up.
 */
export function DeletePanel({ id, name }: { id: string; name: string }) {
  const navigate = useNavigate()
  const { remove, deleting, error } = useDeleteServer(id)
  const [typed, setTyped] = useState('')
  const [deleteData, setDeleteData] = useState(false)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (typed !== name) return
    if (await remove(deleteData)) navigate('/pods')
  }

  return (
    <Panel label="Danger zone">
      <form className={styles.form} onSubmit={handleSubmit}>
        {/* Labels are shown in capitals by Field's CSS, so the name goes in
            the hint, which keeps its real lowercase spelling. */}
        <Field
          label="Confirm the pod's name"
          hint={`Type ${name} to delete this pod.`}
          autoCapitalize="none"
          autoComplete="off"
          spellCheck={false}
          value={typed}
          // Pod names are always lowercase, so typing in capitals still matches.
          onChange={(e) => setTyped(e.target.value.toLowerCase())}
        />
        <CheckField
          label="Also delete its saves"
          hint="Can’t be undone. Leave unticked to keep the world for later."
          checked={deleteData}
          onChange={(e) => setDeleteData(e.target.checked)}
        />

        {error && (
          <p className={styles.error} role="alert">
            {error.message}
          </p>
        )}

        <div className={styles.actions}>
          <Button type="submit" variant="danger" disabled={typed !== name || deleting}>
            {deleting ? 'Deleting...' : 'Delete pod'}
          </Button>
        </div>
      </form>
    </Panel>
  )
}
