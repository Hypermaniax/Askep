import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { formatTanggal, formatTanggalWaktu } from '@/lib/format'

import type { Pelanggaran } from '../api'
import { usePelanggaranDetail } from '../hooks/usePelanggaranDetail'

type PelanggaranDetailDialogProps = {
  id: string
  open: boolean
  onOpenChange: (open: boolean) => void
  canWrite: boolean
  onEdit: (item: Pelanggaran) => void
}

export function PelanggaranDetailDialog({
  id,
  open,
  onOpenChange,
  canWrite,
  onEdit,
}: PelanggaranDetailDialogProps) {
  const detail = usePelanggaranDetail(open ? id : null)
  const item = detail.data

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail pelanggaran</DialogTitle>
          <DialogDescription>
            Informasi lengkap pelanggaran warga beserta sanksi yang dicatat.
          </DialogDescription>
        </DialogHeader>

        {detail.isLoading ? (
          <LoadingState rows={4} label="Memuat detail pelanggaran…" />
        ) : detail.error ? (
          <QueryErrorState error={detail.error} onRetry={() => void detail.refetch()} />
        ) : item ? (
          <div className="flex flex-col gap-5">
            <div className="flex flex-col gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="text-base font-semibold">{item.jenis}</h3>
                {item.asrama_nama ? <Badge variant="neutral">{item.asrama_nama}</Badge> : null}
              </div>
              <p className="text-xs text-muted-foreground">
                Dicatat {formatTanggalWaktu(item.created_at)}
              </p>
            </div>

            <dl className="grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs text-muted-foreground">Warga</dt>
                <dd className="font-medium">{item.warga_nama || '—'}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Tanggal pelanggaran</dt>
                <dd className="font-medium">{formatTanggal(item.tanggal)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Asrama</dt>
                <dd className="font-medium">{item.asrama_nama || '—'}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Dicatat oleh</dt>
                <dd className="font-medium">{item.dicatat_oleh_nama || '—'}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Diperbarui</dt>
                <dd className="font-medium">{formatTanggalWaktu(item.updated_at)}</dd>
              </div>
            </dl>

            <section className="flex flex-col gap-1.5">
              <h4 className="text-sm font-semibold">Deskripsi</h4>
              <p className="text-sm whitespace-pre-line text-muted-foreground">{item.deskripsi}</p>
            </section>

            <section className="flex flex-col gap-2">
              <h4 className="text-sm font-semibold">Sanksi</h4>
              {item.sanksi ? (
                <p className="rounded-base border-2 border-border bg-background p-3 text-sm whitespace-pre-line">
                  {item.sanksi}
                </p>
              ) : (
                <p className="text-sm text-muted-foreground">Tidak ada sanksi.</p>
              )}
            </section>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Tutup
              </Button>
              {canWrite ? (
                <Button type="button" onClick={() => onEdit(item)}>
                  Ubah pelanggaran
                </Button>
              ) : null}
            </DialogFooter>
          </div>
        ) : (
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Tutup
            </Button>
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  )
}
