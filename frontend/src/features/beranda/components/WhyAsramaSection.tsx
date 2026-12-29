import { CalendarDays, ClipboardCheck, Newspaper, ShieldCheck } from 'lucide-react'

import { whyAsramaItems, type WhyAsramaIcon } from '../content'

const icons: Record<WhyAsramaIcon, typeof Newspaper> = {
  newspaper: Newspaper,
  clipboard: ClipboardCheck,
  calendar: CalendarDays,
  shield: ShieldCheck,
}

export function WhyAsramaSection() {
  return (
    <section
      id="kenapa-asrama"
      aria-labelledby="kenapa-asrama-heading"
      className="-mx-4 scroll-mt-24 border-y-2 border-border bg-accent px-4 py-10 sm:-mx-6 sm:px-6 sm:py-14"
    >
      <div className="grid gap-6 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            01 / Kenapa Asrama
          </p>
          <h2
            id="kenapa-asrama-heading"
            className="mt-2 font-display text-2xl leading-tight uppercase sm:text-3xl lg:text-4xl"
          >
            Kenapa memilih asrama?
          </h2>
        </div>
        <p className="max-w-2xl text-base leading-relaxed text-muted-foreground lg:justify-self-end">
          Asrama adalah ruang untuk belajar hidup bersama. Askep membantu calon warga dan penghuni
          mendapatkan informasi yang jelas, mengikuti kegiatan, dan memahami tata kelola tiap
          asrama.
        </p>
      </div>

      <div className="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        {whyAsramaItems.map((item, index) => {
          const Icon = icons[item.icon]
          const accent = index % 2 === 0 ? 'bg-secondary' : 'bg-primary text-primary-foreground'

          return (
            <article
              key={item.number}
              className="flex flex-col border-2 border-border bg-card p-5 shadow-shadow transition-[transform,box-shadow] duration-150 ease-out hover:-translate-y-0.5 hover:shadow-[6px_6px_0_#111111] motion-reduce:transition-none motion-reduce:hover:translate-y-0"
            >
              <div className="flex items-start justify-between gap-4">
                <span
                  className={`flex size-11 shrink-0 items-center justify-center border-2 border-border ${accent}`}
                >
                  <Icon className="size-5" aria-hidden="true" />
                </span>
                <span className="font-display text-xs tracking-[0.18em] text-muted-foreground">
                  {item.number}
                </span>
              </div>
              <h3 className="mt-5 text-lg leading-snug font-bold">{item.title}</h3>
              <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                {item.description}
              </p>
            </article>
          )
        })}
      </div>
    </section>
  )
}
