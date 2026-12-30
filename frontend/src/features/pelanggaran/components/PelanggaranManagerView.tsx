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

import type { Pelanggaran } from '../api'
import { PELANGGARAN_PER_PAGE, type PelanggaranFilterField } from '../constants'
import { usePelanggaranActions } from '../hooks/usePelanggaranActions'
import { usePelanggaranList } from '../hooks/usePelanggaranList'
import { usePelanggaranWargaOptions } from '../hooks/usePelanggaranWargaOptions'
import {
  describePelanggaranActionError,
  describePelanggaranValidationError,
  getPelanggaranServerFieldErrors,
  hasPelanggaranFilter,
  parsePelanggaranPage,
  readPelanggaranFilterValues,
  toPelanggaranFilterParams,
  validatePelanggaranFilter,
} from '../utils'
import { PelanggaranDetailDialog } from './PelanggaranDetailDialog'
import { PelanggaranFilterPanel } from './PelanggaranFilterPanel'
import { PelanggaranFormDialog } from './PelanggaranFormDialog'
import { PelanggaranTable } from './PelanggaranTable'

export function PelanggaranManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canView, canManage } = usePermissions()

  const rawValues = readPelanggaranFilterValues(searchParams, true)
  const validation = validatePelanggaranFilter(rawValues)
  const baseFilterParams = toPelanggaranFilterParams(
    validation.valid ? validation.values : rawValues,
    true,
  )
  const page = parsePelanggaranPage(searchParams.get('page'))
  const qValue = validation.valid ? (baseFilterParams.q ?? '') : ''
  const jenisValue = validation.valid ? (baseFilterParams.jenis ?? '') : ''
  const debouncedQ = useDebounce(qValue, 300)
  const debouncedJenis = useDebounce(jenisValue, 300)
  const filterSettled = debouncedQ === qValue && debouncedJenis === jenisValue

  const canReadWarga = canView('data_warga')
  const wargaOptions = usePelanggaranWargaOptions(canReadWarga)

  const { items, meta, isLoading, isFetching, error, refetch } = usePelanggaranList({
    ...baseFilterParams,
    q: debouncedQ || undefined,
    jenis: debouncedJenis || undefined,
    page,
    perPage: PELANGGARAN_PER_PAGE,
    enabled: validation.valid && filterSettled,
  })
  const { remove } = usePelanggaranActions()

  const [formState, setFormState] = useState<{ pelanggaran: Pelanggaran | null } | null>(null)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Pelanggaran | null>(null)
  const [notice, setNotice] = useState<string | null>(null)

  const canWrite = canManage('pelanggaran') && !allAsrama && Boolean(activeAsramaId)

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
    (field: PelanggaranFilterField, value: string) => {
      updateParams({ [field]: value, page: null })
    },
    [updateParams],
  )

  const handleReset = useCallback(() => {
    updateParams({
      q: null,
      jenis: null,
      user_id: null,
      tanggal_dari: null,
      tanggal_sampai: null,
      page: null,
    })
  }, [updateParams])

  const openCreate = useCallback(() => {
    setNotice(null)
    setFormState({ pelanggaran: null })
  }, [])
  const closeForm = useCallback(() => setFormState(null), [])
  const handleSaved = useCallback((saved: Pelanggaran, mode: 'create' | 'edit') => {
    setFormState(null)
    setNotice(
      mode === 'create'
        ? `Pelanggaran “${saved.jenis}” untuk ${saved.warga_nama} berhasil dicatat.`
        : `Pelanggaran “${saved.jenis}” berhasil diperbarui.`,
    )
  }, [])

  const openDetail = useCallback((item: Pelanggaran) => {
    setNotice(null)
    setDetailId(item.id)
  }, [])
  const closeDetail = useCallback(() => setDetailId(null), [])

  const openEdit = useCallback((item: Pelanggaran) => {
    setNotice(null)
    setDetailId(null)
    setFormState({ pelanggaran: item })
  }, [])

  const openDelete = useCallback(
    (item: Pelanggaran) => {
      setNotice(null)
      remove.reset()
      setDeleteTarget(item)
    },
    [remove],
  )

  const closeDelete = useCallback(
    (open: boolean) => {
      if (open || remove.isPending) return
      setDeleteTarget(null)
      remove.reset()
    },
    [remove],
  )

  const handleConfirmDelete = useCallback(async () => {
    if (!deleteTarget || remove.isPending) return
    try {
      await remove.mutateAsync(deleteTarget.id)
      setNotice(`Pelanggaran “${deleteTarget.jenis}” berhasil dihapus.`)
      setDeleteTarget(null)
      remove.reset()
    } catch {
      return
    }
  }, [deleteTarget, remove])

  const serverFieldErrors = getPelanggaranServerFieldErrors(error)
  const fieldErrors = { ...validation.errors, ...serverFieldErrors }
  const isServerValidationError = error instanceof ApiError && error.status === 422

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Tata Tertib
          </p>
          <PixelHeading as="h1" size="lg">
            Pelanggaran
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Catat pelanggaran warga, kelola sanksi, dan saring berdasarkan warga, tanggal, atau
            jenis.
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
              Catat pelanggaran
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan pelanggaran seluruh asrama. Pilih asrama aktif di header untuk
            menambah, mengubah, atau menghapus pelanggaran.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar dan detail pelanggaran. Aksi tambah, ubah, dan hapus
            disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <PelanggaranFilterPanel
        values={rawValues}
        errors={fieldErrors}
        hasActiveFilters={hasPelanggaranFilter(rawValues)}
        wargaOptions={wargaOptions.items}
        wargaLoading={canReadWarga && wargaOptions.isLoading}
        wargaError={canReadWarga ? wargaOptions.error : null}
        wargaDisabled={!canReadWarga}
        onRetryWarga={canReadWarga ? () => void wargaOptions.refetch() : undefined}
        onFieldChange={handleFieldChange}
        onReset={handleReset}
      />

      {!validation.valid ? (
        <Alert variant="destructive">
          <AlertTitle>Filter pelanggaran tidak valid</AlertTitle>
          <AlertDescription>
            Perbaiki isian filter yang ditandai sebelum memuat pelanggaran.
          </AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat pelanggaran…" />
      ) : error ? (
        isServerValidationError ? (
          <Alert variant="destructive">
            <AlertTitle>Filter pelanggaran tidak valid</AlertTitle>
            <AlertDescription>{describePelanggaranValidationError(error)}</AlertDescription>
          </Alert>
        ) : (
          <QueryErrorState error={error} onRetry={() => void refetch()} />
        )
      ) : (
        <PelanggaranTable
          items={items}
          meta={meta}
          page={page}
          perPage={PELANGGARAN_PER_PAGE}
          canWrite={canWrite}
          showAsrama={allAsrama}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onViewDetail={openDetail}
          onEdit={openEdit}
          onDelete={openDelete}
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
        <Alert role="status">
          <AlertTitle>Berhasil</AlertTitle>
          <AlertDescription>{notice}</AlertDescription>
        </Alert>
      ) : null}

      {formState ? (
        <PelanggaranFormDialog
          key={formState.pelanggaran?.id ?? 'new'}
          open
          pelanggaran={formState.pelanggaran}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
          onSaved={handleSaved}
        />
      ) : null}

      {detailId ? (
        <PelanggaranDetailDialog
          key={detailId}
          id={detailId}
          open
          canWrite={canWrite}
          onOpenChange={(open) => (!open ? closeDetail() : undefined)}
          onEdit={openEdit}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={closeDelete}
        title="Hapus pelanggaran?"
        description={
          deleteTarget
            ? `Pelanggaran “${deleteTarget.jenis}” untuk ${deleteTarget.warga_nama} pada ${deleteTarget.asrama_nama || 'asrama aktif'} akan dihapus permanen. Tindakan ini tidak dapat dibatalkan.`
            : ''
        }
        confirmLabel="Hapus pelanggaran"
        onConfirm={() => void handleConfirmDelete()}
        isPending={remove.isPending}
        errorMessage={
          remove.error
            ? describePelanggaranActionError(remove.error, 'Pelanggaran gagal dihapus. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
