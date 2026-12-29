import { Download } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { formatPublishedAt, formatRupiah, formatTanggal, formatUkuranBerkas } from '@/lib/format'

import type { Pembayaran } from '../api'
import { PembayaranStatusBadge } from './PembayaranStatusBadge'

type PembayaranDetailDialogProps = {
  pembayaran: Pembayaran
  open: boolean
  onOpenChange: (open: boolean) => void
  canDecide: boolean
  onVerify: (item: Pembayaran) => void
  onReject: (item: Pembayaran) => void
  onDownload: (item: Pembayaran) => void
  downloadingId?: string | null
  downloadError?: string | null
}

export function PembayaranDetailDialog({
  pembayaran,
  open,
  onOpenChange,
  canDecide,
  onVerify,
  onReject,
  onDownload,
  downloadingId,
  downloadError,
}: PembayaranDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail pembayaran</DialogTitle>
          <DialogDescription>
            Bukti pembayaran {pembayaran.user_nama} untuk periode {pembayaran.periode}.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <p className="text-lg font-bold">{pembayaran.user_nama}</p>
            <p className="text-sm break-all text-muted-foreground">{pembayaran.user_email}</p>
          </div>
          <PembayaranStatusBadge status={pembayaran.status} />
        </div>

        {downloadError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mengunduh bukti</AlertTitle>
            <AlertDescription>{downloadError}</AlertDescription>
          </Alert>
        ) : null}

        <section className="rounded-base border-2 border-border bg-background p-4">
          <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
            Informasi pembayaran
          </h3>
          <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-xs text-muted-foreground">Nominal</dt>
              <dd className="font-semibold">{formatRupiah(pembayaran.nominal)}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Periode</dt>
              <dd>{pembayaran.periode}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Kamar</dt>
              <dd>{pembayaran.kamar_kode || 'Belum ditempatkan'}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Jatuh tempo</dt>
              <dd>{formatTanggal(pembayaran.jatuh_tempo)}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Diunggah</dt>
              <dd>{formatPublishedAt(pembayaran.created_at)}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Status tagihan</dt>
              <dd>{pembayaran.tagihan_status}</dd>
            </div>
          </dl>
        </section>

        <section className="rounded-base border-2 border-border bg-background p-4">
          <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
            Bukti pembayaran
          </h3>
          <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
            <div className="flex min-w-0 flex-col gap-1">
              <span className="truncate text-sm font-medium">{pembayaran.nama_asli}</span>
              <span className="text-xs text-muted-foreground">
                {pembayaran.mime} · {formatUkuranBerkas(pembayaran.ukuran_bytes)}
              </span>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => onDownload(pembayaran)}
              disabled={downloadingId === pembayaran.id}
            >
              <Download aria-hidden="true" />
              {downloadingId === pembayaran.id ? 'Mengunduh…' : 'Unduh bukti'}
            </Button>
          </div>
          {pembayaran.catatan ? (
            <p className="mt-3 text-sm">
              <span className="text-xs text-muted-foreground">Catatan warga:</span>{' '}
              <span className="whitespace-pre-line">{pembayaran.catatan}</span>
            </p>
          ) : null}
        </section>

        {pembayaran.catatan_verifikasi ? (
          <Alert variant={pembayaran.status === 'rejected' ? 'destructive' : 'default'}>
            <AlertTitle>Catatan verifikasi</AlertTitle>
            <AlertDescription>{pembayaran.catatan_verifikasi}</AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
          {pembayaran.status === 'pending' && canDecide ? (
            <>
              <Button type="button" variant="destructive" onClick={() => onReject(pembayaran)}>
                Tolak
              </Button>
              <Button type="button" onClick={() => onVerify(pembayaran)}>
                Verifikasi
              </Button>
            </>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
