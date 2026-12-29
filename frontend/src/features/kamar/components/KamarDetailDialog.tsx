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
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { LoadingState, NoAccessState, QueryErrorState } from '@/components/ui/query-states'
import { formatPublishedAt } from '@/lib/format'
import { formatKapasitasKamar, isKamarPenuh, kamarSisa } from '@/lib/kamar'

import { useKamarDetail } from '../hooks/useKamarDetail'

export type KamarOccupant = {
  id: string
  nama: string
  email: string
  check_in_at: string
}

type KamarDetailDialogProps = {
  kamarId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  canWrite: boolean
  canViewOccupants?: boolean
  occupants: KamarOccupant[]
  occupantsLoading: boolean
  occupantsError: unknown
  onRetryOccupants: () => void
  onStartMove: (occupant: KamarOccupant) => void
}

export function KamarDetailDialog({
  kamarId,
  open,
  onOpenChange,
  canWrite,
  canViewOccupants = true,
  occupants,
  occupantsLoading,
  occupantsError,
  onRetryOccupants,
  onStartMove,
}: KamarDetailDialogProps) {
  const detail = useKamarDetail(kamarId, open)
  const kamar = detail.data

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail kamar</DialogTitle>
          <DialogDescription>
            Kapasitas dan daftar penghuni aktif kamar pada asrama aktif.
          </DialogDescription>
        </DialogHeader>

        {detail.isLoading ? (
          <LoadingState rows={2} label="Memuat detail kamar…" />
        ) : detail.error ? (
          <QueryErrorState error={detail.error} onRetry={() => void detail.refetch()} />
        ) : kamar ? (
          <section className="rounded-base border-2 border-border bg-background p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <p className="text-lg font-bold">{kamar.kode}</p>
                <p className="text-sm text-muted-foreground">
                  {kamar.keterangan || 'Tanpa keterangan'}
                </p>
              </div>
              <Badge variant={kamar.is_active ? 'success' : 'neutral'}>
                {kamar.is_active ? 'Aktif' : 'Nonaktif'}
              </Badge>
            </div>
            <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-3">
              <div>
                <dt className="text-xs text-muted-foreground">Terisi</dt>
                <dd className="font-medium">{formatKapasitasKamar(kamar)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Sisa kapasitas</dt>
                <dd className="font-medium">
                  {isKamarPenuh(kamar) ? 'Penuh' : `${kamarSisa(kamar)} tempat`}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Jumlah penghuni aktif</dt>
                <dd className="font-medium">{kamar.jumlah_penghuni} orang</dd>
              </div>
            </dl>
          </section>
        ) : null}

        <section>
          <h3 className="mb-2 text-sm font-semibold">Penghuni aktif</h3>
          {!canViewOccupants ? (
            <NoAccessState
              title="Tanpa izin"
              description="Anda tidak memiliki izin melihat data penghuni kamar di asrama aktif."
            />
          ) : occupantsLoading ? (
            <LoadingState rows={2} label="Memuat penghuni kamar…" />
          ) : occupantsError ? (
            <QueryErrorState error={occupantsError} onRetry={onRetryOccupants} />
          ) : occupants.length === 0 ? (
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada penghuni aktif</EmptyTitle>
                <EmptyDescription>
                  Tempatkan warga ke kamar ini dari halaman Data Warga.
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          ) : (
            <ul className="flex flex-col gap-3">
              {occupants.map((occupant) => (
                <li
                  key={occupant.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-base border-2 border-border bg-card p-3"
                >
                  <div className="flex min-w-0 flex-col gap-1">
                    <span className="font-semibold">{occupant.nama}</span>
                    <span className="truncate text-xs text-muted-foreground">{occupant.email}</span>
                    <span className="text-xs text-muted-foreground">
                      Masuk {formatPublishedAt(occupant.check_in_at)}
                    </span>
                  </div>
                  {canWrite ? (
                    <Button
                      type="button"
                      variant="outline"
                      size="xs"
                      onClick={() => onStartMove(occupant)}
                      aria-label={`Pindah kamar untuk ${occupant.nama}`}
                    >
                      Pindah kamar
                    </Button>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
