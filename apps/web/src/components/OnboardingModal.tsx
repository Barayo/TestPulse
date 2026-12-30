import { useState, type ReactNode } from 'react'
import { useLocation } from 'react-router'
import { useTranslation } from 'react-i18next'
import type { ParseKeys } from 'i18next'
import {
  FolderIcon,
  LayersIcon,
  CirclePlayIcon,
  PackageIcon,
  BotIcon,
  UploadIcon,
  ShieldCheckIcon,
  KeyRoundIcon,
} from 'lucide-react'
import { useAuth } from '@/lib/useAuth'
import { api } from '@/lib/api'
import { Dialog, DialogContent, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { HealthRing, StatusPill } from '@/components/HealthBar'
import { PanelShell } from '@/components/ProjectLandingPanels'
import { RunStatusBreakdown } from '@/components/RunStatusBreakdown'
import { JiraLinkBadge } from '@/components/JiraLinkBadge'

// Each step's illustration is a schematic built from this app's own real
// component shapes and design tokens, at reduced fidelity — not a
// screenshot (add-onboarding-guide design.md D6). Reused directly where a
// component is already a pure, exported, presentational piece (HealthRing,
// StatusPill, PanelShell, RunStatusBreakdown, JiraLinkBadge); recreated as
// small static markup using the same real tokens where the real shape
// (FolderRow, ReleaseCard, RequirementCard, ProviderRow, a run checklist
// row, a team/user row, a permission grid) lives as a page-internal,
// non-exported component not meant to be imported elsewhere.

function WelcomeArt() {
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        <HealthRing rate={82} />
        <StatusPill rate={82} />
      </div>
      <div className="grid grid-cols-3 gap-2 text-[11px]">
        <PanelShell
          icon={<FolderIcon className="size-3.5" aria-hidden="true" />}
          title="Library"
          seeAllLabel=""
          seeAllAriaLabel=""
          onSeeAll={() => {}}
          isEmpty={false}
          emptyLabel=""
        >
          <li className="flex justify-between px-2 py-1.5">
            <span>Authentication</span>
            <span className="text-muted-foreground">13</span>
          </li>
          <li className="flex justify-between px-2 py-1.5">
            <span>Checkout</span>
            <span className="text-muted-foreground">7</span>
          </li>
        </PanelShell>
        <PanelShell
          icon={<LayersIcon className="size-3.5" aria-hidden="true" />}
          title="Suites"
          seeAllLabel=""
          seeAllAriaLabel=""
          onSeeAll={() => {}}
          isEmpty={false}
          emptyLabel=""
        >
          <li className="flex justify-between px-2 py-1.5">
            <span>Smoke</span>
            <span className="text-muted-foreground">4</span>
          </li>
          <li className="flex justify-between px-2 py-1.5">
            <span>Regression</span>
            <span className="text-muted-foreground">75%</span>
          </li>
        </PanelShell>
        <PanelShell
          icon={<CirclePlayIcon className="size-3.5" aria-hidden="true" />}
          title="Recent runs"
          seeAllLabel=""
          seeAllAriaLabel=""
          onSeeAll={() => {}}
          isEmpty={false}
          emptyLabel=""
        >
          <li className="flex justify-between px-2 py-1.5">
            <span>Release 1.2</span>
            <span className="text-muted-foreground">90%</span>
          </li>
          <li className="flex justify-between px-2 py-1.5">
            <span>Nightly</span>
            <span className="text-muted-foreground">60%</span>
          </li>
        </PanelShell>
      </div>
    </div>
  )
}

function LibraryArt() {
  return (
    <div className="flex gap-2 overflow-hidden rounded-lg bg-muted/60 text-[11px]">
      <ul className="w-1/3 space-y-0.5 bg-muted/30 p-2">
        {[
          ['Authentication', 12],
          ['Checkout', 7],
          ['Settings', 6],
        ].map(([name, count]) => (
          <li key={name as string} className="flex justify-between px-1 py-1">
            <span>{name}</span>
            <span className="text-muted-foreground">{count}</span>
          </li>
        ))}
      </ul>
      <div className="flex-1 space-y-1.5 p-2">
        <div className="flex items-center justify-between px-2 py-1.5">
          <span className="font-medium">Authentication</span>
          <span className="rounded-full bg-destructive/10 px-1.5 py-0.5 text-[10px] text-destructive">1 critical</span>
        </div>
        <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
          <span className="block h-full w-1/12 bg-primary" />
        </div>
      </div>
    </div>
  )
}

function ImportArt() {
  return (
    <div className="space-y-2 text-[11px]">
      <div className="flex items-center gap-2 rounded-md bg-muted px-2 py-1.5">
        <UploadIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span>cases.csv</span>
      </div>
      <div className="flex items-center gap-2 rounded-md bg-muted px-2 py-1.5">
        <UploadIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span>pytest-results.xml</span>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <div className="rounded-md bg-muted p-2 text-center">
          <div className="text-base font-bold">4</div>
          <div className="text-muted-foreground">Folders</div>
        </div>
        <div className="rounded-md bg-muted p-2 text-center">
          <div className="text-base font-bold">38</div>
          <div className="text-muted-foreground">Cases</div>
        </div>
      </div>
    </div>
  )
}

function RunTrackArt() {
  return (
    <div className="space-y-2">
      <ul className="space-y-1 text-[11px]">
        <li className="flex items-center justify-between rounded-md bg-muted px-2 py-1.5">
          <span>Login with valid credentials</span>
          <span className="rounded-full bg-primary/10 px-1.5 py-0.5 text-[10px] text-primary">pass</span>
        </li>
        <li className="flex items-center justify-between rounded-md bg-muted px-2 py-1.5">
          <span>Reject expired session token</span>
          <span className="rounded-full bg-destructive/10 px-1.5 py-0.5 text-[10px] text-destructive">failed</span>
        </li>
      </ul>
      <RunStatusBreakdown total={10} counts={{ pass: 9, failed: 1 }} />
    </div>
  )
}

function ReleaseArt() {
  return (
    <div className="space-y-2 text-[11px]">
      {[
        { name: 'Release 1.2', status: 'Active', rate: 90 },
        { name: 'Release 1.3', status: 'In progress', rate: 40 },
      ].map((r) => (
        <div key={r.name} className="rounded-md bg-muted/60 p-2">
          <div className="flex items-center justify-between">
            <span className="flex items-center gap-1 font-medium">
              <PackageIcon className="size-3.5 text-muted-foreground" aria-hidden="true" />
              {r.name}
            </span>
            <span className="text-muted-foreground">{r.status}</span>
          </div>
          <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-muted">
            <span className="block h-full bg-primary" style={{ width: `${r.rate}%` }} />
          </div>
        </div>
      ))}
    </div>
  )
}

function RequirementsArt() {
  return (
    <div className="space-y-2 rounded-md bg-muted/60 p-2 text-[11px]">
      <div className="flex items-center justify-between font-medium">
        <span>Checkout applies tax</span>
        <span className="text-muted-foreground">REQ-12</span>
      </div>
      <div className="space-y-1 text-muted-foreground">
        <div>Checkout applies tax correctly</div>
        <div>Checkout applies tax on refund</div>
      </div>
      <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
        <span className="block h-full w-1/2 bg-primary" />
      </div>
    </div>
  )
}

function FlakyArt() {
  return (
    <div className="space-y-1.5 text-[11px]">
      <span className="inline-block rounded-full bg-destructive/10 px-2 py-0.5 text-[10px] font-semibold text-destructive">
        3 flaky
      </span>
      {[
        ['Reset password via email link', '38%'],
        ['Checkout retries on timeout', '52%'],
      ].map(([name, rate]) => (
        <div key={name} className="flex items-center justify-between rounded-md bg-muted px-2 py-1.5">
          <span>{name}</span>
          <span className="font-semibold text-destructive">{rate}</span>
        </div>
      ))}
    </div>
  )
}

function JiraArt() {
  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between rounded-md bg-muted/60 px-2 py-1.5 text-[11px]">
        <span>Checkout applies tax correctly</span>
        <JiraLinkBadge
          jiraIssueKey="PROJ-482"
          jiraIssueStatus="In Progress"
          jiraLastSyncedAt={new Date().toISOString()}
          jiraBaseUrl="https://acme.atlassian.net"
          canEdit={false}
          onSave={() => {}}
          variant="row"
        />
      </div>
      <div className="flex items-center justify-between rounded-md bg-muted/60 px-2 py-1.5 text-[11px]">
        <span>Reject expired session token</span>
        <JiraLinkBadge
          jiraIssueKey="PROJ-317"
          jiraIssueStatus="Done"
          jiraLastSyncedAt={new Date().toISOString()}
          jiraBaseUrl="https://acme.atlassian.net"
          canEdit={false}
          onSave={() => {}}
          variant="row"
        />
      </div>
      <div className="flex items-center justify-between rounded-md bg-muted/60 px-2 py-1.5 text-[11px]">
        <span>Checkout session expires gracefully</span>
        <JiraLinkBadge
          jiraIssueKey="PROJ-290"
          jiraIssueStatus="To Do"
          jiraLastSyncedAt={new Date().toISOString()}
          jiraBaseUrl="https://acme.atlassian.net"
          canEdit={false}
          onSave={() => {}}
          variant="row"
        />
      </div>
    </div>
  )
}

function AgentsArt() {
  return (
    <div className="space-y-1.5 text-[11px]">
      <div className="rounded-md bg-muted px-2 py-1.5 font-mono text-[10px] text-muted-foreground">
        "Claude, create a test suite from requirements.md"
      </div>
      <div className="flex items-center gap-2 rounded-md bg-muted px-2 py-1.5">
        <BotIcon className="size-3.5 shrink-0 text-primary" aria-hidden="true" />
        <span className="flex-1">
          <span className="font-medium">release-bot</span> created Test Suite · Checkout regression
        </span>
      </div>
      <span className="inline-block rounded-full bg-muted px-2 py-0.5 text-[10px] text-muted-foreground">
        Contributor · Checkout project
      </span>
    </div>
  )
}

function TeamArt() {
  return (
    <div className="space-y-1.5 text-[11px]">
      <div className="flex items-center gap-2 rounded-md bg-muted px-2 py-1.5">
        <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-primary/10 text-[9px] font-bold text-primary">
          QA
        </span>
        <span className="flex-1 font-medium">QA Team</span>
        <span className="text-muted-foreground">6 members</span>
      </div>
      {[
        ['jordan@acme.io', 'Tenant Admin'],
        ['mika@acme.io', null],
      ].map(([email, badge]) => (
        <div key={email} className="flex items-center gap-2 rounded-md bg-muted/60 px-2 py-1.5">
          <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-muted text-[9px] font-bold">
            {email![0]!.toUpperCase()}
          </span>
          <span className="flex-1">{email}</span>
          {badge && (
            <span className="rounded-full bg-primary/10 px-1.5 py-0.5 text-[10px] text-primary">{badge}</span>
          )}
        </div>
      ))}
    </div>
  )
}

function RolesArt() {
  return (
    <div className="space-y-2 text-[11px]">
      <span className="inline-block rounded-full bg-muted px-2 py-0.5 text-[10px] font-semibold">Contributor</span>
      <div className="grid grid-cols-2 gap-2">
        <div className="rounded-md bg-muted p-2">
          <div className="font-medium">Cases</div>
          <div className="mt-1 space-y-0.5 text-muted-foreground">
            <div>✓ Create</div>
            <div>✓ Edit</div>
          </div>
        </div>
        <div className="rounded-md bg-muted p-2">
          <div className="font-medium">Runs</div>
          <div className="mt-1 space-y-0.5 text-muted-foreground">
            <div>✓ Create</div>
            <div className="opacity-40">Delete</div>
          </div>
        </div>
      </div>
    </div>
  )
}

function SSOArt() {
  return (
    <div className="space-y-2 text-[11px]">
      <div className="flex items-center justify-between rounded-md bg-muted px-2 py-1.5">
        <span className="flex items-center gap-1.5">
          <ShieldCheckIcon className="size-3.5 text-muted-foreground" aria-hidden="true" />
          Google
        </span>
        <span className="h-3.5 w-6 rounded-full bg-primary" aria-hidden="true" />
      </div>
      <div className="flex items-center justify-between rounded-md bg-muted/60 px-2 py-1.5">
        <span className="flex items-center gap-1.5">
          <KeyRoundIcon className="size-3.5 text-muted-foreground" aria-hidden="true" />
          Custom OIDC
        </span>
        <span className="h-3.5 w-6 rounded-full bg-muted" aria-hidden="true" />
      </div>
      <div className="flex justify-between rounded-md bg-muted px-2 py-1.5 text-muted-foreground">
        <span>Jira site: acme.atlassian.net</span>
        <span>MCP server: enabled</span>
      </div>
    </div>
  )
}

type OnboardingStep = { id: string; titleKey: ParseKeys; bodyKey: ParseKeys; art: ReactNode }

const BASE_STEPS: OnboardingStep[] = [
  { id: 'welcome', titleKey: 'OnboardingModal.welcomeTitle', bodyKey: 'OnboardingModal.welcomeBody', art: <WelcomeArt /> },
  { id: 'library', titleKey: 'OnboardingModal.libraryTitle', bodyKey: 'OnboardingModal.libraryBody', art: <LibraryArt /> },
  { id: 'import', titleKey: 'OnboardingModal.importTitle', bodyKey: 'OnboardingModal.importBody', art: <ImportArt /> },
  { id: 'runTrack', titleKey: 'OnboardingModal.runTrackTitle', bodyKey: 'OnboardingModal.runTrackBody', art: <RunTrackArt /> },
  { id: 'release', titleKey: 'OnboardingModal.releaseTitle', bodyKey: 'OnboardingModal.releaseBody', art: <ReleaseArt /> },
  {
    id: 'requirements',
    titleKey: 'OnboardingModal.requirementsTitle',
    bodyKey: 'OnboardingModal.requirementsBody',
    art: <RequirementsArt />,
  },
  { id: 'flaky', titleKey: 'OnboardingModal.flakyTitle', bodyKey: 'OnboardingModal.flakyBody', art: <FlakyArt /> },
  { id: 'jira', titleKey: 'OnboardingModal.jiraTitle', bodyKey: 'OnboardingModal.jiraBody', art: <JiraArt /> },
  { id: 'agents', titleKey: 'OnboardingModal.agentsTitle', bodyKey: 'OnboardingModal.agentsBody', art: <AgentsArt /> },
]

const ADMIN_ONLY_STEPS: OnboardingStep[] = [
  { id: 'team', titleKey: 'OnboardingModal.teamTitle', bodyKey: 'OnboardingModal.teamBody', art: <TeamArt /> },
  { id: 'roles', titleKey: 'OnboardingModal.rolesTitle', bodyKey: 'OnboardingModal.rolesBody', art: <RolesArt /> },
  { id: 'sso', titleKey: 'OnboardingModal.ssoTitle', bodyKey: 'OnboardingModal.ssoBody', art: <SSOArt /> },
]

// First-run onboarding modal (add-onboarding-guide) — a skippable Dialog
// sequence shown exactly once per account, auto-selected by role from
// AuthUser.isTenantAdmin (already available at mount, no new fetch). Skip
// and completing the final step both call the same dismiss endpoint and
// end the sequence identically (design.md Non-Goals — no distinction
// consumed downstream). Non-dismissable via Escape/outside-click, same as
// SessionExpiredModal's reasoning: Skip is the one explicit way out, so a
// second, implicit exit path isn't offered alongside it.
export function OnboardingModal() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const location = useLocation()
  const [dismissedLocally, setDismissedLocally] = useState(false)
  const [stepIndex, setStepIndex] = useState(0)

  const suppressedRoute = location.pathname === '/setup' || location.pathname === '/login'
  const steps = user?.isTenantAdmin ? [...BASE_STEPS, ...ADMIN_ONLY_STEPS] : BASE_STEPS
  const open = !suppressedRoute && !!user && !user.onboardingDismissedAt && !dismissedLocally

  function dismiss() {
    setDismissedLocally(true)
    void api.POST('/api/v1/users/me/dismiss-onboarding')
  }

  function handleNext() {
    if (stepIndex === steps.length - 1) {
      dismiss()
      return
    }
    setStepIndex((i) => i + 1)
  }

  function handleBack() {
    setStepIndex((i) => Math.max(0, i - 1))
  }

  if (!open) return null

  const current = steps[stepIndex]!
  const isLast = stepIndex === steps.length - 1

  return (
    <Dialog open={open}>
      <DialogContent
        className="sm:max-w-md"
        showCloseButton={false}
        onEscapeKeyDown={(e) => e.preventDefault()}
        onPointerDownOutside={(e) => e.preventDefault()}
      >
        <p className="tp-label text-muted-foreground">
          {t('OnboardingModal.stepLabel', { n: stepIndex + 1, total: steps.length })}
        </p>
        <div className="flex min-h-[180px] flex-col justify-center">{current.art}</div>
        <DialogTitle>{t(current.titleKey)}</DialogTitle>
        <DialogDescription className="min-h-[84px]">{t(current.bodyKey)}</DialogDescription>
        <DialogFooter className="sm:justify-between">
          <Button variant="ghost" onClick={dismiss}>
            {t('OnboardingModal.skipButton')}
          </Button>
          <div className="flex gap-2">
            {stepIndex > 0 && (
              <Button variant="outline" onClick={handleBack}>
                {t('OnboardingModal.backButton')}
              </Button>
            )}
            <Button onClick={handleNext}>
              {isLast ? t('OnboardingModal.doneButton') : t('OnboardingModal.nextButton')}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
