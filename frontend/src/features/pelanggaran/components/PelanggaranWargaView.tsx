import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { ApiError } from '@/lib/api-client'
import { formatTanggal } from '@/lib/format'

import { PELANGGARAN_PER_PAGE, type PelanggaranFilterField } from '../constants'
import { usePelanggaranList } from '../hooks/usePelanggaranList'
import {
  describePelanggaranValidationError,
  formatPelanggaranCount,
  getPelanggaranServerFieldErrors,
  hasPelanggaranFilter,
  parsePelanggaranPage,
  readPelanggaranFilterValues,
  toPelanggaranFilterParams,
  validatePelanggaranFilter,
} from '../utils'
import { PelanggaranFilterPanel } from './PelanggaranFilterPanel'

export function PelanggaranWargaView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama } = useActiveAsrama()

  const rawValues = readPelanggaranFilterValues(searchParams, false)
  const validation = validatePelanggaranFilter(rawValues)
  const baseFilterParams = toPelanggaranFilterParams(
    validation.valid ? validation.values : rawValues,
    false,
  )
  const page = parsePelanggaranPage(searchParams.get('page'))
  const qValue = validation.valid ? (baseFilterParams.q ?? '') : ''
  const jenisValue = validation.valid ? (baseFilterParams.jenis ?? '') : ''
  const debouncedQ = useDebounce(qValue, 300)
  const debouncedJenis = useDebounce(jenisValue, 300)
  const filterSettled = debouncedQ === qValue && debouncedJenis === jenisValue

  const { items, meta, isLoading, isFetching, error, refetch } = usePelanggaranList({
    selfOnly: true,
    ...baseFilterParams,
    q: debouncedQ || undefined,
    jenis: debouncedJenis || undefined,
    page,
    perPage: PELANGGARAN_PER_PAGE,
    enabled: validation.valid && filterSettled,
  })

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
      updateParams({ [field]: value, user_id: null, page: null })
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

  const totalPages = Math.max(1, Math.ceil(meta.total / PELANGGARAN_PER_PAGE))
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
            Lihat catatan pelanggaran milik Anda beserta sanksi yang diberikan. Tampilan ini hanya
            baca.
          </p>
        </div>
        {activeAsrama ? <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge> : null}
      </header>

      <Alert>
        <AlertTitle>Tampilan hanya baca</AlertTitle>
        <AlertDescription>
          Anda hanya dapat melihat catatan pelanggaran milik Anda. Aksi tambah, ubah, dan hapus
          tidak tersedia.
        </AlertDescription>
      </Alert>

      <PelanggaranFilterPanel
        values={rawValues}
        errors={fieldErrors}
        hasActiveFilters={hasPelanggaranFilter(rawValues)}
        showWarga={false}
        description="Saring pelanggaran milik Anda berdasarkan tanggal atau jenis. Filter tersimpan di URL."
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
      ) : items.length === 0 ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada pelanggaran</EmptyTitle>
            <EmptyDescription>
              Belum ada catatan pelanggaran untuk Anda pada filter ini.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <ul className="flex flex-col gap-4">
          {items.map((item) => (
            <li
              key={item.id}
              className="flex flex-col gap-3 rounded-base border-2 border-border bg-card p-4 shadow-shadow sm:p-5"
            >
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="flex flex-col gap-1">
                  <h2 className="text-base font-bold">{item.jenis}</h2>
                  <p className="text-xs text-muted-foreground">{formatTanggal(item.tanggal)}</p>
                </div>
                {item.asrama_nama ? <Badge variant="outline">{item.asrama_nama}</Badge> : null}
              </div>
              <div className="flex flex-col gap-1">
                <h3 className="text-xs font-semibold text-muted-foreground uppercase">Deskripsi</h3>
                <p className="text-sm whitespace-pre-line">{item.deskripsi}</p>
              </div>
              <div className="flex flex-col gap-1">
                <h3 className="text-xs font-semibold text-muted-foreground uppercase">Sanksi</h3>
                {item.sanksi ? (
                  <p className="rounded-base border-2 border-border bg-background p-3 text-sm whitespace-pre-line">
                    {item.sanksi}
                  </p>
                ) : (
                  <p className="text-sm text-muted-foreground">Tidak ada sanksi.</p>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}

      {!isLoading && !error && validation.valid && meta.total > 0 ? (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-xs text-muted-foreground">
            Menampilkan{' '}
            {formatPelanggaranCount(Math.min((page - 1) * PELANGGARAN_PER_PAGE + 1, meta.total))}–
            {formatPelanggaranCount(Math.min(page * PELANGGARAN_PER_PAGE, meta.total))} dari{' '}
            {formatPelanggaranCount(meta.total)} data
          </p>
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => updateParams({ page: page - 1 <= 1 ? null : String(page - 1) })}
              disabled={page <= 1}
            >
              <ChevronLeft aria-hidden="true" />
              Sebelumnya
            </Button>
            <span className="text-xs font-semibold">
              {formatPelanggaranCount(page)} / {formatPelanggaranCount(totalPages)}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => updateParams({ page: String(page + 1) })}
              disabled={page >= totalPages}
            >
              Berikutnya
              <ChevronRight aria-hidden="true" />
            </Button>
          </div>
        </div>
      ) : null}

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
    </div>
  )
}
