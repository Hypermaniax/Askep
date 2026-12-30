import { useEffect, useMemo } from 'react'

import { LoadingState, QueryErrorState } from '@/components/ui/query-states'

import { usePengaduanFoto } from '../hooks/usePengaduanFoto'

type PengaduanFotoProps = {
  id: string
  hasFoto: boolean
  alt: string
}

export function PengaduanFoto({ id, hasFoto, alt }: PengaduanFotoProps) {
  const foto = usePengaduanFoto(id, hasFoto)
  const blob = foto.data
  const url = useMemo(() => (blob ? URL.createObjectURL(blob) : null), [blob])

  useEffect(() => {
    return () => {
      if (url) URL.revokeObjectURL(url)
    }
  }, [url])

  if (!hasFoto) return null
  if (foto.isLoading) return <LoadingState rows={1} label="Memuat foto pengaduan…" />
  if (foto.error) {
    return (
      <QueryErrorState
        error={foto.error}
        onRetry={() => void foto.refetch()}
        title="Foto gagal dimuat"
        fallback="Foto pengaduan tidak dapat dimuat. Coba lagi."
      />
    )
  }
  if (!url) return null

  return (
    <figure className="flex max-w-xl flex-col gap-1.5">
      <img
        src={url}
        alt={alt}
        className="max-h-80 w-auto rounded-base border-2 border-border object-contain"
      />
    </figure>
  )
}
