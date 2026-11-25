// The Bouncer mark: a 16×16 pixel doorman, arms crossed. One grid, drawn
// as merged runs of rects so it stays crisp at any size.
const GRID = [
  '................',
  '.....BBBBBB.....',
  '....BBBBBBBB....',
  '.....FFFFFF.....',
  '.....FkFFkF.....',
  '.....FFFFFF.....',
  '......FFFF......',
  '...DDDDDDDDDD...',
  '..DDDDDDDDDDDD..',
  '..DDBBBBBBBBDD..',
  '..DDBBBBBBBBDD..',
  '..DDDDDDDDDDDD..',
  '...DDDDDDDDDD...',
  '...DDD....DDD...',
  '...DDD....DDD...',
  '...SSS....SSS...',
]

export const MARK_COLORS: Record<string, string> = {
  B: '#d9b262',
  F: '#ede7d9',
  k: '#0e0d0b',
  D: '#403a2d',
  S: '#6b6353',
}

export function markRects(): { x: number; y: number; w: number; c: string }[] {
  const out: { x: number; y: number; w: number; c: string }[] = []
  GRID.forEach((row, y) => {
    let x = 0
    while (x < row.length) {
      const ch = row[x]
      let w = 1
      while (row[x + w] === ch) w++
      if (ch !== '.') out.push({ x, y, w, c: MARK_COLORS[ch] })
      x += w
    }
  })
  return out
}

export function PixelMark({ size = 32, className = '', title }: { size?: number; className?: string; title?: string }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 16 16"
      shapeRendering="crispEdges"
      className={className}
      role={title ? 'img' : undefined}
      aria-hidden={title ? undefined : true}
      aria-label={title}
    >
      {markRects().map((r, i) => (
        <rect key={i} x={r.x} y={r.y} width={r.w} height={1} fill={r.c} />
      ))}
    </svg>
  )
}
