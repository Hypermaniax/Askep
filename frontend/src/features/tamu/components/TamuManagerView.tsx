import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'

import type { Tamu } from '../api'
import { TAMU_PER_PAGE, parseTanggalFilter } from '../constants'
import { useTamuList } from '../hooks/useTamuList'
import { TamuCheckOutDialog } from './TamuCheckOutDialog'
import { TamuFormDialog } from './TamuFormDialog'
import { TamuTable } from './TamuTable'

export function TamuManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId } = useActiveAsrama()
  const { canManage } = usePermissions()

  const tanggalDari = parseTanggalFilter(searchParams.get('tanggal_dari'))
  const tanggalSampai = parseTanggalFilter(searchParams.get('tanggal_sampai'))
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1
  const rangeError =
    tanggalDari && tanggalSampai && tanggalSampai < tanggalDari
      ? 'Tanggal akhir tidak boleh sebelum tanggal awal.'
      : null

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = useTamuList({
    tanggal_dari: tanggalDari || undefined,
    tanggal_sampai: tanggalSampai || undefined,
    page,
    perPage: TAMU_PER_PAGE,
    enabled: !rangeError,
  })

  const [formOpen, setFormOpen] = useState(false)
  const [checkOutTarget, setCheckOutTarget] = useState<Tamu | null>(null)

  const canWrite = canManage('buku_tamu') && !allAsrama && Boolean(activeAsramaId)

  const updateParams = useCallback(
    (changes: Record<string, string | null>) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous)
          for (const [key, value] of Object.entries(changes)) {
            if (value === null || value === '') next.delete(key)
            else next.set(key, value)
          }
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const openCheckOut = useCallback((item: Tamu) => setCheckOutTarget(item), [])
  const closeCheckOut = useCallback(() => setCheckOutTarget(null), [])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Data Asrama
          </p>
          <PixelHeading as="h1" size="lg">
            Buku Tamu
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Catat tamu yang mengunjungi asrama, lengkapi jam keluar, dan saring kunjungan
            berdasarkan tanggal.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
          {canWrite ? (
            <Button type="button" onClick={() => setFormOpen(true)}>
              <Plus aria-hidden="true" />
              Catat tamu
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan tamu seluruh asrama. Pilih asrama aktif di header untuk mencatat tamu
            atau mengisi jam keluar.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar tamu. Aksi catat tamu dan isi jam keluar disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] sm:items-end">
        <div className="flex flex-col gap-2">
          <Label htmlFor="tamu-tanggal-dari">Dari tanggal</Label>
          <Input
            id="tamu-tanggal-dari"
            type="date"
            value={tanggalDari}
            onChange={(event) =>
              updateParams({ tanggal_dari: event.target.value || null, page: null })
            }
          />
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor="tamu-tanggal-sampai">Sampai tanggal</Label>
          <Input
            id="tamu-tanggal-sampai"
            type="date"
            value={tanggalSampai}
            onChange={(event) =>
              updateParams({ tanggal_sampai: event.target.value || null, page: null })
            }
          />
        </div>
        {tanggalDari || tanggalSampai ? (
          <Button
            type="button"
            variant="outline"
            onClick={() => updateParams({ tanggal_dari: null, tanggal_sampai: null, page: null })}
          >
            Reset filter
          </Button>
        ) : null}
      </div>

      {rangeError ? (
        <Alert variant="destructive">
          <AlertTitle>Filter tanggal tidak valid</AlertTitle>
          <AlertDescription>{rangeError}</AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat buku tamu…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <TamuTable
          items={items}
          meta={meta}
          page={page}
          perPage={TAMU_PER_PAGE}
          canWrite={canWrite}
          showAsrama={allAsrama}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onCheckOut={openCheckOut}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {formOpen ? (
        <TamuFormDialog open onOpenChange={(open) => (!open ? setFormOpen(false) : undefined)} />
      ) : null}

      {checkOutTarget ? (
        <TamuCheckOutDialog
          key={checkOutTarget.id}
          tamu={checkOutTarget}
          open
          onOpenChange={(open) => (!open ? closeCheckOut() : undefined)}
        />
      ) : null}
    </div>
  )
}
