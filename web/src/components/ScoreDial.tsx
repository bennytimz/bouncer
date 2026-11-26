import { useEffect, useState } from 'react'
import { VERDICT_TEXT, type Verdict } from '../lib/score'
import { VERDICT_HEX } from './ui'

// A 270° arc: the score fills it in the verdict's colour (the verdict, not
// the grade, sets the colour: a B can be red). The grade sits beside it.
export function ScoreDial({ score, grade, verdict, size = 168 }: { score: number; grade: string; verdict: Verdict; size?: number }) {
  const [shown, setShown] = useState(0)
  useEffect(() => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (reduce) {
      setShown(score)
      return
    }
    let raf = 0
    const t0 = performance.now()
    const tick = (t: number) => {
      const p = Math.min((t - t0) / 900, 1)
      const e = 1 - Math.pow(1 - p, 4)
      setShown(Math.round(score * e))
      if (p < 1) raf = requestAnimationFrame(tick)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [score])

  const r = 70
  const c = 2 * Math.PI * r
  const arc = c * 0.75
  const filled = (arc * shown) / 100
  const color = VERDICT_HEX[verdict]
  return (
    <div className="flex items-center gap-5" role="img" aria-label={`Score ${score} out of 100, grade ${grade}, ${VERDICT_TEXT[verdict]}`}>
      <svg width={size} height={size} viewBox="0 0 168 168" aria-hidden className="shrink-0">
        <g transform="rotate(135 84 84)">
          <circle cx="84" cy="84" r={r} fill="none" stroke="#2f2a20" strokeWidth="10" strokeDasharray={`${arc} ${c}`} strokeLinecap="round" />
          <circle
            cx="84"
            cy="84"
            r={r}
            fill="none"
            stroke={color}
            strokeWidth="10"
            strokeDasharray={`${filled} ${c}`}
            strokeLinecap="round"
            style={{ filter: `drop-shadow(0 0 6px ${color}55)` }}
          />
        </g>
        <text x="84" y="90" textAnchor="middle" fill="#ede7d9" fontFamily="Departure Mono, monospace" fontSize="44">
          {shown}
        </text>
        <text x="84" y="116" textAnchor="middle" fill="#958e7c" fontFamily="JetBrains Mono, monospace" fontSize="11">
          / 100
        </text>
      </svg>
      <div>
        <div className="font-pixel text-xs uppercase tracking-widest text-fg-faint">Grade</div>
        <div className="font-pixel text-6xl leading-none text-fg">{grade}</div>
      </div>
    </div>
  )
}
