import { Search } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

import { TAGIHAN_STATUSES, type PembayaranSummary, type Tagihan, type TagihanStatus } from '../api'
import { TAGIHAN_FILTER_OPTIONS } from '../constants'
import { useKeuanganActions } from '../hooks/useKeuanganActions'
import { useTagihanList } from '../hooks/useTagihanList'
import { describeKeuanganError } from '../utils'
import { TagihanDetailDialog } from './TagihanDetailDialog'
import { TagihanTable } from './TagihanTable'

const PER_PAGE = 10

function parseStatus(value: string | null): TagihanStatus | '' {
  return value && (TAGIHAN_STATUSES as readonly string[]).includes(value)
    ? (value as TagihanStatus)
    : ''
}

export function TagihanManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()
  const { canView } = usePermissions()
  const { isSuperAdmin } = useAuth()

  const status = parseStatus(searchParams.get('status'))
  const periodeParam = searchParams.get('periode') ?? ''
  const wargaParam = searchParams.get('warga') ?? ''
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [periodeInput, setPeriodeInput] = useState(periodeParam)
  const [wargaInput, setWargaInput] = useState(wargaParam)
  const debouncedPeriode = useDebounce(periodeInput, 350)
  const debouncedWarga = useDebounce(wargaInput, 350)

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = useTagihanList({
    status,
    periode: debouncedPeriode,
    warga: debouncedWarga,
    page,
    perPage: PER_PAGE,
  })
  const { downloadBukti } = useKeuanganActions()

  const [detail, setDetail] = useState<Tagihan | null>(null)
  const canViewPembayaran = isSuperAdmin || canView('keuangan.pembayaran')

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
    const changes: Record<string, string | null> = {}
    if (debouncedPeriode.trim() !== periodeParam) {
      changes.periode = debouncedPeriode.trim() || null
    }
    if (debouncedWarga.trim() !== wargaParam) {
      changes.warga = debouncedWarga.trim() || null
    }
    if (Object.keys(changes).length === 0) return
    updateParams({ ...changes, page: null })
  }, [debouncedPeriode, debouncedWarga, periodeParam, wargaParam, updateParams])

  const handleOpenDetail = useCallback((item: Tagihan) => {
    setDetail(item)
  }, [])

  const handleDownload = (pembayaran: PembayaranSummary) => {
    downloadBukti.mutate(pembayaran)
  }

  const downloadingId = downloadBukti.isPending ? (downloadBukti.variables?.id ?? null) : null
  const downloadError = downloadBukti.error
    ? describeKeuanganError(
        downloadBukti.error,
        'Bukti pembayaran gagal diunduh. Coba lagi.',
        'upload',
      )
    : null

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Keuangan</p>
          <PixelHeading as="h1" size="lg">
            Tagihan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Pantau tagihan iuran warga, filter berdasarkan status, periode, atau nama warga.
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
            Daftar menampilkan tagihan seluruh asrama. Pilih asrama aktif di header untuk
            memverifikasi pembayaran di halaman Pembayaran.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-3 lg:flex-row lg:items-end">
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="tagihan-status">Filter status</Label>
          <NativeSelect
            id="tagihan-status"
            value={status}
            onChange={(event) => updateParams({ status: event.target.value || null, page: null })}
          >
            {TAGIHAN_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="tagihan-periode">Filter periode</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="tagihan-periode"
              type="search"
              value={periodeInput}
              onChange={(event) => setPeriodeInput(event.target.value)}
              placeholder="Contoh: 2026-12"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="tagihan-warga">Cari warga</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="tagihan-warga"
              type="search"
              value={wargaInput}
              onChange={(event) => setWargaInput(event.target.value)}
              placeholder="Nama atau email warga…"
              className="pl-9"
            />
          </div>
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat tagihan…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <TagihanTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onOpenDetail={handleOpenDetail}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {detail ? (
        <TagihanDetailDialog
          key={detail.id}
          tagihan={detail}
          open
          onOpenChange={(open) => {
            if (!open) {
              setDetail(null)
              downloadBukti.reset()
            }
          }}
          canViewPembayaran={canViewPembayaran}
          onDownload={handleDownload}
          downloadingId={downloadingId}
          downloadError={downloadError}
        />
      ) : null}
    </div>
  )
}
