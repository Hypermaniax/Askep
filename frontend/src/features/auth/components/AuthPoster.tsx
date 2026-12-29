import { KeyRound, ShieldCheck } from 'lucide-react'

import heroAsrama from '@/assets/hero-asrama.svg'
import { PixelHeading } from '@/components/ui/pixel-heading'

const posterFacts = [
  {
    number: '01',
    icon: ShieldCheck,
    title: 'Sesi aman',
    description: 'Cookie HttpOnly. Token tidak disimpan di localStorage.',
    card: 'bg-secondary text-secondary-foreground',
    iconBox: 'bg-primary text-primary-foreground',
    tilt: 'left',
  },
  {
    number: '02',
    icon: KeyRound,
    title: 'Akses sesuai peran',
    description: 'Menu dan izin mengikuti asrama aktif Anda.',
    card: 'bg-card text-card-foreground',
    iconBox: 'bg-destructive text-primary-foreground',
    tilt: 'right',
  },
] as const

type AuthPosterProps = {
  onClose: () => void
}

export function AuthPoster({ onClose }: AuthPosterProps) {
  return (
    <aside className="relative flex h-full flex-col overflow-hidden bg-primary p-5 text-primary-foreground sm:p-7">
      <div
        aria-hidden="true"
        className="auth-checker absolute inset-x-0 top-0 h-3 border-b-2 border-border"
      />
      <span
        aria-hidden="true"
        className="pointer-events-none absolute -right-6 -bottom-10 font-display text-[11rem] leading-none text-primary-foreground/10 select-none"
      >
        ✦
      </span>

      <div className="relative z-10 flex flex-wrap items-start justify-between gap-3 pt-2">
        <div className="inline-flex rotate-[-1deg] items-center gap-2 border-2 border-border bg-secondary px-3 py-1.5 text-secondary-foreground shadow-hard-sm">
          <span className="size-2 border border-border bg-destructive" aria-hidden="true" />
          <span className="font-display text-[10px] tracking-[0.18em] uppercase">Askep Access</span>
        </div>
        <span className="inline-flex rotate-2 items-center border-2 border-border bg-card px-2.5 py-1 font-display text-[10px] tracking-[0.16em] text-foreground uppercase shadow-hard-sm">
          Portal Resmi
        </span>
      </div>

      <div className="relative z-10 mt-5">
        <PixelHeading as="p" size="md" className="text-xl leading-[1.2] sm:text-2xl">
          Satu pintu untuk{' '}
          <span className="inline-block rotate-[-1deg] border-2 border-border bg-secondary px-2 pb-1 text-secondary-foreground shadow-hard-sm">
            kehidupan asrama.
          </span>
        </PixelHeading>
        <p className="mt-3 max-w-md text-sm leading-relaxed text-primary-foreground/85">
          Masuk untuk mengelola pendaftaran, keuangan, kegiatan, dan informasi asrama sesuai peran
          Anda.
        </p>
      </div>

      <div className="relative z-10 mt-4 border-2 border-border bg-card shadow-hard-sm">
        <div className="hero-grid relative h-40 overflow-hidden bg-accent sm:h-44 xl:h-48">
          <img
            src={heroAsrama}
            alt="Ilustrasi gedung Asrama Kepulauan Riau"
            className="h-full w-full object-contain"
            draggable={false}
          />
          <span className="absolute top-3 left-3 inline-flex items-center gap-1.5 border-2 border-border bg-card px-2 py-1 font-display text-[9px] tracking-[0.14em] text-foreground uppercase shadow-hard-sm">
            <span className="size-1.5 bg-primary" aria-hidden="true" />
            Asrama Kepulauan Riau
          </span>
        </div>
        <div className="flex items-center justify-between gap-3 border-t-2 border-border bg-foreground px-3 py-2 text-background">
          <span className="font-display text-[9px] tracking-[0.18em] text-secondary uppercase">
            ✦ Satu pintu kehidupan asrama
          </span>
          <span className="hidden font-display text-[9px] tracking-[0.14em] text-background/70 uppercase sm:inline">
            Askep / 2026
          </span>
        </div>
        <div aria-hidden="true" className="auth-checker h-2.5 border-t-2 border-border" />
      </div>

      <div className="relative z-10 mt-4 grid gap-3 sm:grid-cols-2">
        {posterFacts.map((fact) => {
          const Icon = fact.icon
          return (
            <article
              key={fact.number}
              data-tilt={fact.tilt}
              className={`sticker-tile relative overflow-hidden border-2 border-border p-3 shadow-hard-sm ${fact.card}`}
            >
              <div className="flex items-start justify-between gap-2">
                <span
                  className={`flex size-8 shrink-0 items-center justify-center border-2 border-border shadow-hard-sm ${fact.iconBox}`}
                >
                  <Icon className="size-4" aria-hidden="true" />
                </span>
                <span
                  aria-hidden="true"
                  className="font-display text-xl leading-none text-foreground/20 select-none"
                >
                  {fact.number}
                </span>
              </div>
              <h2 className="mt-2 text-xs font-bold sm:text-sm">{fact.title}</h2>
              <p className="mt-1 text-[11px] leading-relaxed opacity-80">{fact.description}</p>
            </article>
          )
        })}
      </div>

      <div className="relative z-10 mt-auto flex flex-wrap items-center justify-between gap-3 pt-4">
        <button
          type="button"
          onClick={onClose}
          className="inline-flex items-center gap-2 rounded-base border-2 border-border bg-card px-3 py-1.5 text-xs font-bold text-foreground shadow-hard-sm outline-none transition-all duration-150 hover:translate-x-0.5 hover:translate-y-0.5 hover:shadow-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-primary active:scale-[0.97] motion-reduce:transition-none motion-reduce:hover:translate-x-0 motion-reduce:hover:translate-y-0 motion-reduce:active:scale-100"
        >
          <span aria-hidden="true">←</span> Kembali
        </button>
        <span className="font-display text-[9px] tracking-[0.18em] text-secondary uppercase">
          Masuk • Kelola • Tumbuh
        </span>
      </div>
    </aside>
  )
}
