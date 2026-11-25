import { lazy, Suspense, type ComponentType } from 'react'
import { createBrowserRouter } from 'react-router'
import { Layout } from './components/Layout'
import { Loading } from './components/ui'
import Landing from './pages/Landing'
import NotFound from './pages/NotFound'

// Landing ships in the main bundle; every other page loads on demand.
function page(load: () => Promise<{ default: ComponentType }>) {
  const C = lazy(load)
  return (
    <Suspense fallback={<div className="mx-auto max-w-5xl px-6"><Loading label="Loading…" /></div>}>
      <C />
    </Suspense>
  )
}

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { path: '/', element: <Landing /> },
      { path: '/explore', element: page(() => import('./pages/Explore')) },
      { path: '/p/*', element: page(() => import('./pages/Passport')) },
      { path: '/request', element: page(() => import('./pages/Request')) },
      { path: '/request/:id', element: page(() => import('./pages/Request')) },
      { path: '/wanted', element: page(() => import('./pages/Wanted')) },
      { path: '/wanted/:rule', element: page(() => import('./pages/Wanted')) },
      { path: '/grounds', element: page(() => import('./pages/Grounds')) },
      { path: '/grounds/:target', element: page(() => import('./pages/Grounds')) },
      { path: '/census', element: page(() => import('./pages/Census')) },
      { path: '/integrate', element: page(() => import('./pages/Integrate')) },
      { path: '/methodology', element: page(() => import('./pages/Methodology')) },
      { path: '/about', element: page(() => import('./pages/About')) },
      { path: '*', element: <NotFound /> },
    ],
  },
])
