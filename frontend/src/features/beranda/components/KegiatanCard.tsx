import { CalendarDays, Clock, ImageOff, MapPin } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { resolveApiAssetUrl } from '@/lib/api-client'
import { formatTanggal, formatWaktu } from '@/lib/format'

import type { KegiatanPublik } from '../api'

export function KegiatanCard({ kegiatan }: { kegiatan: KegiatanPublik }) {
  const coverUrl = resolveApiAssetUrl(kegiatan.cover_url)
  const tanggal = formatTanggal(kegiatan.tanggal)
  const waktu = formatWaktu(kegiatan.waktu_mulai, kegiatan.waktu_selesai)

  return (
    <Card className="h-full gap-0 overflow-hidden py-0">
      <div className="relative aspect-[16/9] overflow-hidden border-b-2 border-border bg-secondary">
        {coverUrl ? (
          <img
            src={coverUrl}
            alt={`Cover kegiatan: ${kegiatan.nama}`}
            loading="lazy"
            className="h-full w-full object-cover"
          />
        ) : (
          <div
            className="hero-grid flex h-full w-full items-center justify-center bg-secondary"
            role="img"
            aria-label={`Tidak ada cover untuk kegiatan: ${kegiatan.nama}`}
          >
            <ImageOff className="size-7 text-secondary-foreground" aria-hidden="true" />
          </div>
        )}
      </div>
      <CardHeader className="gap-2 px-4 pt-4">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="neutral">{kegiatan.asrama_nama}</Badge>
        </div>
        <CardTitle role="heading" aria-level={3} className="text-lg leading-snug font-bold">
          {kegiatan.nama}
        </CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-2 px-4 pb-4 text-sm text-muted-foreground">
        <p className="flex items-start gap-2">
          <CalendarDays className="mt-0.5 size-4 shrink-0 text-foreground" aria-hidden="true" />
          <span>
            <time dateTime={kegiatan.tanggal}>{tanggal || kegiatan.tanggal}</time>
            {waktu ? (
              <span className="mt-0.5 flex items-center gap-1.5">
                <Clock className="size-3.5 shrink-0" aria-hidden="true" />
                {waktu}
              </span>
            ) : null}
          </span>
        </p>
        <p className="flex items-start gap-2">
          <MapPin className="mt-0.5 size-4 shrink-0 text-foreground" aria-hidden="true" />
          <span>{kegiatan.lokasi?.trim() || 'Lokasi belum ditentukan'}</span>
        </p>
      </CardContent>
    </Card>
  )
}
