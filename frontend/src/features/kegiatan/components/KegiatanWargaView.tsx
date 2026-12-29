import { useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { ChevronLeft, ChevronRight, Eye } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ButtonLink } from '@/components/ui/button-link'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { formatTanggal, formatWaktu } from '@/lib/format'

import { useKegiatanList } from '../hooks/useKegiatanList'
import { KehadiranStatusBadge } from './KehadiranStatusBadge'

const PER_PAGE = 10

export function KegiatanWargaView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const { items, meta, isLoading, isFetching, error, refetch } = useKegiatanList({
    page,
    perPage: PER_PAGE,
  })

  const setPage = useCallback(
    (nextPage: number) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous)
          if (nextPage <= 1) next.delete('page')
          else next.set('page', String(nextPage))
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const totalPages = Math.max(1, Math.ceil(meta.total / PER_PAGE))

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Layanan & Kegiatan
          </p>
          <PixelHeading as="h1" size="lg">
            Kegiatan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Lihat kegiatan asrama dan status kehadiran Anda. Tampilan ini hanya baca.
          </p>
        </div>
        {activeAsrama ? <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge> : null}
      </header>

      {isLoading ? (
        <LoadingState label="Memuat kegiatan…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada kegiatan</EmptyTitle>
            <EmptyDescription>
              Belum ada kegiatan yang dijadwalkan untuk asrama aktif Anda.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <ul className="flex flex-col gap-4">
          {items.map((item) => (
            <li
              key={item.id}
              className="flex flex-col gap-4 rounded-base border-2 border-border bg-card p-4 shadow-shadow sm:flex-row sm:items-start sm:justify-between"
            >
              <div className="flex min-w-0 flex-col gap-2">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="text-base font-bold">{item.nama}</h2>
                  <KehadiranStatusBadge status={item.kehadiran_saya ?? null} />
                </div>
                <p className="text-sm text-muted-foreground">
                  {formatTanggal(item.tanggal)} ·{' '}
                  {formatWaktu(item.waktu_mulai, item.waktu_selesai)}
                </p>
                <p className="text-sm text-muted-foreground">
                  {item.lokasi || 'Lokasi belum diisi'}
                </p>
                {item.deskripsi ? (
                  <p className="max-w-2xl text-sm whitespace-pre-line">{item.deskripsi}</p>
                ) : null}
              </div>
              <ButtonLink
                to={`/activity-attendance/${item.id}`}
                variant="outline"
                size="sm"
                className="w-fit shrink-0"
                aria-label={`Lihat detail kegiatan ${item.nama}`}
              >
                <Eye aria-hidden="true" />
                Lihat detail
              </ButtonLink>
            </li>
          ))}
        </ul>
      )}

      {!isLoading && !error && meta.total > 0 ? (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-xs text-muted-foreground">
            Menampilkan {Math.min((page - 1) * PER_PAGE + 1, meta.total)}–
            {Math.min(page * PER_PAGE, meta.total)} dari {meta.total} data
          </p>
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setPage(page - 1)}
              disabled={page <= 1}
            >
              <ChevronLeft aria-hidden="true" />
              Sebelumnya
            </Button>
            <span className="text-xs font-semibold">
              {page} / {totalPages}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setPage(page + 1)}
              disabled={page >= totalPages}
            >
              Berikutnya
              <ChevronRight aria-hidden="true" />
            </Button>
          </div>
        </div>
      ) : null}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}
    </div>
  )
}
