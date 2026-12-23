import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useTranslation } from 'react-i18next'
import { BrandMark } from '@/components/BrandMark'
import { HealthBadge } from '@/components/HealthBadge'
import { RunHistorySparkline } from '@/components/RunHistorySparkline'
import { useSampleProjectRunHistory } from '@/lib/useSampleProjectRunHistory'
import { PRODUCT_HEADLINE, PRODUCT_PROOF_POINTS } from '@/lib/productProofPoints'

// Icon paths copied from Pepe's approved Direction B mock
// (apps/web/scratch/pepe-login-redesign.html) for exact visual fidelity —
// the mock hardcodes stroke="#2DD4BF" (Teal's --primary), but these use
// stroke="currentColor" under a text-primary wrapper instead, so the icons
// follow whichever instance palette is active (design.md D4), the same
// reasoning BrandMark's own gradient already follows.
function ProofIcon({ path }: { path: ReactNode }) {
  return (
    <svg
      width="18"
      height="18"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className="mt-0.5 shrink-0 text-primary"
      aria-hidden="true"
    >
      {path}
    </svg>
  )
}

// Shared shell for the login/setup/forgot-password/reset-password/
// required-password-change screen family (add-auth-split-screen-redesign).
// The brand pane's outer div carries className="dark" — not a Tailwind
// dark: variant, but a literal nested instance of the .dark selector
// (index.css) that redefines --background/--primary/etc. as CSS custom
// properties for this subtree only. Since custom properties inherit down
// the DOM regardless of the page's own light/dark mode, every
// bg-sidebar/text-sidebar-foreground/text-primary class inside this pane
// resolves to the dark palette even when the rest of the app — and the
// visitor's own theme preference — is Light. This is the only place in
// the codebase that nests .dark like this; see docs/design-system.md.
//
// The pane's own fill is bg-sidebar, not bg-background
// (fix-auth-split-screen-dark-mode). --sidebar and --background are two
// different colors in every palette this app ships (index.css), but in
// the .dark block specifically --sidebar equals --card — a genuinely
// lighter, richer teal than --background (luminance ~54 vs ~35, the
// largest gap between any two surface tokens in that block). --background
// was the wrong token here: when the *visitor's own* theme is also Dark,
// a pane forced to --background renders in the exact same color as the
// real page canvas behind the form pane (both resolve to the .dark
// block's --background), so the two-pane "split screen" this layout
// exists to create silently disappears — confirmed live at localhost:8080
// with testpulse.themeOverride=dark before this fix. Semantically this
// pane is also just a persistent structural side panel next to the main
// content, i.e. exactly what --sidebar already means elsewhere in this
// app (AdminShell's nav) — reaching for it here is the correct token, not
// a workaround borrowed for its color value alone.
export function AuthLayout({
  children,
  backLink,
}: {
  children: ReactNode
  backLink?: { to: string; label: string }
}) {
  const { t } = useTranslation()
  const sampleHistory = useSampleProjectRunHistory()
  return (
    <div className="flex min-h-screen flex-col lg:flex-row">
      <div className="dark relative overflow-hidden text-sidebar-foreground lg:hidden">
        <div className="auth-brandpane-surface" aria-hidden="true" />
        <Link to="/" className="relative flex items-center gap-1.5 px-6 py-6 text-[24px] leading-none">
          <BrandMark />
        </Link>
      </div>
      <div className="dark relative hidden w-full shrink-0 flex-col justify-center gap-8 overflow-hidden px-12 py-12 text-sidebar-foreground lg:flex lg:w-[44%]">
        <div className="auth-brandpane-surface" aria-hidden="true" />
        {/* Verbatim copy of the original mock's `.dirB .brandpane::after`
            rule (apps/web/scratch/pepe-login-redesign.html:136-139) — same
            420x420px box, same right:-140px/top:-140px offset, same
            radial-gradient(circle at 30% 30%, ...) center (not a centered
            circle — the earlier round dropped the "at 30% 30%" offset,
            which is why it read as flatter/more centered than the
            reference). The gradient's own farthest-corner falloff (65%
            stop) is evaluated purely against this 420x420 box, not the
            pane, so it doesn't need explicit sizing to stay predictable —
            and rounded-full clips it to a 210px-radius circle before the
            gradient ever reaches its own transparent stop, which is why
            the visible edge never looks "fully faded out." color-mix()
            keeps translucency baked into the gradient itself (var(--primary)
            at 30%, not a solid color plus separate opacity/blur). */}
        <div
          data-slot="brandpane-glow"
          aria-hidden="true"
          className="absolute -top-[140px] -right-[140px] h-[420px] w-[420px] rounded-full"
          style={{ background: 'radial-gradient(circle at 30% 30%, color-mix(in oklch, var(--primary) 30%, transparent), transparent 65%)' }}
        />
        <Link to="/" className="relative flex items-center gap-1.5 text-[24px] leading-none">
          <BrandMark />
        </Link>
        <h1 className="tp-heading relative text-2xl font-bold">{PRODUCT_HEADLINE}</h1>
        <p className="relative text-sm text-muted-foreground">{t('AuthLayout.subheadline')}</p>
        <ul className="relative space-y-4 text-sm text-muted-foreground">
          {PRODUCT_PROOF_POINTS.map(({ lead, rest, icon }) => (
            <li key={lead} data-slot="proof-item" className="flex items-start gap-2.5">
              <ProofIcon path={icon} />
              <p>
                <span className="font-semibold text-sidebar-foreground">{lead}</span> — {rest}
              </p>
            </li>
          ))}
        </ul>
        {/* #245: the product's real "pulse" — actual pass rates across the
            public Sample Project's recent runs, replacing the old
            decorative RUN_STRIP_BARS array (its own comment admitted it
            asserted nothing real). Never falls back to decorative data on
            a lookup failure; see useSampleProjectRunHistory. */}
        <div data-slot="run-strip" className="relative mt-auto">
          <span className="tp-label relative mb-2 block">{t('AuthLayout.runHistoryLabel')}</span>
          <RunHistorySparkline points={sampleHistory.points} loaded={sampleHistory.loaded} ariaLabel={t('AuthLayout.runHistoryLabel')} />
        </div>
      </div>
      {/* bg-background is now explicit (previously this pane had no
          background class of its own and just showed body's own
          bg-background through — harmless on its own, but worth naming
          now that the brand pane deliberately no longer shares this
          token). auth-form-pane scopes the Card-elevation rule in
          index.css to just this subtree, without changing the shared
          Card component's look on every other page. */}
      <div className="auth-form-pane flex flex-1 flex-col bg-background px-6 py-12">
        {/* Exit link lives in its own top-right row, not grouped into the
            centered card stack below (Pepe design review: bottom-center,
            grouped with the card, read as "correct weight, wrong
            position" — this mirrors Layout.tsx's own top-right "Log in"
            slot so it's visible pre-scroll and reads as page-level
            navigation rather than part of the form). */}
        {backLink && (
          <div data-slot="auth-backlink" className="flex justify-end">
            <Link to={backLink.to} className="text-sm text-muted-foreground hover:text-foreground">
              {backLink.label}
            </Link>
          </div>
        )}
        <div data-slot="auth-content-stack" className="flex flex-1 flex-col items-center justify-center gap-6">
          {children}
          <HealthBadge />
        </div>
      </div>
    </div>
  )
}
