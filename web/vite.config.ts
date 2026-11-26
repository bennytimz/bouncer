import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, type Plugin } from 'vite'

// Preload the fonts the first screen uses, so text doesn't reflow (and push
// the page down) when they arrive.
const FIRST_SCREEN_FONTS = [/DepartureMono-Regular/, /ibm-plex-sans-latin-400-normal/, /ibm-plex-sans-latin-500-normal/, /jetbrains-mono-latin-400-normal/]
function preloadFonts(): Plugin {
  return {
    name: 'preload-fonts',
    apply: 'build',
    transformIndexHtml: {
      order: 'post',
      handler(_html, ctx) {
        const files = Object.keys(ctx.bundle ?? {}).filter((f) => f.endsWith('.woff2') && FIRST_SCREEN_FONTS.some((r) => r.test(f)))
        return files.map((f) => ({ tag: 'link', attrs: { rel: 'preload', href: '/' + f, as: 'font', type: 'font/woff2', crossorigin: '' }, injectTo: 'head' as const }))
      },
    },
  }
}

// React's API on Preact (preact/compat): the same components, a much
// smaller runtime to parse and run on phones.
export default defineConfig({
  plugins: [react(), tailwindcss(), preloadFonts()],
  resolve: {
    alias: {
      react: 'preact/compat',
      'react-dom/client': 'preact/compat/client',
      'react-dom': 'preact/compat',
      'react/jsx-runtime': 'preact/jsx-runtime',
      'react/jsx-dev-runtime': 'preact/jsx-dev-runtime',
    },
  },
  build: {
    sourcemap: false, // the deploy carries the built app only
    target: 'es2022',
  },
})
