import { Search } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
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
import { formatRupiah } from '@/lib/format'

import { PEMBAYARAN_STATUSES, type Pembayaran, type PembayaranStatus } from '../api'
import { PEMBAYARAN_FILTER_OPTIONS } from '../constants'
import { useKeuanganActions } from '../hooks/useKeuanganActions'
import { usePembayaranList } from '../hooks/usePembayaranList'
import { describeKeuanganError } from '../utils'
import { PembayaranDetailDialog } from './PembayaranDetailDialog'
import { PembayaranTable } from './PembayaranTable'
import { RejectPembayaranDialog } from './RejectPembayaranDialog'

const PER_PAGE = 10

function parseStatus(value: string | null): PembayaranStatus {
  return value && (PEMBAYARAN_STATUSES as readonly string[]).includes(value)
    ? (value as PembayaranStatus)
    : 'pending'
}

export function PembayaranManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()

  const status = parseStatus(searchParams.get('status'))
  const periodeParam = searchParams.get('periode') ?? ''
  const wargaParam = searchParams.get('warga') ?? ''
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [periodeInput, setPeriodeInput] = useState(periodeParam)
  const [wargaInput, setWargaInput] = useState(wargaParam)
  const debouncedPeriode = useDebounce(periodeInput, 350)
  const debouncedWarga = useDebounce(wargaInput, 350)

  const { items, meta, isLoading, isFetching, error, refetch } = usePembayaranList({
    status,
    periode: debouncedPeriode,
    warga: debouncedWarga,
    page,
    perPage: PER_PAGE,
  })
  const { verify, reject, downloadBukti } = useKeuanganActions()

  const [detail, setDetail] = useState<Pembayaran | null>(null)
  const [verifyTarget, setVerifyTarget] = useState<Pembayaran | null>(null)
  const [rejectTarget, setRejectTarget] = useState<Pembayaran | null>(null)
  const [successMessage, setSuccessMessage] = useState<string | null>(null)

  const canDecide = canManage('keuangan.pembayaran') && !allAsrama && Boolean(activeAsramaId)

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

  const openDetail = useCallback(
    (item: Pembayaran) => {
      downloadBukti.reset()
      setDetail(item)
    },
    [downloadBukti],
  )

  const openVerify = (item: Pembayaran) => {
    setDetail(null)
    verify.reset()
    setVerifyTarget(item)
  }

  const openReject = (item: Pembayaran) => {
    setDetail(null)
    reject.reset()
    setRejectTarget(item)
  }

  const handleConfirmVerify = async () => {
    if (!verifyTarget) return
    try {
      await verify.mutateAsync(verifyTarget.id)
      setVerifyTarget(null)
      setSuccessMessage(
        `Pembayaran ${verifyTarget.user_nama} periode ${verifyTarget.periode} berhasil diverifikasi dan tagihan menjadi lunas.`,
      )
    } catch {
      return
    }
  }

  const handleReject = async (catatan: string) => {
    if (!rejectTarget) return
    await reject.mutateAsync({ id: rejectTarget.id, catatan })
    setSuccessMessage(
      `Pembayaran ${rejectTarget.user_nama} periode ${rejectTarget.periode} ditolak. Tagihan kembali belum lunas.`,
    )
    setRejectTarget(null)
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
            Pembayaran
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Periksa bukti pembayaran warga lalu verifikasi untuk menandai tagihan lunas atau tolak
            dengan catatan.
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

      {successMessage ? (
        <Alert>
          <AlertTitle>Pembayaran diproses</AlertTitle>
          <AlertDescription>{successMessage}</AlertDescription>
        </Alert>
      ) : null}

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan pembayaran seluruh asrama. Pilih asrama aktif di header untuk
            memverifikasi atau menolak pembayaran.
          </AlertDescription>
        </Alert>
      ) : !canManage('keuangan.pembayaran') ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat detail dan mengunduh bukti pembayaran. Aksi verifikasi dan
            tolak disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-3 lg:flex-row lg:items-end">
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="pembayaran-status">Filter status</Label>
          <NativeSelect
            id="pembayaran-status"
            value={status}
            onChange={(event) =>
              updateParams({
                status: event.target.value === 'pending' ? null : event.target.value,
                page: null,
              })
            }
          >
            {PEMBAYARAN_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="pembayaran-periode">Filter periode</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="pembayaran-periode"
              type="search"
              value={periodeInput}
              onChange={(event) => setPeriodeInput(event.target.value)}
              placeholder="Contoh: 2026-12"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 lg:max-w-xs lg:flex-1">
          <Label htmlFor="pembayaran-warga">Cari warga</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="pembayaran-warga"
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
        <LoadingState label="Memuat pembayaran…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <PembayaranTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onOpenDetail={openDetail}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {detail ? (
        <PembayaranDetailDialog
          key={detail.id}
          pembayaran={detail}
          open
          onOpenChange={(open) => {
            if (!open) {
              setDetail(null)
              downloadBukti.reset()
            }
          }}
          canDecide={canDecide}
          onVerify={openVerify}
          onReject={openReject}
          onDownload={(item) => downloadBukti.mutate(item)}
          downloadingId={downloadingId}
          downloadError={downloadError}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(verifyTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setVerifyTarget(null)
            verify.reset()
          }
        }}
        title="Verifikasi pembayaran?"
        description={
          verifyTarget
            ? `Pembayaran ${formatRupiah(verifyTarget.nominal)} dari ${verifyTarget.user_nama} untuk periode ${verifyTarget.periode} akan diterima dan tagihan ditandai lunas.`
            : ''
        }
        confirmLabel="Verifikasi pembayaran"
        onConfirm={() => void handleConfirmVerify()}
        isPending={verify.isPending}
        errorMessage={
          verify.error
            ? describeKeuanganError(
                verify.error,
                'Pembayaran gagal diverifikasi. Coba lagi.',
                'verify',
              )
            : null
        }
      />

      {rejectTarget ? (
        <RejectPembayaranDialog
          key={rejectTarget.id}
          pembayaran={rejectTarget}
          open
          onOpenChange={(open) => {
            if (!open) {
              setRejectTarget(null)
              reject.reset()
            }
          }}
          isPending={reject.isPending}
          onSubmit={handleReject}
        />
      ) : null}
    </div>
  )
}
