import { ArrowLeft } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { ButtonLink } from '@/components/ui/button-link'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'
import { formatTanggal, formatWaktu } from '@/lib/format'

import { useKegiatanCover } from '../hooks/useKegiatanCover'
import { useKegiatanDetail } from '../hooks/useKegiatanDetail'
import { AbsensiRekap } from './AbsensiRekap'
import { CoverPreview } from './CoverPreview'
import { DaftarHadir } from './DaftarHadir'
import { KegiatanPublikasiBadge } from './KegiatanPublikasiBadge'

export function KegiatanDetailManager({ id }: { id: string }) {
  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()
  const detail = useKegiatanDetail(id)
  const kegiatan = detail.data
  const cover = useKegiatanCover(id, Boolean(kegiatan?.cover_url))
  const canWrite = canManage('absensi_kegiatan') && !allAsrama && Boolean(activeAsramaId)

  return (
    <div className="flex flex-col gap-6">
      <div>
        <ButtonLink to="/activity-attendance" variant="outline" size="sm">
          <ArrowLeft aria-hidden="true" />
          Kembali ke kegiatan
        </ButtonLink>
      </div>

      {detail.isLoading ? (
        <LoadingState rows={4} label="Memuat detail kegiatan…" />
      ) : detail.error ? (
        <QueryErrorState error={detail.error} onRetry={() => void detail.refetch()} />
      ) : kegiatan ? (
        <>
          <header className="flex flex-col gap-3">
            <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
              Detail Kegiatan
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <PixelHeading as="h1" size="lg">
                {kegiatan.nama}
              </PixelHeading>
              <KegiatanPublikasiBadge tampilDiPublik={kegiatan.tampil_di_publik} />
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {activeAsrama ? (
                <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
              ) : (
                <Badge variant="secondary">Semua Asrama</Badge>
              )}
            </div>
          </header>

          <section className="flex flex-col gap-4 rounded-base border-2 border-border bg-card p-4 shadow-shadow sm:p-5">
            <dl className="grid gap-3 text-sm sm:grid-cols-3">
              <div>
                <dt className="text-xs text-muted-foreground">Tanggal</dt>
                <dd className="font-medium">{formatTanggal(kegiatan.tanggal)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Waktu</dt>
                <dd className="font-medium">
                  {formatWaktu(kegiatan.waktu_mulai, kegiatan.waktu_selesai)}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Lokasi</dt>
                <dd className="font-medium">{kegiatan.lokasi || 'Belum diisi'}</dd>
              </div>
            </dl>
            {kegiatan.deskripsi ? (
              <div>
                <h2 className="text-sm font-semibold">Deskripsi</h2>
                <p className="mt-1 text-sm whitespace-pre-line text-muted-foreground">
                  {kegiatan.deskripsi}
                </p>
              </div>
            ) : null}
            {kegiatan.cover_url ? (
              <div className="flex flex-col gap-2">
                <h2 className="text-sm font-semibold">Cover</h2>
                {cover.isLoading ? (
                  <LoadingState rows={1} label="Memuat cover kegiatan…" />
                ) : cover.error ? (
                  <QueryErrorState error={cover.error} onRetry={() => void cover.refetch()} />
                ) : cover.data ? (
                  <CoverPreview blob={cover.data} alt={`Cover kegiatan ${kegiatan.nama}`} />
                ) : null}
              </div>
            ) : null}
          </section>

          {kegiatan.rekap ? <AbsensiRekap rekap={kegiatan.rekap} /> : null}
          {kegiatan.warga ? (
            <DaftarHadir kegiatanId={kegiatan.id} warga={kegiatan.warga} canWrite={canWrite} />
          ) : null}
        </>
      ) : null}
    </div>
  )
}
