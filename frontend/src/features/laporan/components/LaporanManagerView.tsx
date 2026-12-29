import { useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'
import { ApiError } from '@/lib/api-client'

import type { LaporanFormat, LaporanJenis } from '../api'
import {
  DEFAULT_LAPORAN_JENIS,
  LAPORAN_FILTER_FIELD_LIST,
  type LaporanFilterField,
} from '../constants'
import { useLaporanActions } from '../hooks/useLaporanActions'
import { useLaporanReport } from '../hooks/useLaporanReport'
import {
  buildLaporanFilename,
  describeLaporanError,
  describeLaporanValidationError,
  getLaporanServerFieldErrors,
  parseLaporanJenis,
  readLaporanFilterValues,
  toLaporanFilterParams,
  validateLaporanFilter,
} from '../utils'
import { LaporanExportPanel } from './LaporanExportPanel'
import { LaporanFilterPanel } from './LaporanFilterPanel'
import { LaporanPreview } from './LaporanPreview'

export function LaporanManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, allAsrama } = useActiveAsrama()
  const { canExport } = usePermissions()
  const { exportReport } = useLaporanActions()

  const jenis = parseLaporanJenis(searchParams.get('jenis'))
  const values = readLaporanFilterValues(jenis, searchParams)
  const validation = validateLaporanFilter(values)
  const filter = toLaporanFilterParams(jenis, validation.valid ? validation.values : values)

  const {
    data: report,
    isLoading,
    isFetching,
    error,
    refetch,
  } = useLaporanReport({
    jenis,
    filter,
    enabled: validation.valid,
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

  const handleJenisChange = (nextJenis: LaporanJenis) => {
    exportReport.reset()
    const changes: Record<string, string | null> = { jenis: nextJenis }
    for (const field of LAPORAN_FILTER_FIELD_LIST) {
      changes[field] = null
    }
    if (nextJenis === DEFAULT_LAPORAN_JENIS) changes.jenis = null
    updateParams(changes)
  }

  const handleFieldChange = (field: LaporanFilterField, value: string) => {
    exportReport.reset()
    updateParams({ [field]: value })
  }

  const handleReset = () => {
    exportReport.reset()
    const changes: Record<string, string | null> = {}
    for (const field of LAPORAN_FILTER_FIELD_LIST) {
      changes[field] = null
    }
    updateParams(changes)
  }

  const handleExport = (format: LaporanFormat) => {
    if (!report || !validation.valid) return
    exportReport.mutate({
      jenis,
      format,
      filter,
      lingkup: report.lingkup,
    })
  }

  const serverFieldErrors = getLaporanServerFieldErrors(error)
  const fieldErrors = { ...validation.errors, ...serverFieldErrors }
  const isServerValidationError = error instanceof ApiError && error.status === 422
  const isForbidden = error instanceof ApiError && error.status === 403
  const canExportLaporan = canExport('laporan')

  const scopeLabel = allAsrama
    ? 'Semua Asrama'
    : activeAsrama
      ? `Asrama aktif: ${activeAsrama.nama}`
      : 'Asrama aktif'
  const scopeForDownload = allAsrama ? 'Semua Asrama' : (activeAsrama?.nama ?? 'Asrama aktif')
  const hasActiveFilters = LAPORAN_FILTER_FIELD_LIST.some((field) => values[field].trim() !== '')

  const currentLingkup = allAsrama ? 'semua_asrama' : 'asrama'
  const exportMatchesScope = exportReport.variables?.lingkup === currentLingkup
  const exportingFormat = exportReport.isPending ? (exportReport.variables?.format ?? null) : null
  const exportError =
    exportReport.error && exportMatchesScope
      ? describeLaporanError(exportReport.error, 'Laporan gagal diunduh. Coba lagi.')
      : null
  const exportSuccess =
    exportReport.isSuccess && exportReport.variables && exportMatchesScope
      ? `Berkas ${buildLaporanFilename(
          exportReport.variables.jenis,
          exportReport.variables.lingkup,
          exportReport.variables.format,
        )} berhasil diunduh.`
      : null

  const exportDisabled = !validation.valid || isLoading || isFetching || !report || Boolean(error)
  const exportDisabledReason = !validation.valid
    ? 'Perbaiki filter terlebih dahulu untuk mengunduh laporan.'
    : isLoading || isFetching
      ? 'Menyiapkan laporan…'
      : error || !report
        ? 'Laporan belum berhasil dimuat.'
        : undefined

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Laporan & Audit
          </p>
          <PixelHeading as="h1" size="lg">
            Laporan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Lihat rekap penghuni, keuangan, inventaris, absensi kegiatan, dan tamu, lalu unduh
            laporan sesuai izin asrama aktif.
          </p>
        </div>
        <Badge variant={allAsrama ? 'secondary' : 'outline'}>{scopeLabel}</Badge>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Laporan menampilkan gabungan seluruh asrama. Pilih asrama aktif di header untuk
            membatasi laporan pada satu asrama, atau unduh langsung untuk laporan semua asrama.
          </AlertDescription>
        </Alert>
      ) : null}

      <LaporanFilterPanel
        jenis={jenis}
        values={values}
        errors={fieldErrors}
        hasActiveFilters={hasActiveFilters}
        onJenisChange={handleJenisChange}
        onFieldChange={handleFieldChange}
        onReset={handleReset}
      />

      {!isForbidden ? (
        <LaporanExportPanel
          canExport={canExportLaporan}
          scopeLabel={scopeForDownload}
          disabled={exportDisabled}
          disabledReason={exportDisabledReason}
          exportingFormat={exportingFormat}
          exportError={exportError}
          exportSuccess={exportSuccess}
          onExport={handleExport}
        />
      ) : null}

      {!validation.valid ? (
        <Alert variant="destructive">
          <AlertTitle>Filter laporan tidak valid</AlertTitle>
          <AlertDescription>
            Perbaiki isian filter yang ditandai sebelum memuat laporan.
          </AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat laporan…" />
      ) : error ? (
        isServerValidationError ? (
          <Alert variant="destructive">
            <AlertTitle>Filter laporan tidak valid</AlertTitle>
            <AlertDescription>{describeLaporanValidationError(error)}</AlertDescription>
          </Alert>
        ) : (
          <QueryErrorState error={error} onRetry={() => void refetch()} />
        )
      ) : report ? (
        <LaporanPreview report={report} />
      ) : null}

      {isFetching && !isLoading && validation.valid && report ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data laporan…
        </p>
      ) : null}
    </div>
  )
}
