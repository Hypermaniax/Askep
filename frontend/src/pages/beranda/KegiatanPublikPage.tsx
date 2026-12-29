import { CalendarDays } from 'lucide-react'
import { useSearchParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { ButtonLink } from '@/components/ui/button-link'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { KegiatanCard } from '@/features/beranda/components/KegiatanCard'
import {
  CardGridSkeleton,
  PublicEmptyState,
  PublicErrorState,
  PublicLoadingLabel,
} from '@/features/beranda/components/PublicStates'
import { PublicPagination } from '@/features/beranda/components/PublicPagination'
import { useKegiatanPublikList } from '@/features/beranda/hooks/useKegiatanPublikList'
import { usePageMeta } from '@/hooks/usePageMeta'

const PER_PAGE = 6

function parsePage(value: string | null): number {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 1
}

export function KegiatanPublikPage() {
  usePageMeta({
    title: 'Agenda Kegiatan — Askep',
    description: 'Agenda kegiatan mendatang dari asrama di Askep.',
  })

  const [searchParams, setSearchParams] = useSearchParams()
  const page = parsePage(searchParams.get('page'))
  const { data, isLoading, isError, refetch } = useKegiatanPublikList({
    page,
    per_page: PER_PAGE,
  })
  const items = data?.items ?? []
  const total = data?.meta.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / PER_PAGE))

  function buildPageHref(targetPage: number): string {
    const next = new URLSearchParams(searchParams)
    next.set('page', String(targetPage))
    return `/activities?${next.toString()}`
  }

  function resetPage() {
    setSearchParams(new URLSearchParams())
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">Agenda</p>
        <PixelHeading as="h1" size="lg">
          Agenda Kegiatan
        </PixelHeading>
        <p className="max-w-2xl text-muted-foreground">
          Kegiatan mendatang yang dibuka untuk publik oleh asrama di Askep.
        </p>
      </div>

      {isLoading ? (
        <>
          <PublicLoadingLabel label="Memuat agenda kegiatan..." />
          <CardGridSkeleton count={6} />
        </>
      ) : isError ? (
        <PublicErrorState
          message="Agenda kegiatan belum dapat dimuat. Periksa koneksi lalu coba lagi."
          onRetry={() => void refetch()}
        />
      ) : items.length === 0 ? (
        <PublicEmptyState
          title={page > 1 ? 'Halaman ini tidak memiliki kegiatan' : 'Belum ada kegiatan mendatang'}
          description="Agenda kegiatan yang dibuka untuk publik akan tampil di sini."
          icon={<CalendarDays className="size-5" aria-hidden="true" />}
          action={
            page > 1 ? (
              <Button variant="neutral" size="sm" onClick={resetPage}>
                Kembali ke halaman pertama
              </Button>
            ) : (
              <ButtonLink variant="neutral" size="sm" to="/">
                Kembali ke beranda
              </ButtonLink>
            )
          }
        />
      ) : (
        <>
          <p className="text-sm text-muted-foreground" role="status">
            Menampilkan {items.length} dari {total} kegiatan
            {page > 1 ? ` · halaman ${page}` : ''}
          </p>
          <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
            {items.map((kegiatan) => (
              <KegiatanCard key={kegiatan.id} kegiatan={kegiatan} />
            ))}
          </div>
          <PublicPagination page={page} totalPages={totalPages} buildHref={buildPageHref} />
        </>
      )}
    </div>
  )
}
