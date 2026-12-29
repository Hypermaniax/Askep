import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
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
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { formatPublishedAt, formatTanggal } from '@/lib/format'

import type { WargaDetail } from '../api'
import { JENIS_KELAMIN_LABEL, STATUS_PELAJAR_LABEL } from '../constants'
import { useWargaDetail } from '../hooks/useWargaDetail'
import { WargaStatusBadge } from './WargaStatusBadge'

type WargaDetailDialogProps = {
  wargaId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  canWrite: boolean
  onPlace: (warga: WargaDetail) => void
  onMove: (warga: WargaDetail) => void
  onCheckOut: (warga: WargaDetail) => void
  errorMessage?: string | null
}

export function WargaDetailDialog({
  wargaId,
  open,
  onOpenChange,
  canWrite,
  onPlace,
  onMove,
  onCheckOut,
  errorMessage,
}: WargaDetailDialogProps) {
  const detail = useWargaDetail(wargaId, open)
  const warga = detail.data

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Detail warga</DialogTitle>
          <DialogDescription>
            Data penghuni, kamar aktif, dan riwayat mutasi kamar pada asrama aktif.
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Aksi gagal diproses</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        {detail.isLoading ? (
          <LoadingState rows={3} label="Memuat detail warga…" />
        ) : detail.error ? (
          <QueryErrorState error={detail.error} onRetry={() => void detail.refetch()} />
        ) : warga ? (
          <>
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <p className="text-lg font-bold">{warga.nama}</p>
                <p className="text-sm break-all text-muted-foreground">{warga.email}</p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <WargaStatusBadge status={warga.status} />
                <Badge variant={warga.is_active ? 'success' : 'destructive'}>
                  {warga.is_active ? 'Akun aktif' : 'Akun nonaktif'}
                </Badge>
              </div>
            </div>

            <section className="rounded-base border-2 border-border bg-background p-4">
              <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
                Data diri
              </h3>
              <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-xs text-muted-foreground">Nomor HP</dt>
                  <dd>{warga.no_hp || 'Belum diisi'}</dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Jenis kelamin</dt>
                  <dd>{JENIS_KELAMIN_LABEL[warga.jenis_kelamin] ?? warga.jenis_kelamin}</dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Asal daerah</dt>
                  <dd>{warga.asal_daerah || 'Belum diisi'}</dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Status pelajar</dt>
                  <dd>{STATUS_PELAJAR_LABEL[warga.status_pelajar] ?? warga.status_pelajar}</dd>
                </div>
              </dl>
            </section>

            <section className="rounded-base border-2 border-border bg-background p-4">
              <h3 className="font-display text-xs tracking-[0.12em] text-primary uppercase">
                Penghuni dan kamar
              </h3>
              <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-xs text-muted-foreground">Kamar aktif</dt>
                  <dd className="font-medium">
                    {warga.kamar_id ? warga.kamar_kode : 'Belum ditempatkan'}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Status penghuni</dt>
                  <dd>
                    <WargaStatusBadge status={warga.status} />
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Tanggal masuk</dt>
                  <dd>{formatTanggal(warga.check_in_at)}</dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Tanggal keluar</dt>
                  <dd>{warga.check_out_at ? formatTanggal(warga.check_out_at) : '-'}</dd>
                </div>
              </dl>
            </section>

            <section>
              <h3 className="mb-2 text-sm font-semibold">Riwayat mutasi kamar</h3>
              {warga.riwayat_mutasi.length === 0 ? (
                <Empty>
                  <EmptyHeader>
                    <EmptyTitle>Belum ada riwayat mutasi</EmptyTitle>
                    <EmptyDescription>
                      Perpindahan kamar yang dilakukan akan tercatat di sini beserta alasannya.
                    </EmptyDescription>
                  </EmptyHeader>
                </Empty>
              ) : (
                <ol className="flex flex-col gap-3">
                  {warga.riwayat_mutasi.map((mutasi) => (
                    <li
                      key={mutasi.id}
                      className="rounded-base border-2 border-border bg-card p-3 text-sm"
                    >
                      <p className="font-semibold">
                        {mutasi.kamar_asal_kode} → {mutasi.kamar_tujuan_kode}
                      </p>
                      <p className="mt-1 whitespace-pre-line text-muted-foreground">
                        {mutasi.alasan}
                      </p>
                      <p className="mt-2 text-xs text-muted-foreground">
                        {formatPublishedAt(mutasi.created_at)}
                        {mutasi.nama_pelaku ? ` · oleh ${mutasi.nama_pelaku}` : ''}
                      </p>
                    </li>
                  ))}
                </ol>
              )}
            </section>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Tutup
              </Button>
              {canWrite && warga.status === 'active' ? (
                <div className="flex flex-wrap items-center gap-2">
                  {warga.kamar_id ? (
                    <>
                      <Button type="button" variant="destructive" onClick={() => onCheckOut(warga)}>
                        Check-out
                      </Button>
                      <Button type="button" onClick={() => onMove(warga)}>
                        Pindah kamar
                      </Button>
                    </>
                  ) : (
                    <Button type="button" onClick={() => onPlace(warga)}>
                      Tempatkan kamar
                    </Button>
                  )}
                </div>
              ) : null}
            </DialogFooter>
          </>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
