import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { usePermissions } from '@/hooks/usePermissions'
import { ApiError } from '@/lib/api-client'

import type { Pengaduan } from '../api'
import { PENGADUAN_PER_PAGE, PENGADUAN_STATUS_LABEL, type PengaduanFilterField } from '../constants'
import { usePengaduanActions } from '../hooks/usePengaduanActions'
import { usePengaduanKamarOptions } from '../hooks/usePengaduanKamarOptions'
import { usePengaduanList } from '../hooks/usePengaduanList'
import type { PengaduanStatusValues } from '../schemas'
import {
  describePengaduanActionError,
  describePengaduanValidationError,
  getPengaduanServerFieldErrors,
  hasPengaduanFilter,
  parsePengaduanPage,
  readPengaduanFilterValues,
  toPengaduanFilterParams,
  validatePengaduanFilter,
} from '../utils'
import { PengaduanDetailDialog } from './PengaduanDetailDialog'
import { PengaduanFilterPanel } from './PengaduanFilterPanel'
import { PengaduanFormDialog } from './PengaduanFormDialog'
import { PengaduanStatusDialog } from './PengaduanStatusDialog'
import { PengaduanTable } from './PengaduanTable'

type StatusConfirmState = {
  pengaduan: Pengaduan
  values: PengaduanStatusValues
}

function statusConfirmCopy({ pengaduan, values }: StatusConfirmState): {
  title: string
  description: string
  confirmLabel: string
} {
  const statusChanged = pengaduan.status !== values.status
  const previousTanggapan = (pengaduan.tanggapan ?? '').trim()
  const nextTanggapan = values.tanggapan.trim()
  const tanggapanChanged = previousTanggapan !== nextTanggapan
  const oldLabel = PENGADUAN_STATUS_LABEL[pengaduan.status] ?? pengaduan.status
  const newLabel = PENGADUAN_STATUS_LABEL[values.status] ?? values.status

  if (statusChanged && tanggapanChanged) {
    return {
      title: 'Konfirmasi perubahan status?',
      description: `Status pengaduan “${pengaduan.judul}” akan diubah dari ${oldLabel} menjadi ${newLabel}. ${nextTanggapan ? 'Tanggapan baru akan disimpan.' : 'Tanggapan akan dihapus.'}`,
      confirmLabel: 'Ubah status',
    }
  }
  if (statusChanged) {
    return {
      title: 'Konfirmasi perubahan status?',
      description: `Status pengaduan “${pengaduan.judul}” akan diubah dari ${oldLabel} menjadi ${newLabel}. Tanggapan tidak berubah.`,
      confirmLabel: 'Ubah status',
    }
  }
  return {
    title: 'Konfirmasi perubahan tanggapan?',
    description: nextTanggapan
      ? `Tanggapan pengaduan “${pengaduan.judul}” akan diperbarui tanpa mengubah status (${oldLabel}).`
      : `Tanggapan pengaduan “${pengaduan.judul}” akan dihapus tanpa mengubah status (${oldLabel}).`,
    confirmLabel: nextTanggapan ? 'Simpan tanggapan' : 'Hapus tanggapan',
  }
}

function statusSuccessNotice(pengaduan: Pengaduan, values: PengaduanStatusValues): string {
  const statusChanged = pengaduan.status !== values.status
  const tanggapanChanged = (pengaduan.tanggapan ?? '').trim() !== values.tanggapan.trim()
  const newLabel = PENGADUAN_STATUS_LABEL[values.status] ?? values.status
  if (statusChanged && tanggapanChanged) {
    return `Status pengaduan “${pengaduan.judul}” berhasil diubah menjadi ${newLabel} dan tanggapan diperbarui.`
  }
  if (statusChanged) {
    return `Status pengaduan “${pengaduan.judul}” berhasil diubah menjadi ${newLabel}.`
  }
  return `Tanggapan pengaduan “${pengaduan.judul}” berhasil diperbarui.`
}

export function PengaduanManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canView, canManage } = usePermissions()

  const rawValues = readPengaduanFilterValues(searchParams)
  const validation = validatePengaduanFilter(rawValues)
  const filterParams = toPengaduanFilterParams(validation.valid ? validation.values : rawValues)
  const page = parsePengaduanPage(searchParams.get('page'))
  const kategoriValue = validation.valid ? (filterParams.kategori ?? '') : ''
  const debouncedKategori = useDebounce(kategoriValue, 300)
  const filterSettled = debouncedKategori === kategoriValue

  const canReadKamar = canView('kamar')
  const kamarOptions = usePengaduanKamarOptions(canReadKamar)

  const { items, meta, isLoading, isFetching, error, refetch } = usePengaduanList({
    ...filterParams,
    kategori: debouncedKategori || undefined,
    page,
    perPage: PENGADUAN_PER_PAGE,
    enabled: validation.valid && filterSettled,
  })
  const { updateStatus } = usePengaduanActions()

  const [formState, setFormState] = useState<{ pengaduan: Pengaduan | null } | null>(null)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [statusFormTarget, setStatusFormTarget] = useState<Pengaduan | null>(null)
  const [statusConfirm, setStatusConfirm] = useState<StatusConfirmState | null>(null)
  const [notice, setNotice] = useState<string | null>(null)

  const canWrite = canManage('pengaduan') && !allAsrama && Boolean(activeAsramaId)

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

  const handleFieldChange = useCallback(
    (field: PengaduanFilterField, value: string) => {
      updateParams({ [field]: value, page: null })
    },
    [updateParams],
  )

  const handleReset = useCallback(() => {
    updateParams({ status: null, kategori: null, kamar_id: null, page: null })
  }, [updateParams])

  const openCreate = useCallback(() => {
    setNotice(null)
    setFormState({ pengaduan: null })
  }, [])
  const closeForm = useCallback(() => setFormState(null), [])
  const handleSaved = useCallback((saved: Pengaduan, mode: 'create' | 'edit') => {
    setFormState(null)
    setNotice(
      mode === 'create'
        ? `Pengaduan “${saved.judul}” berhasil dicatat dengan status Baru.`
        : `Pengaduan “${saved.judul}” berhasil diperbarui.`,
    )
  }, [])

  const openDetail = useCallback((item: Pengaduan) => {
    setNotice(null)
    setDetailId(item.id)
  }, [])
  const closeDetail = useCallback(() => setDetailId(null), [])

  const openEdit = useCallback((item: Pengaduan) => {
    setNotice(null)
    setDetailId(null)
    setFormState({ pengaduan: item })
  }, [])

  const openStatusForm = useCallback(
    (item: Pengaduan) => {
      setNotice(null)
      setDetailId(null)
      updateStatus.reset()
      setStatusFormTarget(item)
    },
    [updateStatus],
  )
  const closeStatusForm = useCallback(() => setStatusFormTarget(null), [])

  const handleStatusReview = useCallback(
    (values: PengaduanStatusValues) => {
      if (!statusFormTarget) return
      updateStatus.reset()
      setStatusConfirm({ pengaduan: statusFormTarget, values })
      setStatusFormTarget(null)
    },
    [statusFormTarget, updateStatus],
  )

  const closeStatusConfirm = useCallback(
    (open: boolean) => {
      if (open || updateStatus.isPending) return
      setStatusConfirm(null)
      updateStatus.reset()
    },
    [updateStatus],
  )

  const handleStatusConfirm = useCallback(async () => {
    if (!statusConfirm || updateStatus.isPending) return
    try {
      await updateStatus.mutateAsync({
        id: statusConfirm.pengaduan.id,
        payload: statusConfirm.values,
      })
      setNotice(statusSuccessNotice(statusConfirm.pengaduan, statusConfirm.values))
      setStatusConfirm(null)
      updateStatus.reset()
    } catch {
      return
    }
  }, [statusConfirm, updateStatus])

  const serverFieldErrors = getPengaduanServerFieldErrors(error)
  const fieldErrors = { ...validation.errors, ...serverFieldErrors }
  const isServerValidationError = error instanceof ApiError && error.status === 422
  const confirmCopy = statusConfirm ? statusConfirmCopy(statusConfirm) : null

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Layanan & Kegiatan
          </p>
          <PixelHeading as="h1" size="lg">
            Pengaduan & Kerusakan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Catat temuan kerusakan atau keluhan penghuni, lampirkan foto, dan kelola status
            penanganannya.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
          {canWrite ? (
            <Button type="button" onClick={openCreate}>
              <Plus aria-hidden="true" />
              Catat pengaduan
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan pengaduan seluruh asrama. Pilih asrama aktif di header untuk
            menambah, mengubah, atau memperbarui status pengaduan.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar dan detail pengaduan. Aksi tambah, ubah, dan ubah status
            disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <PengaduanFilterPanel
        values={rawValues}
        errors={fieldErrors}
        hasActiveFilters={hasPengaduanFilter(rawValues)}
        kamarOptions={kamarOptions.items}
        kamarLoading={kamarOptions.isLoading}
        kamarError={canReadKamar ? kamarOptions.error : null}
        kamarDisabled={!canReadKamar}
        onRetryKamar={canReadKamar ? () => void kamarOptions.refetch() : undefined}
        onFieldChange={handleFieldChange}
        onReset={handleReset}
      />

      {!validation.valid ? (
        <Alert variant="destructive">
          <AlertTitle>Filter pengaduan tidak valid</AlertTitle>
          <AlertDescription>
            Perbaiki isian filter yang ditandai sebelum memuat pengaduan.
          </AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat pengaduan…" />
      ) : error ? (
        isServerValidationError ? (
          <Alert variant="destructive">
            <AlertTitle>Filter pengaduan tidak valid</AlertTitle>
            <AlertDescription>{describePengaduanValidationError(error)}</AlertDescription>
          </Alert>
        ) : (
          <QueryErrorState error={error} onRetry={() => void refetch()} />
        )
      ) : (
        <PengaduanTable
          items={items}
          meta={meta}
          page={page}
          perPage={PENGADUAN_PER_PAGE}
          canWrite={canWrite}
          showAsrama={allAsrama}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onViewDetail={openDetail}
          onEdit={openEdit}
          onChangeStatus={openStatusForm}
        />
      )}

      {isFetching && !isLoading && validation.valid && !error ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}
      {!filterSettled && validation.valid ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui filter…
        </p>
      ) : null}

      {notice ? (
        <Alert>
          <AlertTitle>Berhasil</AlertTitle>
          <AlertDescription>{notice}</AlertDescription>
        </Alert>
      ) : null}

      {formState ? (
        <PengaduanFormDialog
          key={formState.pengaduan?.id ?? 'new'}
          open
          pengaduan={formState.pengaduan}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
          onSaved={handleSaved}
        />
      ) : null}

      {detailId ? (
        <PengaduanDetailDialog
          key={detailId}
          id={detailId}
          open
          canWrite={canWrite}
          onOpenChange={(open) => (!open ? closeDetail() : undefined)}
          onEdit={openEdit}
          onChangeStatus={openStatusForm}
        />
      ) : null}

      {statusFormTarget ? (
        <PengaduanStatusDialog
          key={statusFormTarget.id}
          open
          pengaduan={statusFormTarget}
          onOpenChange={(open) => (!open ? closeStatusForm() : undefined)}
          onReview={handleStatusReview}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(statusConfirm)}
        onOpenChange={closeStatusConfirm}
        title={confirmCopy?.title ?? ''}
        description={confirmCopy?.description ?? ''}
        confirmLabel={confirmCopy?.confirmLabel ?? 'Simpan'}
        onConfirm={() => void handleStatusConfirm()}
        isPending={updateStatus.isPending}
        errorMessage={
          updateStatus.error
            ? describePengaduanActionError(
                updateStatus.error,
                'Status pengaduan gagal diperbarui. Coba lagi.',
              )
            : null
        }
      />
    </div>
  )
}
