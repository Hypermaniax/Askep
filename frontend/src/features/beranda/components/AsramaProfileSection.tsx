import { Quote } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { asramaProfile } from '../content'

export function AsramaProfileSection() {
  return (
    <section id="profil-asrama" aria-labelledby="profil-asrama-heading" className="scroll-mt-24">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            02 / Arah Asrama
          </p>
          <h2
            id="profil-asrama-heading"
            className="mt-2 font-display text-2xl leading-tight uppercase sm:text-3xl"
          >
            Pengurus, visi &amp; misi
          </h2>
        </div>
        <Badge variant="outline">Asrama Putra &amp; Asrama Putri</Badge>
      </div>

      <div className="mt-8 grid gap-6 lg:grid-cols-[0.8fr_1.2fr]">
        <article className="relative flex flex-col overflow-hidden border-2 border-border bg-primary p-6 text-primary-foreground shadow-shadow sm:p-8">
          <div
            className="pointer-events-none absolute -right-10 -bottom-12 size-40 border-2 border-primary-foreground/25"
            aria-hidden="true"
          />
          <p className="font-display text-xs tracking-[0.18em] text-secondary uppercase">
            Ketua Asrama
          </p>
          <div className="mt-6 flex items-center gap-4">
            <div
              className="hero-grid flex size-20 shrink-0 items-center justify-center border-2 border-border bg-secondary font-display text-2xl text-secondary-foreground shadow-hard-sm"
              aria-hidden="true"
            >
              {asramaProfile.ketua.inisial}
            </div>
            <div>
              <h3 className="text-xl leading-tight font-bold">{asramaProfile.ketua.jabatan}</h3>
              <p className="mt-1 text-sm text-primary-foreground/80">
                {asramaProfile.ketua.organisasi}
              </p>
            </div>
          </div>
          <p className="mt-6 mb-8 text-sm leading-relaxed text-primary-foreground/90">
            {asramaProfile.ketua.deskripsi}
          </p>
          <div className="mt-auto flex items-start gap-2 border-t-2 border-primary-foreground/25 pt-4">
            <Quote className="mt-0.5 size-4 shrink-0 text-secondary" aria-hidden="true" />
            <p className="text-sm leading-relaxed font-medium">
              “Mari menjaga asrama sebagai ruang belajar, bertumbuh, dan saling menghormati.”
            </p>
          </div>
        </article>

        <article className="flex flex-col border-2 border-border bg-card p-6 shadow-shadow sm:p-8">
          <div className="flex items-center gap-3">
            <span className="font-display text-xs tracking-[0.18em] text-primary uppercase">
              Visi
            </span>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <p className="mt-4 text-xl leading-relaxed font-bold sm:text-2xl">{asramaProfile.visi}</p>

          <div className="mt-8 flex items-center gap-3">
            <span className="font-display text-xs tracking-[0.18em] text-primary uppercase">
              Misi
            </span>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <ol className="mt-4 grid gap-3 sm:grid-cols-3">
            {asramaProfile.misi.map((item, index) => (
              <li key={item} className="border-2 border-border bg-background p-4">
                <span className="font-display text-xs tracking-[0.18em] text-primary">
                  {String(index + 1).padStart(2, '0')}
                </span>
                <p className="mt-2 text-sm leading-relaxed font-medium">{item}</p>
              </li>
            ))}
          </ol>
        </article>
      </div>
    </section>
  )
}
