import { Link, useLocation } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { ButtonLink } from '@/components/ui/button-link'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { BeritaSection } from '@/features/beranda/components/BeritaSection'
import { KegiatanSection } from '@/features/beranda/components/KegiatanSection'
import { AsramaProfileSection } from '@/features/beranda/components/AsramaProfileSection'
import { WhyAsramaSection } from '@/features/beranda/components/WhyAsramaSection'
import { HeroAsramaScene } from '@/features/beranda/components/HeroAsramaScene'
import Marquee from '@/components/ui/marquee'
import { usePageMeta } from '@/hooks/usePageMeta'

const ribbonItems = ['BERITA', 'KEGIATAN', 'PENDAFTARAN', 'ASRAMA PUTRA', 'ASRAMA PUTRI']

export function BerandaPage() {
  const location = useLocation()
  const authLinkState = { backgroundLocation: location }
  usePageMeta({
    title: 'Askep — Manajemen Asrama Kepulauan Riau',
    description:
      'Portal informasi dan manajemen Asrama Kepulauan Riau: berita terbaru dan agenda kegiatan asrama.',
  })

  return (
    <div className="flex flex-col">
      <section className="hero-grid relative -mx-4 -mt-8 flex flex-col overflow-hidden border-b-2 border-border bg-card sm:-mx-6 sm:-mt-12 lg:min-h-[760px] xl:min-h-[800px]">
        <div className="pointer-events-none relative z-10 flex flex-1 items-center px-4 py-8 sm:px-6 lg:px-10 lg:py-12">
          <div className="pointer-events-auto w-full max-w-xl border-2 border-border bg-card p-5 shadow-shadow sm:p-6 lg:max-w-md xl:max-w-lg xl:border-0 xl:bg-transparent xl:p-0 xl:shadow-none">
            <Badge variant="secondary">
              <span className="size-1.5 rounded-full bg-primary" aria-hidden="true" />
              Portal Resmi Asrama Kepulauan Riau
            </Badge>
            <div className="mt-5 inline-flex border-2 border-border bg-primary px-4 py-1.5 shadow-shadow sm:px-5 sm:py-2">
              <PixelHeading as="h1" size="xl" className="text-primary-foreground">
                ASKEP
              </PixelHeading>
            </div>
            <div className="mt-2 inline-flex border-2 border-border bg-secondary px-3 py-1.5 shadow-hard-sm">
              <span className="font-display text-xs tracking-[0.14em] text-secondary-foreground uppercase sm:text-sm">
                Asrama Kepulauan Riau
              </span>
            </div>
            <p className="mt-5 max-w-xl text-2xl leading-tight font-bold tracking-tight sm:text-3xl">
              Rumah kedua untuk belajar, bertumbuh, dan saling menjaga.
            </p>
            <p className="mt-4 max-w-lg text-base leading-relaxed text-muted-foreground sm:text-lg xl:font-medium xl:text-foreground">
              Portal informasi &amp; manajemen Asrama Kepulauan Riau. Temukan berita terbaru, agenda
              kegiatan, dan informasi asrama dalam satu tempat.
            </p>
            <div className="mt-7 flex flex-wrap items-center gap-3">
              <ButtonLink to="/news">Lihat Berita</ButtonLink>
              <ButtonLink variant="neutral" to="/activities">
                Agenda Kegiatan
              </ButtonLink>
              <a
                href="#kenapa-asrama"
                className="inline-flex items-center justify-center rounded-base border-2 border-border bg-card px-3 py-2 text-sm font-medium text-foreground underline decoration-2 underline-offset-4 shadow-hard-sm outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
              >
                Kenali asrama
              </a>
            </div>
          </div>
        </div>

        <div className="relative z-0 h-[340px] w-full sm:h-[380px] lg:absolute lg:inset-0 lg:h-full">
          <HeroAsramaScene />
        </div>

        <nav aria-label="Akses cepat" className="relative z-10 border-t-2 border-border bg-card">
          <div className="grid w-full sm:grid-cols-3">
            <Link
              to="/news"
              className="group flex flex-col gap-1 border-b-2 border-border px-4 py-4 outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:border-r-2 sm:border-b-0 sm:px-6"
            >
              <span className="font-display text-[10px] tracking-[0.18em] text-primary uppercase">
                Berita
              </span>
              <span className="text-sm font-bold group-hover:underline">Berita asrama terbaru</span>
            </Link>
            <Link
              to="/activities"
              className="group flex flex-col gap-1 border-b-2 border-border px-4 py-4 outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:border-r-2 sm:border-b-0 sm:px-6"
            >
              <span className="font-display text-[10px] tracking-[0.18em] text-primary uppercase">
                Agenda
              </span>
              <span className="text-sm font-bold group-hover:underline">
                Jadwal kegiatan asrama
              </span>
            </Link>
            <Link
              to="/register"
              state={authLinkState}
              className="group flex flex-col gap-1 px-4 py-4 outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:px-6"
            >
              <span className="font-display text-[10px] tracking-[0.18em] text-primary uppercase">
                Pendaftaran
              </span>
              <span className="text-sm font-bold group-hover:underline">
                Mulai daftar sebagai warga
              </span>
            </Link>
          </div>
        </nav>
      </section>

      <div className="-mx-4 sm:-mx-6">
        <Marquee items={ribbonItems} label="Kategori konten Askep" />
      </div>

      <div className="flex flex-col gap-10 sm:gap-14">
        <WhyAsramaSection />

        <AsramaProfileSection />

        <BeritaSection limit={3} />
        <KegiatanSection limit={3} />

        <section className="relative overflow-hidden border-2 border-border bg-secondary p-6 shadow-shadow sm:p-8">
          <div
            className="pointer-events-none absolute -top-10 -right-8 size-36 border-2 border-foreground/20"
            aria-hidden="true"
          />
          <div className="relative flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <p className="font-display text-xs tracking-[0.18em] text-foreground uppercase">
                Pendaftaran
              </p>
              <h2 className="mt-1 font-display text-2xl uppercase sm:text-3xl">
                Bergabung dengan Askep
              </h2>
              <p className="mt-2 max-w-xl text-sm leading-relaxed text-secondary-foreground">
                Daftar akun untuk mengikuti proses pendaftaran warga asrama, lalu masuk untuk
                mengelola informasi Anda.
              </p>
            </div>
            <div className="flex flex-wrap gap-3">
              <ButtonLink to="/register" state={authLinkState}>
                Daftar Sekarang
              </ButtonLink>
              <ButtonLink variant="neutral" to="/login" state={authLinkState}>
                Masuk
              </ButtonLink>
            </div>
          </div>
        </section>
      </div>
    </div>
  )
}
