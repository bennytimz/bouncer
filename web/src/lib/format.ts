// Plain string formatting: the first Intl call loads locale data, which costs
// a noticeable slice of main-thread time on a slow phone.
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sept', 'Oct', 'Nov', 'Dec']

// "27 Nov 2026", in UTC (the same text as en-GB's day/month-short/year).
export function fmtDate(unix: number): string {
  const d = new Date(unix * 1000)
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`
}

// 1462142 → "1,462,142" (en-US grouping; integers only, fractions kept as given).
export function fmtInt(n: number): string {
  const [i, f] = String(n).split('.')
  const g = i.replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  return f === undefined ? g : `${g}.${f}`
}
