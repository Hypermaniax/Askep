import { Search } from 'lucide-react'
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { usePermissions } from '@/hooks/usePermissions'

import { WARGA_STATUSES, type WargaDetail, type WargaStatus } from '../api'
import { WARGA_FILTER_OPTIONS } from '../constants'
import { useWargaActions } from '../hooks/useWargaActions'
import { useWargaList } from '../hooks/useWargaList'
import type { KamarOption } from '../types'
import { describeWargaError } from '../utils'
import { PindahKamarDialog } from './PindahKamarDialog'
import { TempatKamarDialog } from './TempatKamarDialog'
import { WargaDetailDialog } from './WargaDetailDialog'
import { WargaTable } from './WargaTable'

const PER_PAGE = 10

function parseStatus(value: string | null): WargaStatus | '' {
  return value && (WARGA_STATUSES as readonly string[]).includes(value)
    ? (value as WargaStatus)
    : ''
}

type WargaManagerViewProps = {
  kamars: KamarOption[]
  kamarsLoading: boolean
  kamarsError: unknown
  onRetryKamars: () => void
  renderDataActions?: (filters: {
    status: WargaStatus | ''
    kamarId: string
    q: string
  }) => ReactNode
}

export function WargaManagerView({
  kamars,
  kamarsLoading,
  kamarsError,
  onRetryKamars,
  renderDataActions,
}: WargaManagerViewProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()

  const qParam = searchParams.get('q') ?? ''
  const status = parseStatus(searchParams.get('status'))
  const kamarId = searchParams.get('kamar_id') ?? ''
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [search, setSearch] = useState(qParam)
  const debouncedSearch = useDebounce(search, 300)

  const { items, meta, allAsrama, activeAsramaId, isLoading, isFetching, error, refetch } =
    useWargaList({
      status,
      kamarId,
      q: debouncedSearch,
      page,
      perPage: PER_PAGE,
    })
  const { checkOut } = useWargaActions()

  const [detailId, setDetailId] = useState<string | null>(null)
  const [placeTarget, setPlaceTarget] = useState<WargaDetail | null>(null)
  const [moveTarget, setMoveTarget] = useState<WargaDetail | null>(null)
  const [checkoutTarget, setCheckoutTarget] = useState<WargaDetail | null>(null)

  const canWrite = canManage('data_warga') && !allAsrama && Boolean(activeAsramaId)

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

  useEffect(() => {
    if (debouncedSearch === qParam) return
    updateParams({ q: debouncedSearch.trim() || null, page: null })
  }, [debouncedSearch, qParam, updateParams])

  const openDetail = useCallback((id: string) => setDetailId(id), [])

  const closeDetail = (open: boolean) => {
    if (!open) setDetailId(null)
  }

  const handlePlaceClick = (warga: WargaDetail) => {
    setDetailId(null)
    setPlaceTarget(warga)
  }

  const handleMoveClick = (warga: WargaDetail) => {
    setDetailId(null)
    setMoveTarget(warga)
  }

  const handleCheckoutClick = (warga: WargaDetail) => {
    setDetailId(null)
    checkOut.reset()
    setCheckoutTarget(warga)
  }

  const handleConfirmCheckout = async () => {
    if (!checkoutTarget) return
    try {
      await checkOut.mutateAsync(checkoutTarget.id)
      setCheckoutTarget(null)
    } catch {
      return
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Data Asrama
          </p>
          <PixelHeading as="h1" size="lg">
            Data Warga
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Lihat penghuni asrama, tempatkan kamar, pindahkan dengan alasan, dan check-out warga.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan warga seluruh asrama. Pilih asrama aktif di header untuk menempatkan,
            memindahkan, check-out, mengimpor, atau mengekspor warga.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat detail warga dan riwayat mutasi. Aksi penempatan, pindah kamar,
            dan check-out disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      {renderDataActions?.({ status, kamarId, q: qParam })}

      <div className="flex flex-col gap-3 lg:flex-row lg:items-end">
        <div className="flex flex-col gap-2 lg:max-w-sm lg:flex-1">
          <Label htmlFor="warga-search">Cari warga</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="warga-search"
              type="search"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Cari nama atau email…"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="warga-status">Filter status</Label>
          <NativeSelect
            id="warga-status"
            value={status}
            onChange={(event) => updateParams({ status: event.target.value || null, page: null })}
          >
            {WARGA_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="warga-kamar">Filter kamar</Label>
          <NativeSelect
            id="warga-kamar"
            value={kamarId}
            disabled={kamarsLoading}
            onChange={(event) => updateParams({ kamar_id: event.target.value || null, page: null })}
          >
            <NativeSelectOption value="">Semua kamar</NativeSelectOption>
            {kamars.map((kamar) => (
              <NativeSelectOption key={kamar.id} value={kamar.id}>
                {kamar.kode}
                {kamar.is_active ? '' : ' (nonaktif)'}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat data warga…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <WargaTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onOpenDetail={(item) => openDetail(item.id)}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {detailId ? (
        <WargaDetailDialog
          key={detailId}
          wargaId={detailId}
          open
          onOpenChange={closeDetail}
          canWrite={canWrite}
          onPlace={handlePlaceClick}
          onMove={handleMoveClick}
          onCheckOut={handleCheckoutClick}
          errorMessage={
            checkOut.error
              ? describeWargaError(
                  checkOut.error,
                  'Warga gagal di-check-out. Coba lagi.',
                  'check-out',
                )
              : null
          }
        />
      ) : null}

      {placeTarget ? (
        <TempatKamarDialog
          key={placeTarget.id}
          warga={{
            id: placeTarget.id,
            nama: placeTarget.nama,
            kamar_kode: placeTarget.kamar_kode,
          }}
          kamars={kamars}
          kamarsLoading={kamarsLoading}
          kamarsError={kamarsError}
          onRetryKamars={onRetryKamars}
          open
          onOpenChange={(open) => {
            if (!open) setPlaceTarget(null)
          }}
        />
      ) : null}

      {moveTarget && moveTarget.kamar_id ? (
        <PindahKamarDialog
          key={moveTarget.id}
          warga={{
            id: moveTarget.id,
            nama: moveTarget.nama,
            kamar_id: moveTarget.kamar_id,
            kamar_kode: moveTarget.kamar_kode,
          }}
          kamars={kamars}
          kamarsLoading={kamarsLoading}
          kamarsError={kamarsError}
          onRetryKamars={onRetryKamars}
          open
          onOpenChange={(open) => {
            if (!open) setMoveTarget(null)
          }}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(checkoutTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setCheckoutTarget(null)
            checkOut.reset()
          }
        }}
        title="Check-out warga?"
        description={
          checkoutTarget
            ? `${checkoutTarget.nama} akan check-out dari kamar ${checkoutTarget.kamar_kode || '-'}. Status penghuni menjadi keluar dan slot kamar dilepas.`
            : ''
        }
        confirmLabel="Check-out warga"
        onConfirm={() => void handleConfirmCheckout()}
        isPending={checkOut.isPending}
        errorMessage={
          checkOut.error
            ? describeWargaError(
                checkOut.error,
                'Warga gagal di-check-out. Coba lagi.',
                'check-out',
              )
            : null
        }
      />
    </div>
  )
}
