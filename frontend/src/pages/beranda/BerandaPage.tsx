import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { HealthStatus } from '@/features/health/components/HealthStatus'

export function BerandaPage() {
  return (
    <div className="flex flex-col gap-8">
      <section className="border-2 border-foreground bg-card p-6 shadow-hard sm:p-10">
        <Badge variant="secondary">Portal Asrama Kepulauan Riau</Badge>
        <PixelHeading as="h1" size="xl" className="mt-4">
          ASKEP
        </PixelHeading>
        <p className="mt-4 max-w-2xl text-base leading-relaxed text-muted-foreground sm:text-lg">
          Portal informasi &amp; manajemen Asrama Kepulauan Riau.
        </p>
        <div className="mt-6 flex flex-wrap gap-3">
          <Button asChild>
            <Link to="/berita">Lihat Berita</Link>
          </Button>
          <Button variant="secondary" asChild>
            <Link to="/kegiatan">Agenda Kegiatan</Link>
          </Button>
        </div>
      </section>

      <section className="grid gap-6 md:grid-cols-2" aria-label="Status komponen">
        <Card>
          <CardHeader>
            <CardTitle>Status API</CardTitle>
            <CardDescription>Koneksi frontend ke layanan backend.</CardDescription>
          </CardHeader>
          <CardContent>
            <HealthStatus />
          </CardContent>
          <CardFooter>
            <p className="text-xs text-muted-foreground">Endpoint pemeriksaan: /healthz</p>
          </CardFooter>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Fondasi Tampilan</CardTitle>
            <CardDescription>Token tema dan komponen dasar Askep.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            <div className="flex flex-wrap gap-2">
              <Badge>Primary</Badge>
              <Badge variant="secondary">Secondary</Badge>
              <Badge variant="success">Sukses</Badge>
              <Badge variant="destructive">Gagal</Badge>
            </div>
            <p className="text-sm text-muted-foreground">
              Palet krem, biru elektrik, kuning, dan ink dengan sudut tegas.
            </p>
          </CardContent>
          <CardFooter className="gap-2">
            <Button size="sm">Tombol Utama</Button>
            <Button size="sm" variant="outline">
              Outline
            </Button>
          </CardFooter>
        </Card>
      </section>
    </div>
  )
}
