import { useState, type FormEvent } from 'react'
import { QRCodeSVG } from 'qrcode.react'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { Panel } from '../../components/Panel/Panel'
import { useAccountActions, useTwoFactor } from '../../hooks/useAccount'
import { useAction } from '../../hooks/useAction'
import { cx } from '../../lib/cx'
import { RecoveryCodes } from './RecoveryCodes'
import styles from './Account.module.css'

/**
 * Where the panel is in turning 2FA on. A union type: each step carries
 * only the data it needs, and TypeScript makes us check which step we're in
 * before touching that data.
 */
type Flow =
  | { step: 'idle' }
  | { step: 'scan'; secret: string; uri: string }
  | { step: 'codes'; codes: string[] }

/** Two-factor login: turn it on with an authenticator app, or turn it off. */
export function TwoFactorPanel() {
  const { status, loading, error } = useTwoFactor()
  const [flow, setFlow] = useState<Flow>({ step: 'idle' })
  const enabled = status?.enabled ?? false

  return (
    <Panel label="Two-factor login" accent={enabled}>
      {loading && !status ? (
        <p className={styles.muted}>Loading...</p>
      ) : error ? (
        <p className={styles.error} role="alert">
          {error.message}
        </p>
      ) : flow.step === 'scan' ? (
        <ScanStep
          secret={flow.secret}
          uri={flow.uri}
          onConfirmed={(codes) => setFlow({ step: 'codes', codes })}
          onCancel={() => setFlow({ step: 'idle' })}
        />
      ) : flow.step === 'codes' ? (
        <RecoveryCodes codes={flow.codes} onDone={() => setFlow({ step: 'idle' })} />
      ) : enabled ? (
        <DisableForm codesLeft={status?.recoveryCodesLeft ?? 0} />
      ) : (
        <BeginForm onStarted={(secret, uri) => setFlow({ step: 'scan', secret, uri })} />
      )}
    </Panel>
  )
}

/** Off: ask for the passphrase, then get a secret from Go. */
function BeginForm({ onStarted }: { onStarted: (secret: string, uri: string) => void }) {
  const { beginTwoFactor } = useAccountActions()
  const { run, busy, error } = useAction()
  const [passphrase, setPassphrase] = useState('')

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    await run(async () => {
      const setup = await beginTwoFactor(passphrase)
      onStarted(setup.secret, setup.uri)
    })
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <p className={styles.muted}>
        <span className={cx(styles.state, styles.off)}>Off.</span> With it on, logging in also needs
        a 6-digit code from an app like Google Authenticator, 1Password or Aegis.
      </p>
      <Field
        label="Your passphrase"
        type="password"
        autoComplete="current-password"
        value={passphrase}
        onChange={(e) => setPassphrase(e.target.value)}
      />
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button type="submit" disabled={!passphrase || busy}>
          {busy ? 'Starting...' : 'Set up two-factor'}
        </Button>
      </div>
    </form>
  )
}

type ScanStepProps = {
  secret: string
  uri: string
  onConfirmed: (codes: string[]) => void
  onCancel: () => void
}

/**
 * Scan the QR code (drawn right here in the browser: the secret never goes
 * to another site), then type one code to prove the app has it.
 */
function ScanStep({ secret, uri, onConfirmed, onCancel }: ScanStepProps) {
  const { confirmTwoFactor } = useAccountActions()
  const { run, busy, error } = useAction()
  const [code, setCode] = useState('')

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    await run(async () => onConfirmed(await confirmTwoFactor(code)))
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.setup}>
        <div className={styles.qr}>
          <QRCodeSVG value={uri} size={176} title="QR code for your authenticator app" />
        </div>
        <div className={styles.form}>
          <p className={styles.muted}>
            Scan this with your authenticator app. Can’t scan? Type this key instead:
          </p>
          <code className={styles.secret}>{secret}</code>
        </div>
      </div>
      <Field
        label="Code from the app"
        inputMode="numeric"
        autoComplete="one-time-code"
        value={code}
        // Keep the first 6 digits only, so a pasted "123 456" still works.
        // (maxLength would count the space and cut the last digit off.)
        onChange={(e) => setCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
      />
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button type="submit" disabled={code.length !== 6 || busy}>
          {busy ? 'Checking...' : 'Turn on'}
        </Button>
        <Button variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
      </div>
    </form>
  )
}

/** On: show how many recovery codes are left, and a way to turn it off. */
function DisableForm({ codesLeft }: { codesLeft: number }) {
  const { disableTwoFactor } = useAccountActions()
  const { run, busy, error } = useAction()
  const [passphrase, setPassphrase] = useState('')
  const [code, setCode] = useState('')

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    await run(() => disableTwoFactor(passphrase, code.trim()))
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <p className={styles.muted}>
        <span className={cx(styles.state, styles.on)}>On.</span> {codesLeft} of 10 recovery codes
        left.
      </p>
      <div className={styles.grid}>
        <Field
          label="Your passphrase"
          type="password"
          autoComplete="current-password"
          value={passphrase}
          onChange={(e) => setPassphrase(e.target.value)}
        />
        <Field
          label="Code"
          hint="From the app, or a recovery code."
          autoComplete="one-time-code"
          autoCapitalize="none"
          spellCheck={false}
          value={code}
          onChange={(e) => setCode(e.target.value)}
        />
      </div>
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button type="submit" variant="danger" disabled={!passphrase || !code.trim() || busy}>
          {busy ? 'Turning off...' : 'Turn off two-factor'}
        </Button>
      </div>
    </form>
  )
}
