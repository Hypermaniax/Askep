import { Link } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { ButtonLink } from '@/components/ui/button-link'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { usePageMeta } from '@/hooks/usePageMeta'
import { formatPublishedAt } from '@/lib/format'

import { JENIS_ASRAMA_LABEL } from '../constants'
import { usePendaftaranSaya } from '../hooks/usePendaftaranSaya'
import { PendaftaranStatusBadge } from './PendaftaranStatusBadge'

export function CalonDashboardView() {
  usePageMeta({
    title: 'Dashboard — Askep',
    description: 'Pantau status pendaftaran warga asrama Anda.',
  })

  const { pendaftaran, isLoading, error, refetch } = usePendaftaranSaya()

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Dashboard</p>
        <PixelHeading as="h1" size="lg">
          Status pendaftaran
        </PixelHeading>
        <p className="max-w-2xl text-sm text-muted-foreground">
          Pantau status pendaftaran Anda dan lanjutkan ke halaman pendaftaran bila diperlukan.
        </p>
      </header>

      {isLoading ? (
        <LoadingState label="Memuat status pendaftaran…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : pendaftaran ? (
        <Card className="max-w-2xl">
          <CardHeader>
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <CardTitle>{pendaftaran.asrama_nama}</CardTitle>
                <CardDescription>
                  {JENIS_ASRAMA_LABEL[pendaftaran.asrama_jenis] ?? pendaftaran.asrama_jenis} ·
                  diajukan {formatPublishedAt(pendaftaran.created_at)}
                </CardDescription>
              </div>
              <PendaftaranStatusBadge status={pendaftaran.status} />
            </div>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            {pendaftaran.status === 'pending' ? (
              <Alert>
                <AlertTitle>Menunggu persetujuan</AlertTitle>
                <AlertDescription>
                  Pendaftaran Anda sedang ditinjau pengelola asrama.
                </AlertDescription>
              </Alert>
            ) : null}
            {pendaftaran.status === 'approved' ? (
              <Alert>
                <AlertTitle>Pendaftaran disetujui</AlertTitle>
                <AlertDescription>
                  Anda sudah terdaftar sebagai warga {pendaftaran.asrama_nama}.
                </AlertDescription>
              </Alert>
            ) : null}
            {pendaftaran.status === 'rejected' ? (
              <Alert variant="destructive">
                <AlertTitle>Pendaftaran ditolak</AlertTitle>
                <AlertDescription>
                  {pendaftaran.alasan_penolakan || 'Alasan penolakan belum dicantumkan.'}
                </AlertDescription>
              </Alert>
            ) : null}
            <div className="flex flex-wrap items-center gap-3">
              <ButtonLink to="/registrations" size="sm">
                {pendaftaran.status === 'pending' ? 'Lihat pendaftaran' : 'Buka pendaftaran'}
              </ButtonLink>
              <Link
                to="/profile"
                className="text-sm font-semibold text-primary underline underline-offset-4"
              >
                Perbarui profil
              </Link>
            </div>
          </CardContent>
        </Card>
      ) : (
        <Card className="max-w-2xl">
          <CardHeader>
            <CardTitle>Belum ada pendaftaran</CardTitle>
            <CardDescription>
              Pilih asrama yang membuka pendaftaran dan kirim formulir pendaftaran Anda.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ButtonLink to="/registrations" size="sm">
              Mulai pendaftaran
            </ButtonLink>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
