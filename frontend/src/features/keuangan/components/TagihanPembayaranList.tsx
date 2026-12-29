import { Download } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { formatPublishedAt, formatRupiah, formatUkuranBerkas } from '@/lib/format'

import type { PembayaranSummary } from '../api'
import { PembayaranStatusBadge } from './PembayaranStatusBadge'

type TagihanPembayaranListProps = {
  pembayaran: PembayaranSummary[]
  onDownload?: (pembayaran: PembayaranSummary) => void
  downloadingId?: string | null
  allowDownload?: boolean
}

export function TagihanPembayaranList({
  pembayaran,
  onDownload,
  downloadingId,
  allowDownload = false,
}: TagihanPembayaranListProps) {
  if (pembayaran.length === 0) {
    return <p className="text-sm text-muted-foreground">Belum ada bukti pembayaran diunggah.</p>
  }

  return (
    <ul className="flex flex-col gap-3">
      {pembayaran.map((item) => (
        <li key={item.id} className="rounded-base border-2 border-border bg-background p-3 text-sm">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div className="flex flex-col gap-1">
              <div className="flex flex-wrap items-center gap-2">
                <PembayaranStatusBadge status={item.status} />
                <span className="text-xs text-muted-foreground">
                  {formatPublishedAt(item.created_at)}
                </span>
              </div>
              <span className="text-xs text-muted-foreground">
                {formatRupiah(item.nominal)} · {item.nama_asli} (
                {formatUkuranBerkas(item.ukuran_bytes)})
              </span>
            </div>
            {allowDownload && onDownload ? (
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => onDownload(item)}
                disabled={downloadingId === item.id}
                aria-label={`Unduh bukti pembayaran ${item.nama_asli}`}
              >
                <Download aria-hidden="true" />
                {downloadingId === item.id ? 'Mengunduh…' : 'Unduh bukti'}
              </Button>
            ) : null}
          </div>
          {item.catatan ? (
            <p className="mt-2 text-xs text-muted-foreground">
              Catatan warga: <span className="whitespace-pre-line">{item.catatan}</span>
            </p>
          ) : null}
          {item.status === 'rejected' ? (
            <Alert variant="destructive" className="mt-2">
              <AlertTitle>Alasan penolakan</AlertTitle>
              <AlertDescription>
                {item.catatan_verifikasi || 'Pengelola belum mencantumkan catatan penolakan.'}
              </AlertDescription>
            </Alert>
          ) : null}
        </li>
      ))}
    </ul>
  )
}
