// Short-form relative time string used by mail/inbox/notification lists.
// "just now", "5m", "3h", "2d", then the locale-formatted date beyond a week.
export function formatRelativeTimeShort(input: string | number | Date | null | undefined): string {
  if (!input) return ''
  const then = new Date(input).getTime()
  if (isNaN(then)) return ''
  const diff = Date.now() - then
  const m = Math.floor(diff / 60000)
  if (m < 1) return 'just now'
  if (m < 60) return `${m}m`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h}h`
  const d = Math.floor(h / 24)
  if (d < 7) return `${d}d`
  return new Date(then).toLocaleDateString()
}
