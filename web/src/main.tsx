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

// Seed the cache with the build-time snapshot (scripts/snapshot.ts), dated
// when it was taken, so it is already stale: pages paint from it at once and
// every query refetches from the chain on mount.
if (snapshot.registry === config.registry) {
  for (const [key, data] of snapshot.entries) queryClient.setQueryData(key as unknown[], data, { updatedAt: snapshot.at })
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>
  </StrictMode>,
)
