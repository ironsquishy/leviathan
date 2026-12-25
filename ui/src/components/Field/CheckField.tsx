import { useId, type InputHTMLAttributes, type ReactNode } from 'react'
import styles from './Field.module.css'

type CheckFieldProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> & {
  label: string
  /** Can hold a link, e.g. to the EULA. */
  hint?: ReactNode
}

/** A checkbox with its label beside it. The whole row is clickable. */
export function CheckField({ label, hint, ...rest }: CheckFieldProps) {
  const id = useId()
  const hintId = `${id}-hint`

  return (
    <label className={styles.check}>
      <input
        type="checkbox"
        className={styles.box}
        aria-describedby={hint ? hintId : undefined}
        {...rest}
      />
      <span className={styles.checkLabel}>{label}</span>
      {hint && (
        <span id={hintId} className={styles.hint}>
          {hint}
        </span>
      )}
    </label>
  )
}
