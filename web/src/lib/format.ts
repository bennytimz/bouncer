// One shared formatter: building an Intl formatter per call is slow.
const DATE = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })

export function fmtDate(unix: number): string {
  return DATE.format(unix * 1000)
}
