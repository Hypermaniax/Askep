import { ButtonLink } from '@/components/ui/button-link'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { Link } from 'react-router-dom'

import { formatPublishedAt } from '@/lib/format'
import { useAuth } from '@/lib/auth-context'
import { describeApiError } from '@/lib/api-errors'

import { JENIS_ASRAMA_LABEL } from '../constants'
import { usePendaftaranActions } from '../hooks/usePendaftaranActions'
import { usePendaftaranSaya } from '../hooks/usePendaftaranSaya'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { ChangeAsramaSection } from './ChangeAsramaSection'
import { PendaftaranDokumenList } from './PendaftaranDokumenList'
import { PendaftaranForm } from './PendaftaranForm'
import { PendaftaranStatusBadge } from './PendaftaranStatusBadge'

export function PendaftaranCalonView() {
  const { user } = useAuth()
  const { pendaftaran, riwayat, asramas, isLoading, error, refetch } = usePendaftaranSaya()
  const { downloadDokumen } = usePendaftaranActions()
  const downloadingId = downloadDokumen.isPending ? (downloadDokumen.variables?.id ?? null) : null
  const downloadError = downloadDokumen.error
    ? describeApiError(downloadDokumen.error, 'Dokumen gagal diunduh. Coba lagi.')
    : null

  if (!user) return null

  const openAsramas = asramas.filter((item) => item.pendaftaran_dibuka)
  const showForm = !pendaftaran || pendaftaran.status === 'rejected'

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Pendaftaran</p>
        <PixelHeading as="h1" size="lg">
          Pendaftaran warga
        </PixelHeading>
        <p className="max-w-2xl text-sm text-muted-foreground">
          Pilih asrama tujuan, lengkapi data dan dokumen, lalu pantau status pendaftaran Anda di
          halaman ini.
        </p>
      </header>

      {isLoading ? (
        <LoadingState label="Memuat pendaftaran…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <>
          {pendaftaran ? (
            <section
              aria-labelledby="status-pendaftaran-heading"
              className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
            >
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <h2
                    id="status-pendaftaran-heading"
                    className="font-display text-sm tracking-[0.12em] text-primary uppercase"
                  >
                    Status pendaftaran
                  </h2>
                  <p className="mt-2 text-lg font-bold">{pendaftaran.asrama_nama}</p>
                  <p className="text-sm text-muted-foreground">
                    {JENIS_ASRAMA_LABEL[pendaftaran.asrama_jenis] ?? pendaftaran.asrama_jenis}
                  </p>
                </div>
                <PendaftaranStatusBadge status={pendaftaran.status} />
              </div>

              <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-xs text-muted-foreground">Diajukan</dt>
                  <dd className="font-medium">{formatPublishedAt(pendaftaran.created_at)}</dd>
                </div>
                {pendaftaran.reviewed_at ? (
                  <div>
                    <dt className="text-xs text-muted-foreground">Ditinjau</dt>
                    <dd className="font-medium">{formatPublishedAt(pendaftaran.reviewed_at)}</dd>
                  </div>
                ) : null}
                {pendaftaran.alamat ? (
                  <div className="sm:col-span-2">
                    <dt className="text-xs text-muted-foreground">Alamat</dt>
                    <dd>{pendaftaran.alamat}</dd>
                  </div>
                ) : null}
                {pendaftaran.catatan ? (
                  <div className="sm:col-span-2">
                    <dt className="text-xs text-muted-foreground">Catatan</dt>
                    <dd className="whitespace-pre-line">{pendaftaran.catatan}</dd>
                  </div>
                ) : null}
              </dl>

              {pendaftaran.status === 'pending' ? (
                <Alert className="mt-4">
                  <AlertTitle>Menunggu persetujuan</AlertTitle>
                  <AlertDescription>
                    Pendaftaran Anda sedang ditinjau pengelola asrama. Anda masih dapat mengganti
                    asrama tujuan selama status menunggu.
                  </AlertDescription>
                </Alert>
              ) : null}
              {pendaftaran.status === 'approved' ? (
                <Alert className="mt-4">
                  <AlertTitle>Pendaftaran disetujui</AlertTitle>
                  <AlertDescription>
                    Anda sudah terdaftar sebagai warga {pendaftaran.asrama_nama}. Muat ulang halaman
                    atau masuk kembali jika menu warga belum muncul di sidebar.
                  </AlertDescription>
                </Alert>
              ) : null}
              {pendaftaran.status === 'rejected' ? (
                <Alert variant="destructive" className="mt-4">
                  <AlertTitle>Pendaftaran ditolak</AlertTitle>
                  <AlertDescription>
                    {pendaftaran.alasan_penolakan || 'Alasan penolakan belum dicantumkan.'}
                  </AlertDescription>
                </Alert>
              ) : null}

              <div className="mt-5">
                <h3 className="mb-2 text-sm font-semibold">Dokumen</h3>
                {downloadError ? (
                  <Alert variant="destructive" className="mb-3">
                    <AlertTitle>Gagal mengunduh dokumen</AlertTitle>
                    <AlertDescription>{downloadError}</AlertDescription>
                  </Alert>
                ) : null}
                <PendaftaranDokumenList
                  dokumen={pendaftaran.dokumen}
                  onDownload={(dokumen) => downloadDokumen.mutate(dokumen)}
                  downloadingId={downloadingId}
                />
              </div>
            </section>
          ) : null}

          {pendaftaran?.status === 'pending' ? (
            <ChangeAsramaSection
              key={`${pendaftaran.id}-${pendaftaran.asrama_id}`}
              asramas={openAsramas}
              currentAsramaId={pendaftaran.asrama_id}
            />
          ) : null}

          {showForm ? (
            openAsramas.length > 0 ? (
              <PendaftaranForm user={user} asramas={openAsramas} />
            ) : (
              <Empty>
                <EmptyHeader>
                  <EmptyTitle>Pendaftaran sedang ditutup</EmptyTitle>
                  <EmptyDescription>
                    Belum ada asrama aktif yang membuka pendaftaran saat ini. Silakan coba lagi
                    nanti.
                  </EmptyDescription>
                </EmptyHeader>
              </Empty>
            )
          ) : null}

          {pendaftaran?.status === 'approved' ? (
            <div className="flex flex-wrap gap-3">
              <ButtonLink to="/dashboard" variant="neutral">
                Buka Dashboard
              </ButtonLink>
              <ButtonLink to="/profile" variant="outline">
                Lihat Profil
              </ButtonLink>
            </div>
          ) : null}

          {riwayat.length > 1 ? (
            <section
              aria-labelledby="riwayat-pendaftaran-heading"
              className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
            >
              <h2
                id="riwayat-pendaftaran-heading"
                className="font-display text-sm tracking-[0.12em] text-primary uppercase"
              >
                Riwayat pendaftaran
              </h2>
              <ul className="mt-4 flex flex-col gap-3">
                {riwayat.map((item) => (
                  <li
                    key={item.id}
                    className="flex flex-wrap items-start justify-between gap-3 border-b-2 border-dashed border-border pb-3 last:border-b-0 last:pb-0"
                  >
                    <div className="flex flex-col gap-1">
                      <span className="text-sm font-semibold">{item.asrama_nama}</span>
                      <span className="text-xs text-muted-foreground">
                        {formatPublishedAt(item.created_at)}
                      </span>
                      {item.status === 'rejected' && item.alasan_penolakan ? (
                        <span className="text-xs text-destructive">
                          Alasan: {item.alasan_penolakan}
                        </span>
                      ) : null}
                    </div>
                    <PendaftaranStatusBadge status={item.status} />
                  </li>
                ))}
              </ul>
              <p className="mt-4 text-xs text-muted-foreground">
                Data pendaftaran bersifat pribadi. Lihat{' '}
                <Link
                  to="/profile"
                  className="font-semibold text-primary underline underline-offset-4"
                >
                  profil
                </Link>{' '}
                untuk memperbarui data diri.
              </p>
            </section>
          ) : null}
        </>
      )}
    </div>
  )
}
