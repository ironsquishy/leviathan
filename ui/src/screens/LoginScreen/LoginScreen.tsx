import { useState, type FormEvent } from 'react'
import { Button } from '../../components/Button/Button'
import { Field } from '../../components/Field/Field'
import { Panel } from '../../components/Panel/Panel'
import { useAuth } from '../../hooks/useAuth'
import styles from './LoginScreen.module.css'

/**
 * Two steps on one screen: callsign and passphrase first, then the 2FA
 * code if the account has 2FA. The server is stateless between them, so
 * the second request sends all three values.
 */
export function LoginScreen() {
  const { login } = useAuth()

  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  const [step, setStep] = useState<'password' | 'code'>('password')
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault() // stop the browser's own page-reloading submit
    setError(null)
    setPending(true)

    const result = await login({
      username,
      password,
      code: step === 'code' ? code : undefined,
    })
    setPending(false)

    switch (result.kind) {
      case 'ok':
        return // useAuth refetches `me`, and App swaps this screen out
      case 'needCode':
        setStep('code')
        return
      case 'wrongCode':
        setCode('')
        setError(result.message)
        return
      case 'rateLimited': {
        const minutes = Math.ceil(result.retryAfterSeconds / 60)
        setError(`Too many attempts. Try again in ${minutes} minute${minutes === 1 ? '' : 's'}.`)
        return
      }
      default:
        setError(result.message)
    }
  }

  function startOver() {
    setStep('password')
    setCode('')
    setPassword('')
    setError(null)
  }

  return (
    <main className={styles.screen}>
      <div className={styles.box}>
        <header>
          <h1 className={styles.title}>LEVIATHAN</h1>
          <p className={styles.subtitle}>Command access</p>
        </header>

        <Panel label={step === 'password' ? 'Identify' : 'Two-factor check'} accent>
          <form className={styles.form} onSubmit={handleSubmit}>
            {step === 'password' ? (
              <>
                <Field
                  label="Callsign"
                  name="username"
                  autoComplete="username"
                  autoCapitalize="none"
                  spellCheck={false}
                  required
                  autoFocus
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                />
                <Field
                  label="Passphrase"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                />
              </>
            ) : (
              <Field
                label="Authenticator code"
                name="code"
                hint="6 digits from your app, or one of your recovery codes."
                autoComplete="one-time-code"
                autoCapitalize="none"
                spellCheck={false}
                required
                autoFocus
                value={code}
                onChange={(e) => setCode(e.target.value)}
              />
            )}

            {error && (
              <p className={styles.error} role="alert">
                {error}
              </p>
            )}

            <Button type="submit" disabled={pending}>
              {pending ? 'Checking...' : step === 'password' ? 'Log in' : 'Verify'}
            </Button>

            {step === 'code' && (
              <button type="button" className={styles.back} onClick={startOver}>
                Use a different account
              </button>
            )}
          </form>
        </Panel>
      </div>
    </main>
  )
}
