import { Link } from 'react-router'
import { PixelMark } from '../components/PixelMark'

export default function Landing() {
  return (
    <section className="mx-auto max-w-7xl px-4 pt-20 sm:px-6">
      <PixelMark size={56} />
      <p className="eyebrow mt-8">Security checks for Gno.land realms</p>
      <h1 className="mt-4 font-pixel text-5xl tracking-tight sm:text-7xl">No exploit, no claim.</h1>
      <Link to="/explore" className="mt-10 inline-block rounded-md bg-brass-400 px-5 py-3 font-medium text-ink-950">Explore Passports</Link>
    </section>
  )
}
