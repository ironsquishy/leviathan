/** "2026-12-24T18:03:00Z" → "Dec 24, 2026, 10:03 AM" in the viewer's time zone. */
export function formatDateTime(iso: string) {
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}
