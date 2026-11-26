import { useEffect, useRef, useState } from 'react'
import { CopyButton } from './ui'

// Gno code, highlighted with Shiki's Go grammar (Gno is Go syntax) and a
// theme in the site palette. Shiki loads on first use, so pages without
// code never pay for it.

type Highlighter = { codeToHtml: (code: string, opts: { lang: string; theme: string }) => string }
let highlighter: Promise<Highlighter> | null = null

const theme = {
  name: 'bouncer',
  type: 'dark' as const,
  colors: { 'editor.background': '#00000000', 'editor.foreground': '#ede7d9' },
  tokenColors: [
    { scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#958e7c', fontStyle: 'italic' } },
    { scope: ['keyword', 'storage', 'storage.type', 'keyword.control', 'keyword.operator.new'], settings: { foreground: '#d9b262' } },
    { scope: ['string', 'string.quoted', 'constant.character.escape'], settings: { foreground: '#c8d6a0' } },
    { scope: ['constant.numeric', 'constant.language'], settings: { foreground: '#e0a878' } },
    { scope: ['entity.name.function', 'support.function'], settings: { foreground: '#f0e2bf' } },
    { scope: ['entity.name.type', 'support.type', 'storage.type.numeric', 'storage.type.string', 'storage.type.boolean'], settings: { foreground: '#9fc0c9' } },
    { scope: ['entity.name.package', 'entity.name.import'], settings: { foreground: '#a39c8b' } },
    { scope: ['keyword.operator', 'punctuation'], settings: { foreground: '#a39c8b' } },
  ],
}

async function getHighlighter(): Promise<Highlighter> {
  highlighter ??= (async () => {
    const [{ createHighlighterCore }, { createJavaScriptRegexEngine }, go] = await Promise.all([
      import('shiki/core'),
      import('shiki/engine/javascript'),
      import('shiki/langs/go.mjs'),
    ])
    return createHighlighterCore({ themes: [theme], langs: [go.default], engine: createJavaScriptRegexEngine() }) as Promise<Highlighter>
  })()
  return highlighter
}

export function Code({
  code,
  lang = 'go',
  title,
  copy = true,
  highlightLines = [],
  className = '',
}: {
  code: string
  lang?: 'go' | 'text'
  title?: string
  copy?: boolean
  highlightLines?: number[]
  className?: string
}) {
  const [html, setHtml] = useState<string | null>(null)
  const ref = useRef<HTMLElement>(null)
  // Highlight only once the block is near the screen, and when the main
  // thread is idle: plain text shows first, colour arrives a moment later.
  useEffect(() => {
    if (lang !== 'go' || !ref.current) return
    let live = true
    const run = () =>
      getHighlighter()
        .then((h) => live && setHtml(h.codeToHtml(code, { lang: 'go', theme: 'bouncer' })))
        .catch(() => {})
    const io = new IntersectionObserver(
      ([e]) => {
        if (!e.isIntersecting) return
        io.disconnect()
        if ('requestIdleCallback' in window) requestIdleCallback(run, { timeout: 1500 })
        else setTimeout(run, 200)
      },
      { rootMargin: '200px' },
    )
    io.observe(ref.current)
    return () => {
      live = false
      io.disconnect()
    }
  }, [code, lang])

  const hl = new Set(highlightLines)
  return (
    <figure ref={ref} className={`card min-w-0 max-w-full overflow-hidden ${className}`}>
      {(title || copy) && (
        <figcaption className="flex items-center justify-between gap-3 border-b border-ink-700 px-4 py-2">
          <span className="truncate font-mono text-xs text-fg-muted">{title}</span>
          {copy && <CopyButton text={code} />}
        </figcaption>
      )}
      <div className={`code-body overflow-x-auto py-3 text-[13px] leading-6 ${hl.size ? 'has-hl' : ''}`} data-hl={[...hl].join(',')}>
        {html ? (
          <div className="[&_pre]:!bg-transparent [&_pre]:px-4" dangerouslySetInnerHTML={{ __html: markLines(html, hl) }} />
        ) : (
          <pre className="px-4 text-fg">{code}</pre>
        )}
      </div>
    </figure>
  )
}

// markLines adds a class to the 1-based lines to highlight. Shiki emits one
// <span class="line"> per line.
function markLines(html: string, hl: Set<number>): string {
  if (!hl.size) return html
  let n = 0
  return html.replace(/<span class="line">/g, () => {
    n++
    return hl.has(n) ? '<span class="line hl">' : '<span class="line">'
  })
}
