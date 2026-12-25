import { Link, type LinkProps } from 'react-router'
import { cx } from '../../lib/cx'
import styles from './Button.module.css'

type LinkButtonProps = LinkProps & {
  variant?: 'primary' | 'ghost' | 'danger'
}

/**
 * A link that looks like a Button. Use it when clicking goes to another
 * page: screen readers announce it as a link, and it can open in a new tab.
 */
export function LinkButton({ variant = 'primary', className, ...rest }: LinkButtonProps) {
  return <Link className={cx(styles.button, styles[variant], className)} {...rest} />
}
