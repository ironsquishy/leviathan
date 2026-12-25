import { useId, type InputHTMLAttributes } from 'react'
import styles from './Field.module.css'

type FieldProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string
  /** Small help text under the input. */
  hint?: string
}

/**
 * Field is a labelled text input. useId() gives each one a unique id, so
 * clicking the label focuses the input and screen readers announce it.
 */
export function Field({ label, hint, ...rest }: FieldProps) {
  const id = useId()
  const hintId = `${id}-hint`

  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <div className={styles.frame}>
        <input
          id={id}
          className={styles.input}
          aria-describedby={hint ? hintId : undefined}
          {...rest}
        />
      </div>
      {hint && (
        <span id={hintId} className={styles.hint}>
          {hint}
        </span>
      )}
    </div>
  )
}
