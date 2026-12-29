import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'
import { describeApiError } from '@/lib/api-errors'

import { PENDAFTARAN_STATUSES, type Pendaftaran, type PendaftaranStatus } from '../api'
import { PENDAFTARAN_FILTER_OPTIONS } from '../constants'
import { usePendaftaranActions } from '../hooks/usePendaftaranActions'
import { usePendaftaranList } from '../hooks/usePendaftaranList'
import { PendaftaranDetailDialog } from './PendaftaranDetailDialog'
import { PendaftaranTable } from './PendaftaranTable'
import { RejectPendaftaranDialog } from './RejectPendaftaranDialog'

const PER_PAGE = 10

function parseStatus(value: string | null): PendaftaranStatus | '' {
  return value && (PENDAFTARAN_STATUSES as readonly string[]).includes(value)
    ? (value as PendaftaranStatus)
    : ''
}

export function PendaftaranManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()

  const status = parseStatus(searchParams.get('status'))
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const { items, meta, allAsrama, activeAsramaId, isLoading, isFetching, error, refetch } =
    usePendaftaranList({ status, page, perPage: PER_PAGE })
  const { approve, reject, downloadDokumen } = usePendaftaranActions()

  const [detail, setDetail] = useState<Pendaftaran | null>(null)
  const [approveTarget, setApproveTarget] = useState<Pendaftaran | null>(null)
  const [rejectTarget, setRejectTarget] = useState<Pendaftaran | null>(null)

  const canDecide = canManage('pendaftaran') && !allAsrama && Boolean(activeAsramaId)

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

  const handleStatusChange = (value: string) => {
    updateParams({ status: value || null, page: null })
  }

  const handlePageChange = (nextPage: number) => {
    updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
  }

  const handleOpenDetail = useCallback((item: Pendaftaran) => {
    setDetail(item)
  }, [])

  const closeDetail = (open: boolean) => {
    if (open) return
    setDetail(null)
    downloadDokumen.reset()
  }

  const handleApproveClick = (item: Pendaftaran) => {
    setDetail(null)
    approve.reset()
    setApproveTarget(item)
  }

  const handleRejectClick = (item: Pendaftaran) => {
    setDetail(null)
    reject.reset()
    setRejectTarget(item)
  }

  const handleConfirmApprove = async () => {
    if (!approveTarget) return
    try {
      await approve.mutateAsync(approveTarget.id)
      setApproveTarget(null)
    } catch {
      return
    }
  }

  const handleConfirmReject = async (alasan: string) => {
    if (!rejectTarget) return
    await reject.mutateAsync({ id: rejectTarget.id, alasan })
    setRejectTarget(null)
  }

  const downloadingId = downloadDokumen.isPending ? (downloadDokumen.variables?.id ?? null) : null
  const downloadError = downloadDokumen.error
    ? describeApiError(downloadDokumen.error, 'Dokumen gagal diunduh. Coba lagi.')
    : null

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Data Asrama
          </p>
          <PixelHeading as="h1" size="lg">
            Pendaftaran warga
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Tinjau pendaftaran calon warga, periksa dokumen, lalu setujui atau tolak dengan alasan.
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
            Daftar menampilkan pendaftaran seluruh asrama. Pilih asrama aktif di header untuk
            menyetujui atau menolak pendaftaran.
          </AlertDescription>
        </Alert>
      ) : !canManage('pendaftaran') ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat detail pendaftaran. Aksi setujui dan tolak disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-2 sm:max-w-xs">
        <Label htmlFor="pendaftaran-status">Filter status</Label>
        <NativeSelect
          id="pendaftaran-status"
          value={status}
          onChange={(event) => handleStatusChange(event.target.value)}
        >
          {PENDAFTARAN_FILTER_OPTIONS.map((option) => (
            <NativeSelectOption key={option.value || 'all'} value={option.value}>
              {option.label}
            </NativeSelectOption>
          ))}
        </NativeSelect>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat pendaftaran…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <PendaftaranTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          onPageChange={handlePageChange}
          onOpenDetail={handleOpenDetail}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {detail ? (
        <PendaftaranDetailDialog
          key={detail.id}
          item={detail}
          open
          onOpenChange={closeDetail}
          canDecide={canDecide}
          onApprove={handleApproveClick}
          onReject={handleRejectClick}
          onDownload={(dokumen) => downloadDokumen.mutate(dokumen)}
          downloadingId={downloadingId}
          downloadError={downloadError}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(approveTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setApproveTarget(null)
            approve.reset()
          }
        }}
        title="Setujui pendaftaran?"
        description={
          approveTarget
            ? `Pendaftaran ${approveTarget.user_nama} ke ${approveTarget.asrama_nama} akan disetujui. Sistem menambahkan penghuni aktif dan role Warga di asrama tujuan.`
            : ''
        }
        confirmLabel="Setujui pendaftaran"
        onConfirm={() => void handleConfirmApprove()}
        isPending={approve.isPending}
        errorMessage={
          approve.error
            ? describeApiError(approve.error, 'Pendaftaran gagal disetujui. Coba lagi.')
            : null
        }
      />

      {rejectTarget ? (
        <RejectPendaftaranDialog
          key={rejectTarget.id}
          item={rejectTarget}
          open
          onOpenChange={(open) => {
            if (!open) {
              setRejectTarget(null)
              reject.reset()
            }
          }}
          isPending={reject.isPending}
          onSubmit={handleConfirmReject}
        />
      ) : null}
    </div>
  )
}
