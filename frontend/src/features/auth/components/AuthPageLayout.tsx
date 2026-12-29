import type { ReactNode } from 'react'

import { X } from 'lucide-react'

import { useLocation, useNavigate } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'

import { AuthPoster } from './AuthPoster'

type AuthPageLayoutProps = {
  eyebrow: string
  title: string
  description: string
  children: ReactNode
}

type AuthLocationState = {
  backgroundLocation?: unknown
}

export function AuthPageLayout({ eyebrow, title, description, children }: AuthPageLayoutProps) {
  const location = useLocation()
  const navigate = useNavigate()
  const backgroundLocation = (location.state as AuthLocationState | null)?.backgroundLocation

  function handleClose() {
    if (backgroundLocation) {
      navigate(-1)
      return
    }
    navigate('/', { replace: true })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) handleClose()
      }}
    >
      <DialogContent
        showCloseButton={false}
        className="max-h-[calc(100dvh-1rem)] overflow-hidden border-2 border-border bg-card p-0 shadow-shadow sm:max-w-[1080px]"
      >
        <div className="relative max-h-[calc(100dvh-1rem)] overflow-y-auto">
          <div className="grid lg:grid-cols-[minmax(0,0.92fr)_minmax(0,1.08fr)]">
            <div className="order-2 lg:order-1">
              <AuthPoster onClose={handleClose} />
            </div>

            <section className="order-1 flex flex-col p-5 sm:p-7 lg:order-2 lg:justify-center lg:p-8">
              <p className="pr-12 font-display text-xs tracking-[0.18em] text-primary uppercase">
                {eyebrow}
              </p>
              <DialogTitle className="mt-4 font-display text-3xl leading-[1.08] tracking-wide break-words text-foreground uppercase sm:text-4xl">
                {title}
              </DialogTitle>
              <DialogDescription className="mt-3 max-w-lg text-sm leading-relaxed text-muted-foreground sm:text-base">
                {description}
              </DialogDescription>
              <div aria-hidden="true" className="mt-5 flex items-center gap-2">
                <span className="h-0.5 flex-1 bg-border" />
                <span className="font-display text-xs text-destructive">✦</span>
                <span className="h-0.5 w-10 bg-border" />
              </div>
              <div className="mt-5">{children}</div>
            </section>
          </div>
        </div>

        <Button
          type="button"
          variant="secondary"
          size="icon"
          onClick={handleClose}
          aria-label="Tutup dialog"
          className="absolute top-3 right-3 z-20"
        >
          <X aria-hidden="true" />
        </Button>
      </DialogContent>
    </Dialog>
  )
}
