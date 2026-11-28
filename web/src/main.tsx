import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { config } from './config'
import { App } from './router'
import snapshot from './snapshot/data.json'
import './index.css'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: 30_000, retry: 1, refetchOnWindowFocus: false },
  },
})

// Seed the cache with the build-time snapshot (scripts/snapshot.ts) so pages
// paint from it at once. The seeded entries count as fresh for the first
// paint only: once the page has loaded and the browser is idle, they are all
// invalidated, so the visible ones refetch from the chain and every other one
// refetches when a page first uses it. This keeps the live refresh off the
// critical path on slow phones.
if (snapshot.registry === config.registry) {
  const now = Date.now()
  for (const [key, data] of snapshot.entries) queryClient.setQueryData(key as unknown[], data, { updatedAt: now })
  const refresh = () => {
    const idle = window.requestIdleCallback ?? ((f: () => void) => setTimeout(f, 1))
    setTimeout(() => idle(() => void queryClient.invalidateQueries(), { timeout: 2000 }), 1500)
  }
  if (document.readyState === 'complete') refresh()
  else window.addEventListener('load', refresh, { once: true })
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>
  </StrictMode>,
)
