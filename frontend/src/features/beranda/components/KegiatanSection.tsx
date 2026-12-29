import { ArrowRight, CalendarDays } from 'lucide-react'

import { ButtonLink } from '@/components/ui/button-link'

import { useKegiatanMendatang } from '../hooks/useKegiatanMendatang'
import { KegiatanCard } from './KegiatanCard'
import {
  CardGridSkeleton,
  PublicEmptyState,
  PublicErrorState,
  PublicLoadingLabel,
} from './PublicStates'

export function KegiatanSection({ limit = 3 }: { limit?: number }) {
  const { data, isLoading, isError, refetch } = useKegiatanMendatang(limit)
  const items = data?.items ?? []

  return (
    <section aria-labelledby="kegiatan-mendatang-heading" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            04 / Agenda
          </p>
          <h2
            id="kegiatan-mendatang-heading"
            className="mt-1 font-display text-2xl uppercase sm:text-3xl"
          >
            Kegiatan Mendatang
          </h2>
        </div>
        <ButtonLink variant="neutral" size="sm" to="/activities">
          Lihat agenda
          <ArrowRight className="size-4" aria-hidden="true" />
        </ButtonLink>
      </div>

      {isLoading ? (
        <>
          <PublicLoadingLabel label="Memuat kegiatan mendatang..." />
          <CardGridSkeleton count={limit} />
        </>
      ) : isError ? (
        <PublicErrorState
          message="Kegiatan mendatang belum dapat dimuat. Periksa koneksi lalu coba lagi."
          onRetry={() => void refetch()}
        />
      ) : items.length === 0 ? (
        <PublicEmptyState
          title="Belum ada kegiatan mendatang"
          description="Agenda kegiatan yang dibuka untuk publik akan tampil di sini."
          icon={<CalendarDays className="size-5" aria-hidden="true" />}
        />
      ) : (
        <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
          {items.map((kegiatan) => (
            <KegiatanCard key={kegiatan.id} kegiatan={kegiatan} />
          ))}
        </div>
      )}
    </section>
  )
}
