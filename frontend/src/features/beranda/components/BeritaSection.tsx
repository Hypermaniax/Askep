import { ArrowRight, Newspaper } from 'lucide-react'

import { ButtonLink } from '@/components/ui/button-link'

import { useBeritaTerbaru } from '../hooks/useBeritaTerbaru'
import { BeritaCard } from './BeritaCard'
import {
  CardGridSkeleton,
  PublicEmptyState,
  PublicErrorState,
  PublicLoadingLabel,
} from './PublicStates'

export function BeritaSection({ limit = 3 }: { limit?: number }) {
  const { data, isLoading, isError, refetch } = useBeritaTerbaru(limit)
  const items = data?.items ?? []

  return (
    <section aria-labelledby="berita-terbaru-heading" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            03 / Informasi
          </p>
          <h2
            id="berita-terbaru-heading"
            className="mt-1 font-display text-2xl uppercase sm:text-3xl"
          >
            Berita Terbaru
          </h2>
        </div>
        <ButtonLink variant="neutral" size="sm" to="/berita">
          Lihat semua berita
          <ArrowRight className="size-4" aria-hidden="true" />
        </ButtonLink>
      </div>

      {isLoading ? (
        <>
          <PublicLoadingLabel label="Memuat berita terbaru..." />
          <CardGridSkeleton count={limit} />
        </>
      ) : isError ? (
        <PublicErrorState
          message="Berita terbaru belum dapat dimuat. Periksa koneksi lalu coba lagi."
          onRetry={() => void refetch()}
        />
      ) : items.length === 0 ? (
        <PublicEmptyState
          title="Belum ada berita terbit"
          description="Berita yang diterbitkan pengelola asrama akan tampil di sini."
          icon={<Newspaper className="size-5" aria-hidden="true" />}
        />
      ) : (
        <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
          {items.map((berita) => (
            <BeritaCard key={berita.id} berita={berita} />
          ))}
        </div>
      )}
    </section>
  )
}
