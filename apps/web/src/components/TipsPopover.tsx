import { useEffect, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'
import { HelpCircleIcon, CommandIcon, KeyboardIcon, Grid3x3Icon, GitCompareIcon, WebhookIcon } from 'lucide-react'
import type { ParseKeys } from 'i18next'
import { useFloatingPosition } from '@/lib/useFloatingPosition'
import { useSeenTipIds } from '@/lib/useSeenTipIds'

type Tip = { id: string; icon: ReactNode; textKey: ParseKeys }

// A small hardcoded array (design.md D3/proposal.md) — the same
// data-driven-array idiom as PRODUCT_PROOF_POINTS, so adding a tip later is
// a data change, not a markup change. Each tip points at a real, already-
// shipped capability not already covered by the first-run onboarding modal.
const TIPS: Tip[] = [
  { id: 'projectSwitcher', icon: <CommandIcon className="size-4" aria-hidden="true" />, textKey: 'TipsPopover.projectSwitcherTip' },
  { id: 'runShortcuts', icon: <KeyboardIcon className="size-4" aria-hidden="true" />, textKey: 'TipsPopover.runShortcutsTip' },
  { id: 'coverageMatrix', icon: <Grid3x3Icon className="size-4" aria-hidden="true" />, textKey: 'TipsPopover.coverageMatrixTip' },
  { id: 'runCompare', icon: <GitCompareIcon className="size-4" aria-hidden="true" />, textKey: 'TipsPopover.runCompareTip' },
  { id: 'webhooks', icon: <WebhookIcon className="size-4" aria-hidden="true" />, textKey: 'TipsPopover.webhooksTip' },
]

const ALL_TIP_IDS = TIPS.map((tip) => tip.id)

// Persistent header affordance (proposal.md), present on every authenticated
// page next to AdminMenu/UserMenu — the same anchored-popover idiom
// ProjectsPage.tsx's TagFilterControl/NewProjectMenu already use.
export function TipsPopover() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)
  const popoverRef = useRef<HTMLDivElement>(null)
  const [seenIds, markSeen] = useSeenTipIds()
  const position = useFloatingPosition(open, containerRef, 'right')
  const hasUnseen = ALL_TIP_IDS.some((id) => !seenIds.includes(id))

  useEffect(() => {
    if (open) markSeen(ALL_TIP_IDS)
    // markSeen is stable (useCallback with no deps); only `open` should
    // re-trigger this.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open])

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: PointerEvent) {
      const target = event.target as Node
      if (containerRef.current?.contains(target) || popoverRef.current?.contains(target)) return
      setOpen(false)
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-label={t('TipsPopover.entryPointAriaLabel')}
        onClick={() => setOpen((o) => !o)}
        className="relative flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
      >
        <HelpCircleIcon className="size-4" aria-hidden="true" />
        {hasUnseen && (
          <span
            data-unseen-indicator=""
            aria-hidden="true"
            className="absolute top-1 right-1 size-1.5 rounded-full bg-primary"
          />
        )}
      </button>
      {open &&
        position &&
        createPortal(
          <div
            ref={popoverRef}
            role="dialog"
            aria-label={t('TipsPopover.dialogAriaLabel')}
            style={{ top: position.top, right: position.right }}
            className="fixed z-50 w-72 rounded-md border bg-card p-2 shadow-lg"
          >
            <ul className="space-y-1">
              {TIPS.map((tip) => (
                <li key={tip.id} className="flex items-start gap-2 rounded-md px-2 py-1.5 text-sm">
                  <span aria-hidden="true" className="mt-0.5 text-muted-foreground">
                    {tip.icon}
                  </span>
                  <span>{t(tip.textKey)}</span>
                </li>
              ))}
            </ul>
          </div>,
          document.body,
        )}
    </div>
  )
}
