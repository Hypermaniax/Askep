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
import { formatTanggalWaktu } from '@/lib/format'

import type { Pengaduan } from '../api'
import { usePengaduanDetail } from '../hooks/usePengaduanDetail'
import { PengaduanFoto } from './PengaduanFoto'
import { PengaduanStatusBadge } from './PengaduanStatusBadge'

type PengaduanDetailDialogProps = {
  id: string
  open: boolean
  onOpenChange: (open: boolean) => void
  canWrite: boolean
  onEdit: (item: Pengaduan) => void
  onChangeStatus: (item: Pengaduan) => void
}

export function PengaduanDetailDialog({
  id,
  open,
  onOpenChange,
  canWrite,
  onEdit,
  onChangeStatus,
}: PengaduanDetailDialogProps) {
  const detail = usePengaduanDetail(open ? id : null)
  const item = detail.data

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail pengaduan</DialogTitle>
          <DialogDescription>
            Informasi lengkap pengaduan, foto, status, dan tanggapan penanganan.
          </DialogDescription>
        </DialogHeader>

        {detail.isLoading ? (
          <LoadingState rows={4} label="Memuat detail pengaduan…" />
        ) : detail.error ? (
          <QueryErrorState error={detail.error} onRetry={() => void detail.refetch()} />
        ) : item ? (
          <div className="flex flex-col gap-5">
            <div className="flex flex-col gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="text-base font-semibold">{item.judul}</h3>
                <PengaduanStatusBadge status={item.status} />
              </div>
              <p className="text-xs text-muted-foreground">
                Dilaporkan {formatTanggalWaktu(item.created_at)}
              </p>
            </div>

            <dl className="grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs text-muted-foreground">Kategori</dt>
                <dd className="font-medium">{item.kategori}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Kamar</dt>
                <dd className="font-medium">
                  {item.kamar_kode ? `Kamar ${item.kamar_kode}` : 'Tanpa kamar'}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Asrama</dt>
                <dd className="font-medium">{item.asrama_nama || '—'}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Pelapor</dt>
                <dd className="font-medium">{item.dilaporkan_oleh_nama || '—'}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Ditangani oleh</dt>
                <dd className="font-medium">{item.ditangani_oleh_nama || 'Belum ditangani'}</dd>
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
              <h4 className="text-sm font-semibold">Foto</h4>
              {item.foto_url ? (
                <PengaduanFoto id={item.id} hasFoto alt={`Foto pengaduan ${item.judul}`} />
              ) : (
                <p className="text-sm text-muted-foreground">Tidak ada foto terlampir.</p>
              )}
            </section>

            <section className="flex flex-col gap-2">
              <h4 className="text-sm font-semibold">Tanggapan</h4>
              {item.tanggapan ? (
                <p className="rounded-base border-2 border-border bg-background p-3 text-sm whitespace-pre-line">
                  {item.tanggapan}
                </p>
              ) : (
                <p className="text-sm text-muted-foreground">Belum ada tanggapan.</p>
              )}
            </section>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Tutup
              </Button>
              {canWrite ? (
                <>
                  <Button type="button" variant="outline" onClick={() => onEdit(item)}>
                    Ubah pengaduan
                  </Button>
                  <Button type="button" onClick={() => onChangeStatus(item)}>
                    Ubah status & tanggapan
                  </Button>
                </>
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
