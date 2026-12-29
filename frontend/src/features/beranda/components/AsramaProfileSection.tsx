import { Quote } from 'lucide-react'

import { asramaProfile } from '../content'

export function AsramaProfileSection() {
  return (
    <section id="profil-asrama" aria-labelledby="profil-asrama-heading" className="scroll-mt-24">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            02 / Arah Asrama
          </p>
          <h2
            id="profil-asrama-heading"
            className="mt-3 font-display text-3xl leading-[1.08] uppercase sm:text-4xl lg:text-5xl"
          >
            Pengurus, visi &amp;{' '}
            <span className="inline-block rotate-1 border-2 border-border bg-secondary px-2 pb-1 text-secondary-foreground shadow-hard-sm">
              misi
            </span>
          </h2>
        </div>
        <span className="inline-flex -rotate-1 items-center gap-2 border-2 border-border bg-card px-3 py-1.5 font-display text-[0.65rem] tracking-[0.14em] uppercase shadow-hard-sm">
          <span className="size-2 bg-destructive" aria-hidden="true" />
          Asrama Putra &amp; Asrama Putri
        </span>
      </div>

      <div className="mt-8 grid gap-5 lg:grid-cols-12">
        <article className="sticker-tile relative flex flex-col overflow-hidden border-2 border-border bg-primary p-5 text-primary-foreground shadow-shadow sm:p-7 lg:col-span-5">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute -right-4 -bottom-10 font-display text-[11rem] leading-none text-primary-foreground/10 select-none"
          >
            ✦
          </span>
          <span className="relative z-10 inline-flex w-fit -rotate-1 items-center border-2 border-border bg-secondary px-2.5 py-1 font-display text-[0.65rem] tracking-[0.16em] text-secondary-foreground uppercase shadow-hard-sm">
            Ketua Asrama
          </span>
          <div className="relative z-10 mt-6 flex items-center gap-4">
            <div
              className="hero-grid flex size-24 shrink-0 items-center justify-center border-2 border-border bg-secondary font-display text-3xl text-secondary-foreground shadow-hard-sm sm:size-28 sm:text-4xl"
              aria-hidden="true"
            >
              {asramaProfile.ketua.inisial}
            </div>
            <div>
              <h3 className="text-2xl leading-tight font-bold sm:text-3xl">
                {asramaProfile.ketua.jabatan}
              </h3>
              <p className="mt-1 text-sm text-primary-foreground/80">
                {asramaProfile.ketua.organisasi}
              </p>
            </div>
          </div>
          <p className="relative z-10 mt-5 text-sm leading-relaxed text-primary-foreground/90 sm:text-base">
            {asramaProfile.ketua.deskripsi}
          </p>
          <div className="relative z-10 mt-auto pt-7">
            <div className="flex items-start gap-3 border-2 border-border bg-card p-4 text-card-foreground shadow-hard-sm sm:-rotate-1">
              <Quote className="mt-0.5 size-5 shrink-0 text-destructive" aria-hidden="true" />
              <p className="text-sm leading-relaxed font-semibold sm:text-base">
                “Mari menjaga asrama sebagai ruang belajar, bertumbuh, dan saling menghormati.”
              </p>
            </div>
          </div>
        </article>

        <article className="sticker-tile flex flex-col border-2 border-border bg-card p-5 shadow-shadow sm:p-7 lg:col-span-7">
          <div className="flex items-center gap-3">
            <span className="inline-flex -rotate-1 items-center border-2 border-border bg-primary px-2.5 py-1 font-display text-[0.65rem] tracking-[0.16em] text-primary-foreground uppercase shadow-hard-sm">
              Visi
            </span>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <div className="relative mt-5 pl-7 sm:pl-9">
            <span
              aria-hidden="true"
              className="absolute top-0 left-0 font-display text-4xl leading-none text-destructive"
            >
              “
            </span>
            <p className="text-2xl leading-snug font-bold sm:text-3xl">{asramaProfile.visi}</p>
          </div>

          <div className="my-7 h-0.5 bg-border" aria-hidden="true" />

          <div className="flex items-center gap-3">
            <span className="inline-flex rotate-1 items-center border-2 border-border bg-secondary px-2.5 py-1 font-display text-[0.65rem] tracking-[0.16em] text-secondary-foreground uppercase shadow-hard-sm">
              Misi
            </span>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <ol className="mt-5 grid gap-3 sm:grid-cols-3">
            {asramaProfile.misi.map((item, index) => (
              <li
                key={item}
                className="flex flex-col border-2 border-border bg-background p-4 transition-colors hover:bg-accent"
              >
                <span
                  className="inline-flex size-9 items-center justify-center border-2 border-border bg-secondary font-display text-sm text-secondary-foreground shadow-hard-sm"
                  aria-hidden="true"
                >
                  {String(index + 1).padStart(2, '0')}
                </span>
                <p className="mt-3 text-sm leading-relaxed font-medium">{item}</p>
              </li>
            ))}
          </ol>
        </article>
      </div>
    </section>
  )
}
