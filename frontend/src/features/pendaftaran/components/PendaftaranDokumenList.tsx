import { Download } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatPublishedAt } from '@/lib/format'

import type { DokumenPendaftaran } from '../api'
import { labelDokumen } from '../constants'
import { formatUkuranBerkas } from '../utils'

type PendaftaranDokumenListProps = {
  dokumen: DokumenPendaftaran[]
  onDownload?: (dokumen: DokumenPendaftaran) => void
  downloadingId?: string | null
}

export function PendaftaranDokumenList({
  dokumen,
  onDownload,
  downloadingId,
}: PendaftaranDokumenListProps) {
  if (dokumen.length === 0) {
    return <p className="text-sm text-muted-foreground">Tidak ada dokumen yang diunggah.</p>
  }

  return (
    <ul className="flex flex-col gap-2">
      {dokumen.map((item) => (
        <li
          key={item.id}
          className="flex flex-wrap items-center justify-between gap-3 rounded-base border-2 border-border bg-background p-3"
        >
          <div className="flex min-w-0 flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="outline">{labelDokumen(item.jenis)}</Badge>
              <span className="text-sm font-semibold break-all">{item.nama_asli}</span>
            </div>
            <p className="text-xs text-muted-foreground">
              {formatUkuranBerkas(item.ukuran_bytes)} · diunggah{' '}
              {formatPublishedAt(item.uploaded_at)}
            </p>
          </div>
          {onDownload ? (
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={() => onDownload(item)}
              disabled={downloadingId === item.id}
              aria-label={`Unduh dokumen ${labelDokumen(item.jenis)} ${item.nama_asli}`}
            >
              <Download aria-hidden="true" />
              {downloadingId === item.id ? 'Mengunduh…' : 'Unduh'}
            </Button>
          ) : null}
        </li>
      ))}
    </ul>
  )
}
