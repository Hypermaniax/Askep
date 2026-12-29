import { LockKeyhole, RefreshCw } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '@/lib/api-client'

export function NoAccessState({
  title = 'Tanpa izin',
  description = 'Anda tidak memiliki izin untuk mengakses data ini di asrama aktif.',
}: {
  title?: string
  description?: string
}) {
  return (
    <Empty>
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <LockKeyhole aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        <EmptyDescription>{description}</EmptyDescription>
      </EmptyHeader>
    </Empty>
  )
}

export function QueryErrorState({
  error,
  onRetry,
  title = 'Data gagal dimuat',
  fallback = 'Periksa koneksi lalu coba lagi.',
}: {
  error: unknown
  onRetry: () => void
  title?: string
  fallback?: string
}) {
  if (error instanceof ApiError && error.status === 403) {
    return <NoAccessState />
  }
  if (error instanceof ApiError && error.status === 404) {
    return (
      <Empty>
        <EmptyHeader>
          <EmptyTitle>Data tidak ditemukan</EmptyTitle>
          <EmptyDescription>
            {error.message || 'Data yang Anda cari tidak tersedia.'}
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    )
  }
  return (
    <Alert variant="destructive">
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription className="gap-3">
        <p>{error instanceof ApiError ? error.message : fallback}</p>
        <Button type="button" variant="neutral" size="xs" onClick={onRetry}>
          <RefreshCw aria-hidden="true" />
          Coba lagi
        </Button>
      </AlertDescription>
    </Alert>
  )
}

export function LoadingState({
  rows = 3,
  label = 'Memuat data…',
}: {
  rows?: number
  label?: string
}) {
  return (
    <div className="flex flex-col gap-3" role="status" aria-label={label}>
      <Skeleton className="h-10 w-full" />
      {Array.from({ length: rows }).map((_, index) => (
        <Skeleton key={index} className="h-12 w-full" />
      ))}
    </div>
  )
}
