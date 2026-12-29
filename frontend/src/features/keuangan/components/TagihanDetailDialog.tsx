import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { ButtonLink } from '@/components/ui/button-link'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { formatRupiah, formatTanggal } from '@/lib/format'

import type { PembayaranSummary, Tagihan } from '../api'
import { TagihanPembayaranList } from './TagihanPembayaranList'
import { TagihanStatusBadge } from './TagihanStatusBadge'

type TagihanDetailDialogProps = {
  tagihan: Tagihan
  open: boolean
  onOpenChange: (open: boolean) => void
  canViewPembayaran: boolean
  onDownload: (pembayaran: PembayaranSummary) => void
  downloadingId?: string | null
  downloadError?: string | null
}

export function TagihanDetailDialog({
  tagihan,
  open,
  onOpenChange,
  canViewPembayaran,
  onDownload,
  downloadingId,
  downloadError,
}: TagihanDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail tagihan</DialogTitle>
          <DialogDescription>
            Tagihan periode {tagihan.periode} untuk {tagihan.user_nama}.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <p className="text-lg font-bold">{tagihan.user_nama}</p>
            <p className="text-sm break-all text-muted-foreground">{tagihan.user_email}</p>
          </div>
          <TagihanStatusBadge status={tagihan.status} />
        </div>

        {downloadError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mengunduh bukti</AlertTitle>
            <AlertDescription>{downloadError}</AlertDescription>
          </Alert>
        ) : null}

        <section className="rounded-base border-2 border-border bg-background p-4">
          <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
            Informasi tagihan
          </h3>
          <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-xs text-muted-foreground">Asrama</dt>
              <dd>{tagihan.asrama_nama}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Kamar</dt>
              <dd>{tagihan.kamar_kode || 'Belum ditempatkan'}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Periode</dt>
              <dd>{tagihan.periode}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Jatuh tempo</dt>
              <dd>{formatTanggal(tagihan.jatuh_tempo)}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Nominal</dt>
              <dd className="font-semibold">{formatRupiah(tagihan.nominal)}</dd>
            </div>
          </dl>
        </section>

        <section>
          <h3 className="mb-2 text-sm font-semibold">Riwayat pembayaran</h3>
          <TagihanPembayaranList
            pembayaran={tagihan.pembayaran}
            allowDownload={canViewPembayaran}
            onDownload={onDownload}
            downloadingId={downloadingId}
          />
        </section>

        {tagihan.status === 'pending_verification' && canViewPembayaran ? (
          <Alert>
            <AlertTitle>Menunggu verifikasi</AlertTitle>
            <AlertDescription>
              Bukti pembayaran tagihan ini menunggu keputusan di halaman Pembayaran.
            </AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
          {canViewPembayaran && tagihan.status === 'pending_verification' ? (
            <ButtonLink to="/finance/payments">Buka antrean pembayaran</ButtonLink>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
