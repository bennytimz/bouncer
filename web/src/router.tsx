import { lazy, Suspense, type ComponentType } from 'react'
import { Route, Switch } from 'wouter'
import { Layout } from './components/Layout'
import { Loading } from './components/ui'
import Landing from './pages/Landing'
import NotFound from './pages/NotFound'

// Landing ships in the main bundle; every other page loads on demand.
function page(load: () => Promise<{ default: ComponentType }>) {
  const C = lazy(load)
  return function Page() {
    return (
      <Suspense
        fallback={
          <div className="mx-auto max-w-5xl px-6">
            <Loading label="Loading…" />
          </div>
        }
      >
        <C />
      </Suspense>
    )
  }
}

const Explore = page(() => import('./pages/Explore'))
const Passport = page(() => import('./pages/Passport'))
const Request = page(() => import('./pages/Request'))
const Wanted = page(() => import('./pages/Wanted'))
const Grounds = page(() => import('./pages/Grounds'))
const Census = page(() => import('./pages/Census'))
const Integrate = page(() => import('./pages/Integrate'))
const Methodology = page(() => import('./pages/Methodology'))
const About = page(() => import('./pages/About'))

export function App() {
  return (
    <Layout>
      <Switch>
        <Route path="/" component={Landing} />
        <Route path="/explore" component={Explore} />
        <Route path="/p/*" component={Passport} />
        <Route path="/request" component={Request} />
        <Route path="/request/:id" component={Request} />
        <Route path="/wanted" component={Wanted} />
        <Route path="/wanted/:rule" component={Wanted} />
        <Route path="/grounds" component={Grounds} />
        <Route path="/grounds/:target" component={Grounds} />
        <Route path="/census" component={Census} />
        <Route path="/integrate" component={Integrate} />
        <Route path="/methodology" component={Methodology} />
        <Route path="/about" component={About} />
        <Route component={NotFound} />
      </Switch>
    </Layout>
  )
}
