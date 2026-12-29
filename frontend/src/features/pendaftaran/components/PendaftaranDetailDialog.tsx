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
import { formatPublishedAt } from '@/lib/format'

import type { DokumenPendaftaran, Pendaftaran } from '../api'
import { JENIS_ASRAMA_LABEL, JENIS_KELAMIN_LABEL, STATUS_PELAJAR_LABEL } from '../constants'
import { PendaftaranDokumenList } from './PendaftaranDokumenList'
import { PendaftaranStatusBadge } from './PendaftaranStatusBadge'

type PendaftaranDetailDialogProps = {
  item: Pendaftaran
  open: boolean
  onOpenChange: (open: boolean) => void
  canDecide: boolean
  onApprove: (item: Pendaftaran) => void
  onReject: (item: Pendaftaran) => void
  onDownload: (dokumen: DokumenPendaftaran) => void
  downloadingId?: string | null
  downloadError?: string | null
}

export function PendaftaranDetailDialog({
  item,
  open,
  onOpenChange,
  canDecide,
  onApprove,
  onReject,
  onDownload,
  downloadingId,
  downloadError,
}: PendaftaranDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail pendaftaran</DialogTitle>
          <DialogDescription>
            Diajukan {formatPublishedAt(item.created_at)} ke {item.asrama_nama}.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-lg font-bold">{item.user_nama}</p>
            <p className="text-sm break-all text-muted-foreground">{item.user_email}</p>
          </div>
          <PendaftaranStatusBadge status={item.status} />
        </div>

        {downloadError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mengunduh dokumen</AlertTitle>
            <AlertDescription>{downloadError}</AlertDescription>
          </Alert>
        ) : null}

        <section className="rounded-base border-2 border-border bg-background p-4">
          <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
            Data pemohon
          </h3>
          <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-xs text-muted-foreground">Nomor HP</dt>
              <dd>{item.user_no_hp || 'Belum diisi'}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Jenis kelamin</dt>
              <dd>{JENIS_KELAMIN_LABEL[item.user_jenis_kelamin] ?? item.user_jenis_kelamin}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Asal daerah</dt>
              <dd>{item.user_asal_daerah || 'Belum diisi'}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Status pelajar</dt>
              <dd>{STATUS_PELAJAR_LABEL[item.user_status_pelajar] ?? item.user_status_pelajar}</dd>
            </div>
            {item.alamat ? (
              <div className="sm:col-span-2">
                <dt className="text-xs text-muted-foreground">Alamat</dt>
                <dd>{item.alamat}</dd>
              </div>
            ) : null}
            {item.catatan ? (
              <div className="sm:col-span-2">
                <dt className="text-xs text-muted-foreground">Catatan</dt>
                <dd className="whitespace-pre-line">{item.catatan}</dd>
              </div>
            ) : null}
          </dl>
        </section>

        <section className="rounded-base border-2 border-border bg-background p-4">
          <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
            Asrama tujuan
          </h3>
          <p className="mt-2 font-semibold">{item.asrama_nama}</p>
          <p className="text-sm text-muted-foreground">
            {JENIS_ASRAMA_LABEL[item.asrama_jenis] ?? item.asrama_jenis}
          </p>
          {item.reviewed_at ? (
            <p className="mt-2 text-xs text-muted-foreground">
              Ditinjau {formatPublishedAt(item.reviewed_at)}
            </p>
          ) : null}
          {item.status === 'rejected' ? (
            <Alert variant="destructive" className="mt-3">
              <AlertTitle>Alasan penolakan</AlertTitle>
              <AlertDescription>
                {item.alasan_penolakan || 'Alasan penolakan belum dicantumkan.'}
              </AlertDescription>
            </Alert>
          ) : null}
        </section>

        <section>
          <h3 className="mb-2 text-sm font-semibold">Dokumen</h3>
          <PendaftaranDokumenList
            dokumen={item.dokumen}
            onDownload={onDownload}
            downloadingId={downloadingId}
          />
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
          {item.status === 'pending' && canDecide ? (
            <>
              <Button type="button" variant="destructive" onClick={() => onReject(item)}>
                Tolak
              </Button>
              <Button type="button" onClick={() => onApprove(item)}>
                Setujui
              </Button>
            </>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
