import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { ApiError } from '@/lib/api-client'
import { useAuth } from '@/lib/auth-context'

import type { AuditLog } from '../api'
import { AUDIT_FILTER_FIELDS, AUDIT_PER_PAGE, type AuditFilterField } from '../constants'
import { useAuditList } from '../hooks/useAuditList'
import {
  describeAuditValidationError,
  getAuditServerFieldErrors,
  hasAuditFilter,
  parseAuditPage,
  readAuditFilterValues,
  toAuditFilterParams,
  validateAuditFilter,
} from '../utils'
import { AuditDetailDialog } from './AuditDetailDialog'
import { AuditFilterPanel } from './AuditFilterPanel'
import { AuditTable } from './AuditTable'

type DetailState = {
  log: AuditLog
  contextKey: string
}

export function AuditManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const {
    asramas,
    activeAsrama,
    activeAsramaId,
    allAsrama,
    isLoading: asramasLoading,
  } = useActiveAsrama()
  const { isSuperAdmin } = useAuth()

  const rawValues = readAuditFilterValues(searchParams, { includeAsrama: isSuperAdmin })
  const validation = validateAuditFilter(rawValues)
  const filterParams = toAuditFilterParams(validation.valid ? validation.values : rawValues, {
    includeAsrama: isSuperAdmin,
  })
  const page = parseAuditPage(searchParams.get('page'))

  const { items, meta, isLoading, isFetching, error, refetch } = useAuditList({
    ...filterParams,
    page,
    perPage: AUDIT_PER_PAGE,
    enabled: validation.valid,
  })

  const [detail, setDetail] = useState<DetailState | null>(null)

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

  const handleFieldChange = (field: AuditFilterField, value: string) => {
    updateParams({ [field]: value, page: null })
  }

  const handleReset = () => {
    const changes: Record<string, string | null> = { page: null }
    for (const field of AUDIT_FILTER_FIELDS) {
      changes[field] = null
    }
    updateParams(changes)
  }

  const filterContextKey = [
    activeAsramaId ?? 'all',
    isSuperAdmin ? (validation.valid ? validation.values.asrama_id : rawValues.asrama_id) : '',
    validation.valid ? validation.values.from : rawValues.from,
    validation.valid ? validation.values.to : rawValues.to,
    validation.valid ? validation.values.user_id : rawValues.user_id,
    validation.valid ? validation.values.aksi : rawValues.aksi,
    validation.valid ? validation.values.entitas : rawValues.entitas,
    page,
  ].join('|')

  const activeDetail = detail && detail.contextKey === filterContextKey ? detail.log : null

  const openDetail = useCallback(
    (log: AuditLog) => setDetail({ log, contextKey: filterContextKey }),
    [filterContextKey],
  )
  const closeDetail = useCallback(() => setDetail(null), [])

  const serverFieldErrors = getAuditServerFieldErrors(error)
  const fieldErrors = { ...validation.errors, ...serverFieldErrors }
  const isServerValidationError = error instanceof ApiError && error.status === 422

  const scopeLabel = allAsrama
    ? 'Semua Asrama'
    : activeAsrama
      ? `Asrama aktif: ${activeAsrama.nama}`
      : 'Asrama aktif'

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Laporan & Audit
          </p>
          <PixelHeading as="h1" size="lg">
            Audit
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Lihat riwayat aksi sensitif secara baca saja, lengkap dengan filter dan detail yang
            sudah disanitasi server.
          </p>
        </div>
        <Badge variant={allAsrama ? 'secondary' : 'outline'}>{scopeLabel}</Badge>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan audit seluruh asrama dan aksi global. Gunakan filter asrama untuk
            membatasi satu asrama, atau pilih asrama aktif di header agar semua permintaan dibatasi
            pada asrama tersebut.
          </AlertDescription>
        </Alert>
      ) : null}

      <AuditFilterPanel
        values={rawValues}
        errors={fieldErrors}
        hasActiveFilters={hasAuditFilter(rawValues)}
        canFilterAsrama={isSuperAdmin}
        asramas={asramas}
        asramasLoading={asramasLoading}
        onFieldChange={handleFieldChange}
        onReset={handleReset}
      />

      {!validation.valid ? (
        <Alert variant="destructive">
          <AlertTitle>Filter audit tidak valid</AlertTitle>
          <AlertDescription>
            Perbaiki isian filter yang ditandai sebelum memuat audit log.
          </AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat audit log…" />
      ) : error ? (
        isServerValidationError ? (
          <Alert variant="destructive">
            <AlertTitle>Filter audit tidak valid</AlertTitle>
            <AlertDescription>{describeAuditValidationError(error)}</AlertDescription>
          </Alert>
        ) : (
          <QueryErrorState error={error} onRetry={() => void refetch()} />
        )
      ) : (
        <AuditTable
          items={items}
          meta={meta}
          page={page}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onViewDetail={openDetail}
        />
      )}

      {isFetching && !isLoading && validation.valid && !error ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {activeDetail ? (
        <AuditDetailDialog
          key={`${activeDetail.id}:${filterContextKey}`}
          log={activeDetail}
          open
          onOpenChange={(open) => (!open ? closeDetail() : undefined)}
        />
      ) : null}
    </div>
  )
}
