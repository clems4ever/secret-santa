// Event dates are calendar days ("YYYY-MM-DD") with no time zone: they are
// always interpreted in the viewer's local time so they never shift a day.

export function parseDay(day: string): Date {
  const [y = 0, m = 1, d = 1] = day.split('-').map(Number)
  return new Date(y, m - 1, d)
}

const pad = (n: number) => String(n).padStart(2, '0')

export function toDayString(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

function capitalize(s: string): string {
  return s.charAt(0).toLocaleUpperCase() + s.slice(1)
}

/** e.g. "Saturday, December 19, 2026" / "Samedi 19 décembre 2026". */
export function formatDayLong(day: string, locale: string): string {
  return capitalize(
    new Intl.DateTimeFormat(locale, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }).format(parseDay(day)),
  )
}

/** e.g. "Sat, Dec 19" (year added when it isn't the current one). */
export function formatDayShort(day: string, locale: string, now = new Date()): string {
  const date = parseDay(day)
  return capitalize(
    new Intl.DateTimeFormat(locale, {
      weekday: 'short',
      day: 'numeric',
      month: 'short',
      year: date.getFullYear() === now.getFullYear() ? undefined : 'numeric',
    }).format(date),
  )
}

/** Whole days from today to the given day (negative when past). */
export function daysUntil(day: string, now = new Date()): number {
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  return Math.round((parseDay(day).getTime() - today.getTime()) / 86_400_000)
}

/** e.g. "Today", "Tomorrow", "In 19 days", "3 days ago" / "Dans 19 jours". */
export function formatRelativeDay(day: string, locale: string, now = new Date()): string {
  return capitalize(new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }).format(daysUntil(day, now), 'day'))
}
