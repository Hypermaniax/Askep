import { Link } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { ButtonLink } from '@/components/ui/button-link'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { formatPublishedAt } from '@/lib/format'

import type { DashboardPendaftaranStatus } from '../api'
import { useDashboard } from '../hooks/useDashboard'

const statusLabel: Record<DashboardPendaftaranStatus['status'], string> = {
  pending: 'Menunggu',
  approved: 'Disetujui',
  rejected: 'Ditolak',
}

const statusVariant: Record<
  DashboardPendaftaranStatus['status'],
  'secondary' | 'success' | 'destructive'
> = {
  pending: 'secondary',
  approved: 'success',
  rejected: 'destructive',
}

export function DashboardCalonView() {
  const { data, isLoading, error, refetch } = useDashboard()
  const pendaftaran = data?.pendaftaran ?? null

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
              <div className="flex flex-col gap-1.5">
                <h2 className="font-heading text-lg leading-none font-semibold">
                  {pendaftaran.asrama_nama}
                </h2>
                <CardDescription className="text-xs text-muted-foreground">
                  Diajukan {formatPublishedAt(pendaftaran.created_at)}
                  {pendaftaran.reviewed_at
                    ? ` · ditinjau ${formatPublishedAt(pendaftaran.reviewed_at)}`
                    : ''}
                </CardDescription>
              </div>
              <Badge variant={statusVariant[pendaftaran.status]}>
                {statusLabel[pendaftaran.status]}
              </Badge>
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
            {pendaftaran.catatan ? (
              <p className="text-sm">
                <span className="font-medium">Catatan pendaftaran:</span> {pendaftaran.catatan}
              </p>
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
            <h2 className="font-heading text-lg leading-none font-semibold">
              Belum ada pendaftaran
            </h2>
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
