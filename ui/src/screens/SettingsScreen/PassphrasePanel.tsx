import { useState, type FormEvent } from 'react'
import { MIN_PASSPHRASE_LENGTH } from '../../api/account'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { Panel } from '../../components/Panel/Panel'
import { useAccountActions } from '../../hooks/useAccount'
import { useAction } from '../../hooks/useAction'
import styles from './Account.module.css'

/** Change your own passphrase. Go logs you out everywhere afterwards. */
export function PassphrasePanel() {
  const { changePassphrase } = useAccountActions()
  const { run, busy, error } = useAction()
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [repeat, setRepeat] = useState('')

  // Checked here first so typos don't cost a round trip. Go checks again.
  const tooShort = next.length > 0 && next.length < MIN_PASSPHRASE_LENGTH
  const mismatch = repeat.length > 0 && repeat !== next
  const ready = current !== '' && next.length >= MIN_PASSPHRASE_LENGTH && repeat === next

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (ready) await run(() => changePassphrase(current, next))
  }

  return (
    <Panel label="Passphrase">
      <form className={styles.form} onSubmit={handleSubmit}>
        {/* autoComplete tells password managers which box is which. */}
        <Field
          label="Current passphrase"
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
        />
        <div className={styles.grid}>
          <Field
            label="New passphrase"
            type="password"
            autoComplete="new-password"
            hint={
              tooShort
                ? `Needs at least ${MIN_PASSPHRASE_LENGTH} characters.`
                : 'A few random words work well.'
            }
            value={next}
            onChange={(e) => setNext(e.target.value)}
          />
          <Field
            label="Repeat it"
            type="password"
            autoComplete="new-password"
            hint={mismatch ? 'Doesn’t match yet.' : undefined}
            value={repeat}
            onChange={(e) => setRepeat(e.target.value)}
          />
        </div>

        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}

        <div className={styles.actions}>
          <Button type="submit" disabled={!ready || busy}>
            {busy ? 'Changing...' : 'Change passphrase'}
          </Button>
          <span className={styles.muted}>You’ll be logged out everywhere, then log in again.</span>
        </div>
      </form>
    </Panel>
  )
}
