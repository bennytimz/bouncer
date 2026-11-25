import { Page } from '../components/Layout'
import { PageHeader } from '../components/ui'

export default function Request() {
  return (
    <Page>
      <PageHeader eyebrow="Request a scan" title="Ask Bouncer to check a realm">
        Submit a package path; the scanner bot scans it, tries to prove what it finds, and posts the result on-chain.
      </PageHeader>
    </Page>
  )
}
