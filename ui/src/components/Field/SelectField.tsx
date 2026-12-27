import { useId, type SelectHTMLAttributes } from 'react'
import { cx } from '../../lib/cx'
import styles from './Field.module.css'

type SelectFieldProps = SelectHTMLAttributes<HTMLSelectElement> & {
  label: string
  hint?: string
  options: string[]
  /** A first choice with the value '', such as "All actions". */
  placeholder?: string
}

/** A labelled dropdown that looks like Field. Shares Field's styles. */
export function SelectField({ label, hint, options, placeholder, ...rest }: SelectFieldProps) {
  const id = useId()
  const hintId = `${id}-hint`

  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <div className={styles.frame}>
        <select
          id={id}
          className={cx(styles.input, styles.select)}
          aria-describedby={hint ? hintId : undefined}
          {...rest}
        >
          {placeholder !== undefined && <option value="">{placeholder}</option>}
          {options.map((option) => (
            <option key={option} value={option}>
              {option}
            </option>
          ))}
        </select>
      </div>
      {hint && (
        <span id={hintId} className={styles.hint}>
          {hint}
        </span>
      )}
    </div>
  )
}
