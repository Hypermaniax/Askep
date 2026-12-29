import { useEffect, useRef, useState } from 'react'
import { CalendarDays, ClipboardCheck, Newspaper, ShieldCheck } from 'lucide-react'

import { whyAsramaItems, type WhyAsramaIcon } from '../content'

const icons: Record<WhyAsramaIcon, typeof Newspaper> = {
  newspaper: Newspaper,
  clipboard: ClipboardCheck,
  calendar: CalendarDays,
  shield: ShieldCheck,
}

const tileStyles: Record<
  WhyAsramaIcon,
  {
    span: string
    card: string
    iconBox: string
    eyebrow: string
    number: string
    numberSize: string
    body: string
    title: string
  }
> = {
  newspaper: {
    span: 'lg:col-span-7 lg:row-span-2',
    card: 'bg-secondary text-foreground shadow-shadow',
    iconBox: 'bg-primary text-primary-foreground',
    eyebrow: 'text-primary',
    number: 'text-primary',
    numberSize: 'text-7xl sm:text-8xl',
    body: 'text-foreground',
    title: 'text-2xl sm:text-3xl',
  },
  clipboard: {
    span: 'lg:col-span-5',
    card: 'bg-primary text-primary-foreground shadow-shadow',
    iconBox: 'bg-secondary text-secondary-foreground',
    eyebrow: 'text-secondary',
    number: 'text-secondary',
    numberSize: 'text-5xl sm:text-6xl',
    body: 'text-primary-foreground',
    title: 'text-xl sm:text-2xl',
  },
  calendar: {
    span: 'lg:col-span-5',
    card: 'bg-card text-card-foreground shadow-shadow',
    iconBox: 'bg-destructive text-primary-foreground',
    eyebrow: 'text-destructive',
    number: 'text-destructive',
    numberSize: 'text-5xl sm:text-6xl',
    body: 'text-muted-foreground',
    title: 'text-xl sm:text-2xl',
  },
  shield: {
    span: 'lg:col-span-12',
    card: 'border-l-[10px] border-l-destructive bg-foreground text-background shadow-shadow',
    iconBox: 'bg-primary text-primary-foreground',
    eyebrow: 'text-secondary',
    number: 'text-secondary',
    numberSize: 'text-5xl sm:text-6xl',
    body: 'text-background',
    title: 'text-xl sm:text-2xl',
  },
}

function shouldRevealImmediately() {
  if (typeof window === 'undefined') return true
  const reduceMotion =
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  return reduceMotion || typeof IntersectionObserver === 'undefined'
}

export function WhyAsramaSection() {
  const gridRef = useRef<HTMLDivElement>(null)
  const [revealed, setRevealed] = useState(shouldRevealImmediately)

  useEffect(() => {
    if (revealed) return
    const node = gridRef.current
    if (!node) return

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setRevealed(true)
          observer.disconnect()
        }
      },
      { threshold: 0.15 },
    )

    observer.observe(node)
    return () => observer.disconnect()
  }, [revealed])

  return (
    <section
      id="kenapa-asrama"
      aria-labelledby="kenapa-asrama-heading"
      className="-mx-4 scroll-mt-24 overflow-x-clip border-y-2 border-border bg-accent px-4 py-10 sm:-mx-6 sm:px-6 sm:py-14"
    >
      <div className="grid gap-8 lg:grid-cols-[1.1fr_0.9fr] lg:items-end">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            01 / Kenapa Asrama
          </p>
          <h2
            id="kenapa-asrama-heading"
            className="mt-3 font-display text-3xl leading-[1.08] uppercase sm:text-4xl lg:text-5xl"
          >
            Kenapa memilih{' '}
            <span className="inline-block -rotate-2 border-2 border-border bg-secondary px-2 pb-1 text-secondary-foreground shadow-hard-sm">
              asrama?
            </span>
          </h2>
        </div>
        <div className="max-w-xl lg:justify-self-end">
          <div className="mb-4 flex items-center gap-3">
            <span className="inline-flex -rotate-2 items-center border-2 border-border bg-destructive px-3 py-1 font-display text-xl leading-none text-primary-foreground shadow-hard-sm">
              4 ALASAN
            </span>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <p className="text-base leading-relaxed text-muted-foreground">
            Asrama adalah ruang untuk belajar hidup bersama. Askep membantu calon warga dan penghuni
            mendapatkan informasi yang jelas, mengikuti kegiatan, dan memahami tata kelola tiap
            asrama.
          </p>
        </div>
      </div>

      <div ref={gridRef} className="mt-10 grid grid-cols-1 gap-5 lg:grid-cols-12">
        {whyAsramaItems.map((item, index) => {
          const Icon = icons[item.icon]
          const style = tileStyles[item.icon]

          return (
            <div
              key={item.number}
              className={`why-reveal ${style.span}`}
              data-revealed={revealed ? 'true' : 'false'}
              style={{ transitionDelay: `${index * 40}ms` }}
            >
              <article
                data-tilt={index % 2 === 0 ? 'left' : 'right'}
                className={`sticker-tile relative flex h-full flex-col overflow-hidden border-2 border-border p-5 sm:p-6 ${style.card}`}
              >
                <div className="flex items-start justify-between gap-4">
                  <span
                    className={`flex size-12 shrink-0 items-center justify-center border-2 border-border shadow-hard-sm ${style.iconBox}`}
                  >
                    <Icon className="size-6" aria-hidden="true" />
                  </span>
                  <span
                    aria-hidden="true"
                    className={`font-display leading-none select-none ${style.number} ${style.numberSize}`}
                  >
                    {item.number}
                  </span>
                </div>
                <p
                  className={`mt-3 font-display text-[0.65rem] tracking-[0.18em] uppercase ${style.eyebrow}`}
                >
                  Alasan {item.number} dari 04
                </p>
                <div className="relative z-10 mt-2 flex max-w-xl flex-1 flex-col">
                  <h3 className={`leading-tight font-bold ${style.title}`}>{item.title}</h3>
                  <p className={`mt-2 text-sm leading-relaxed sm:text-base ${style.body}`}>
                    {item.description}
                  </p>
                  {item.points?.length ? (
                    <ul className="mt-6 grid gap-3 sm:grid-cols-3">
                      {item.points.map((point) => (
                        <li
                          key={point.label}
                          className="border-2 border-border bg-card p-3 text-foreground shadow-hard-sm"
                        >
                          <p className="font-display text-[0.65rem] tracking-[0.14em] text-destructive uppercase">
                            {point.label}
                          </p>
                          <p className="mt-1 text-xs leading-snug font-medium sm:text-sm">
                            {point.text}
                          </p>
                        </li>
                      ))}
                    </ul>
                  ) : null}
                </div>
                {item.icon === 'newspaper' ? (
                  <div className="relative z-10 mt-auto flex items-center gap-3 pt-8">
                    <span className="inline-flex -rotate-2 items-center border-2 border-border bg-card px-2.5 py-1 font-display text-xs tracking-[0.18em] text-foreground uppercase shadow-hard-sm">
                      Baca langsung
                    </span>
                    <span aria-hidden="true" className="font-display text-2xl text-destructive">
                      ✦
                    </span>
                  </div>
                ) : null}
              </article>
            </div>
          )
        })}
      </div>
    </section>
  )
}
