/**
 * cx joins class names, skipping any that are false, null or undefined.
 *
 *   cx('btn', isActive && 'active') // "btn active" or "btn"
 *
 * Pure TypeScript with no DOM, so it can live in the shared lib/ folder.
 */
export function cx(...names: Array<string | false | null | undefined>): string {
  return names.filter(Boolean).join(' ')
}
