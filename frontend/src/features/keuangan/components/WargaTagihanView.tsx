import { Search } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { formatTanggal, formatRupiah } from '@/lib/format'

import type { PembayaranSummary, Tagihan } from '../api'
import { useKeuanganActions } from '../hooks/useKeuanganActions'
import { useTagihanList } from '../hooks/useTagihanList'
import { describeKeuanganError } from '../utils'
import { TagihanPembayaranList } from './TagihanPembayaranList'
import { TagihanStatusBadge } from './TagihanStatusBadge'
import { UploadBuktiDialog } from './UploadBuktiDialog'

const PER_PAGE = 10

export function WargaTagihanView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()
  const periodeParam = searchParams.get('periode') ?? ''
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [periodeInput, setPeriodeInput] = useState(periodeParam)
  const debouncedPeriode = useDebounce(periodeInput, 350)

  const { items, meta, isLoading, isFetching, error, refetch } = useTagihanList({
    periode: debouncedPeriode,
    page,
    perPage: PER_PAGE,
  })
  const { downloadBukti } = useKeuanganActions()

  const [uploadTarget, setUploadTarget] = useState<Tagihan | null>(null)
  const [successMessage, setSuccessMessage] = useState<string | null>(null)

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
    if (debouncedPeriode === periodeParam) return
    updateParams({ periode: debouncedPeriode.trim() || null, page: null })
  }, [debouncedPeriode, periodeParam, updateParams])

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

  const totalPages = Math.max(1, Math.ceil(meta.total / PER_PAGE))
  const start = meta.total === 0 ? 0 : (page - 1) * PER_PAGE + 1
  const end = Math.min(meta.total, page * PER_PAGE)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Keuangan</p>
          <PixelHeading as="h1" size="lg">
            Tagihan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Lihat tagihan iuran asrama, unggah bukti pembayaran, dan pantau hasil verifikasinya.
          </p>
        </div>
        {activeAsrama ? <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge> : null}
      </header>

      {successMessage ? (
        <Alert>
          <AlertTitle>Bukti pembayaran terkirim</AlertTitle>
          <AlertDescription>{successMessage}</AlertDescription>
        </Alert>
      ) : null}
      {downloadError ? (
        <Alert variant="destructive">
          <AlertTitle>Gagal mengunduh bukti</AlertTitle>
          <AlertDescription>{downloadError}</AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-2 sm:max-w-xs">
        <Label htmlFor="tagihan-periode-warga">Filter periode</Label>
        <div className="relative">
          <Search
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="tagihan-periode-warga"
            type="search"
            value={periodeInput}
            onChange={(event) => setPeriodeInput(event.target.value)}
            placeholder="Contoh: 2026-12"
            className="pl-9"
          />
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat tagihan…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada tagihan</EmptyTitle>
            <EmptyDescription>
              {debouncedPeriode
                ? 'Tidak ada tagihan pada periode yang dipilih.'
                : 'Tagihan iuran asrama Anda akan muncul di sini setelah dibuat pengelola.'}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <>
          <ul className="flex flex-col gap-4">
            {items.map((tagihan) => {
              const hasPending = tagihan.pembayaran.some((item) => item.status === 'pending')
              const canUpload = tagihan.status === 'unpaid' && !hasPending
              return (
                <li
                  key={tagihan.id}
                  className="flex flex-col gap-4 rounded-base border-2 border-border bg-card p-4 shadow-shadow sm:p-5"
                >
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                      <p className="font-display text-xs tracking-[0.12em] text-primary uppercase">
                        Periode {tagihan.periode}
                      </p>
                      <p className="mt-1 text-xl font-bold">{formatRupiah(tagihan.nominal)}</p>
                      <p className="text-sm text-muted-foreground">
                        Jatuh tempo {formatTanggal(tagihan.jatuh_tempo)}
                      </p>
                    </div>
                    <TagihanStatusBadge status={tagihan.status} />
                  </div>

                  {tagihan.status === 'pending_verification' ? (
                    <Alert>
                      <AlertTitle>Menunggu verifikasi</AlertTitle>
                      <AlertDescription>
                        Bukti pembayaran Anda sedang diperiksa pengelola asrama. Anda dapat
                        mengunggah ulang jika pembayaran ditolak.
                      </AlertDescription>
                    </Alert>
                  ) : null}
                  {tagihan.status === 'paid' ? (
                    <Alert>
                      <AlertTitle>Tagihan lunas</AlertTitle>
                      <AlertDescription>
                        Pembayaran telah diverifikasi pengelola asrama.
                      </AlertDescription>
                    </Alert>
                  ) : null}

                  <section>
                    <h2 className="mb-2 text-sm font-semibold">Riwayat pembayaran</h2>
                    <TagihanPembayaranList
                      pembayaran={tagihan.pembayaran}
                      allowDownload
                      onDownload={handleDownload}
                      downloadingId={downloadingId}
                    />
                  </section>

                  {canUpload ? (
                    <div>
                      <Button
                        type="button"
                        onClick={() => {
                          setSuccessMessage(null)
                          setUploadTarget(tagihan)
                        }}
                      >
                        Upload bukti pembayaran
                      </Button>
                    </div>
                  ) : null}
                </li>
              )
            })}
          </ul>

          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted-foreground">
              Menampilkan {start}–{end} dari {meta.total} data
            </p>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => updateParams({ page: page <= 1 ? null : String(page - 1) })}
                disabled={page <= 1}
              >
                Sebelumnya
              </Button>
              <span className="text-xs font-semibold">
                {page} / {totalPages}
              </span>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => updateParams({ page: String(page + 1) })}
                disabled={page >= totalPages}
              >
                Berikutnya
              </Button>
            </div>
          </div>
        </>
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {uploadTarget ? (
        <UploadBuktiDialog
          key={uploadTarget.id}
          tagihan={uploadTarget}
          open
          onOpenChange={(open) => {
            if (!open) setUploadTarget(null)
          }}
          onSuccess={() => {
            setUploadTarget(null)
            setSuccessMessage(
              'Bukti pembayaran berhasil dikirim dan menunggu verifikasi pengelola asrama.',
            )
          }}
        />
      ) : null}
    </div>
  )
}
