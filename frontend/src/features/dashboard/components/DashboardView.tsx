import { useActiveAsrama } from '@/hooks/useActiveAsrama'

import { useDashboard } from '../hooks/useDashboard'
import { DashboardCalonView } from './DashboardCalonView'
import { DashboardMetricGrid } from './DashboardMetricGrid'
import { Badge } from '@/components/ui/badge'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'

const jenisLabel: Record<string, string> = {
  putra: 'Asrama Putra',
  putri: 'Asrama Putri',
}

export function DashboardView() {
  const { activeAsrama } = useActiveAsrama()
  const { data, isLoading, error, isFetching, refetch } = useDashboard()

  if (isLoading) {
    return (
      <div className="flex flex-col gap-6">
        <header className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Dashboard</p>
          <PixelHeading as="h1" size="lg">
            Dashboard
          </PixelHeading>
        </header>
        <LoadingState label="Memuat ringkasan dashboard…" />
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex flex-col gap-6">
        <header className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Dashboard</p>
          <PixelHeading as="h1" size="lg">
            Dashboard
          </PixelHeading>
        </header>
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      </div>
    )
  }

  if (data?.mode === 'calon_warga') {
    return <DashboardCalonView />
  }

  if (!data) {
    return (
      <div className="flex flex-col gap-6">
        <header className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Dashboard</p>
          <PixelHeading as="h1" size="lg">
            Dashboard
          </PixelHeading>
        </header>
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada ringkasan</EmptyTitle>
            <EmptyDescription>Data ringkasan dashboard belum tersedia.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      </div>
    )
  }

  const semuaAsrama = data.mode === 'semua_asrama'
  const namaLingkup = semuaAsrama
    ? 'Semua Asrama'
    : (data.asrama?.nama ?? activeAsrama?.nama ?? 'Asrama aktif')

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Dashboard</p>
          <PixelHeading as="h1" size="lg">
            Dashboard
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            {semuaAsrama
              ? 'Ringkasan gabungan seluruh asrama. Pilih asrama aktif di header untuk melihat rincian satu asrama.'
              : 'Ringkasan data asrama aktif sesuai izin menu Anda.'}
          </p>
        </div>
        <Badge variant={semuaAsrama ? 'secondary' : 'outline'}>
          {semuaAsrama ? 'Semua Asrama' : `Asrama aktif: ${namaLingkup}`}
        </Badge>
      </header>

      <section aria-labelledby="ringkasan-utama-heading" className="flex flex-col gap-3">
        <h2 id="ringkasan-utama-heading" className="text-sm font-semibold">
          {semuaAsrama ? 'Total semua asrama' : `Ringkasan ${namaLingkup}`}
        </h2>
        <DashboardMetricGrid ringkasan={data.ringkasan} />
      </section>

      {semuaAsrama && data.per_asrama && data.per_asrama.length > 0 ? (
        <section aria-labelledby="per-asrama-heading" className="flex flex-col gap-3">
          <h2 id="per-asrama-heading" className="text-sm font-semibold">
            Per asrama
          </h2>
          <div className="flex flex-col gap-4">
            {data.per_asrama.map((item) => (
              <article key={item.asrama.id} aria-label={`Ringkasan ${item.asrama.nama}`}>
                <Card>
                  <CardHeader>
                    <h3 className="font-heading text-lg leading-none font-semibold">
                      {item.asrama.nama}
                    </h3>
                    <CardDescription className="text-xs text-muted-foreground">
                      {jenisLabel[item.asrama.jenis] ?? item.asrama.jenis}
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <DashboardMetricGrid ringkasan={item.ringkasan} compact />
                  </CardContent>
                </Card>
              </article>
            ))}
          </div>
        </section>
      ) : null}

      {isFetching ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui ringkasan…
        </p>
      ) : null}
    </div>
  )
}
