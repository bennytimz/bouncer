import { Link } from 'react-router'
import { Page } from '../components/Layout'
import { PixelMark } from '../components/PixelMark'

export default function NotFound() {
  return (
    <Page>
      <div className="flex flex-col items-start gap-6 py-16">
        <PixelMark size={64} />
        <p className="eyebrow">404</p>
        <h1 className="text-3xl font-semibold">Not on the list.</h1>
        <p className="text-fg-muted">The bouncer has never heard of this page.</p>
        <div className="flex gap-3">
          <Link to="/" className="rounded-md bg-brass-400 px-4 py-2 font-medium text-ink-950">Home</Link>
          <Link to="/explore" className="rounded-md border border-ink-600 px-4 py-2 text-fg">Explore Passports</Link>
        </div>
      </div>
    </Page>
  )
}
