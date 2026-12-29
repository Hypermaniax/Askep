import { useState } from 'react'
import { ImageOff } from 'lucide-react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { resolveApiAssetUrl } from '@/lib/api-client'
import { cn } from '@/lib/utils'
import { formatPublishedAt } from '@/lib/format'

import type { BeritaPublik } from '../api'

export function BeritaCard({
  berita,
  headingLevel = 3,
}: {
  berita: BeritaPublik
  headingLevel?: 2 | 3
}) {
  const [coverFailed, setCoverFailed] = useState(false)
  const coverUrl = resolveApiAssetUrl(berita.cover_url)
  const tanggal = formatPublishedAt(berita.published_at)

  return (
    <Link
      to={`/berita/${berita.slug}`}
      className="group block h-full rounded-base outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
    >
      <Card className="h-full gap-0 overflow-hidden py-0 transition-[transform,box-shadow] duration-150 ease-out group-hover:-translate-y-0.5 group-hover:shadow-[6px_6px_0_#111111] motion-reduce:transition-none motion-reduce:group-hover:translate-y-0">
        <div className="relative aspect-[16/10] overflow-hidden border-b-2 border-border bg-accent">
          {coverUrl && !coverFailed ? (
            <img
              src={coverUrl}
              alt={`Cover berita: ${berita.judul}`}
              loading="lazy"
              className="h-full w-full object-cover"
              onError={() => setCoverFailed(true)}
            />
          ) : (
            <div
              className="hero-grid flex h-full w-full items-center justify-center bg-accent"
              role="img"
              aria-label={`Tidak ada cover untuk berita: ${berita.judul}`}
            >
              <ImageOff className="size-8 text-foreground" aria-hidden="true" />
            </div>
          )}
        </div>
        <CardHeader className="gap-2 px-4 pt-4">
          <div className="flex flex-wrap items-center gap-2">
            {berita.kategori ? <Badge variant="secondary">{berita.kategori}</Badge> : null}
            <Badge variant="outline">{berita.asrama_nama}</Badge>
          </div>
          <CardTitle
            role="heading"
            aria-level={headingLevel}
            className="font-display text-base leading-relaxed tracking-wide uppercase sm:text-lg"
          >
            {berita.judul}
          </CardTitle>
        </CardHeader>
        <CardContent className="flex flex-1 flex-col gap-3 px-4 pb-4">
          {berita.ringkasan ? (
            <p className="line-clamp-3 text-sm leading-relaxed text-muted-foreground">
              {berita.ringkasan}
            </p>
          ) : null}
          <div className="mt-auto flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
            {tanggal ? (
              <time dateTime={berita.published_at ?? undefined}>{tanggal}</time>
            ) : (
              <span>Tanggal belum tersedia</span>
            )}
            <span className="font-medium capitalize">Asrama {berita.asrama_jenis}</span>
          </div>
        </CardContent>
        <CardFooter
          className={cn('border-t-2 border-border bg-muted/40 px-4 py-3 text-sm font-heading')}
        >
          Baca selengkapnya
          <span aria-hidden="true" className="ml-1">
            →
          </span>
        </CardFooter>
      </Card>
    </Link>
  )
}
