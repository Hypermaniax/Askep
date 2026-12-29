import { ArrowLeft, ImageOff, Newspaper } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import { ButtonLink } from '@/components/ui/button-link'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { Skeleton } from '@/components/ui/skeleton'
import { PublicEmptyState, PublicErrorState } from '@/features/beranda/components/PublicStates'
import { useBeritaPublikDetail } from '@/features/beranda/hooks/useBeritaPublikDetail'
import { usePageMeta } from '@/hooks/usePageMeta'
import { ApiError, resolveApiAssetUrl } from '@/lib/api-client'
import { formatPublishedAt } from '@/lib/format'

export function BeritaDetailPage() {
  const { slug } = useParams<{ slug: string }>()
  const { data, isLoading, isError, error, refetch } = useBeritaPublikDetail(slug)

  usePageMeta({
    title: data ? `${data.judul} — Askep` : 'Berita — Askep',
    description: data?.ringkasan ?? 'Detail berita terbit dari asrama di Askep.',
  })

  const notFound = isError && error instanceof ApiError && error.status === 404

  return (
    <div className="flex flex-col gap-6">
      <Breadcrumb aria-label="Roti navigasi">
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/" />}>Beranda</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink render={<Link to="/berita" />}>Berita</BreadcrumbLink>
          </BreadcrumbItem>
          {data ? (
            <>
              <BreadcrumbSeparator />
              <BreadcrumbItem>
                <BreadcrumbPage className="line-clamp-1 font-semibold">{data.judul}</BreadcrumbPage>
              </BreadcrumbItem>
            </>
          ) : null}
        </BreadcrumbList>
      </Breadcrumb>

      {isLoading ? (
        <div className="flex flex-col gap-4" role="status" aria-label="Memuat detail berita">
          <Skeleton className="h-8 w-2/3" />
          <Skeleton className="h-5 w-40" />
          <Skeleton className="aspect-[16/8] w-full" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-11/12" />
          <Skeleton className="h-4 w-4/5" />
        </div>
      ) : notFound ? (
        <PublicEmptyState
          title="Berita tidak ditemukan"
          description="Berita tidak tersedia atau belum diterbitkan."
          icon={<Newspaper className="size-5" aria-hidden="true" />}
          action={
            <ButtonLink variant="neutral" to="/berita">
              <ArrowLeft className="size-4" aria-hidden="true" />
              Kembali ke daftar berita
            </ButtonLink>
          }
        />
      ) : isError ? (
        <PublicErrorState
          message="Detail berita belum dapat dimuat. Periksa koneksi lalu coba lagi."
          onRetry={() => void refetch()}
        />
      ) : data ? (
        <article className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center gap-2">
            {data.kategori ? <Badge variant="secondary">{data.kategori}</Badge> : null}
            <Badge variant="outline">{data.asrama_nama}</Badge>
            <span className="text-sm text-muted-foreground capitalize">
              Asrama {data.asrama_jenis}
            </span>
          </div>
          <PixelHeading as="h1" size="lg" className="max-w-4xl">
            {data.judul}
          </PixelHeading>
          {data.published_at ? (
            <p className="text-sm text-muted-foreground">
              Terbit{' '}
              <time dateTime={data.published_at}>{formatPublishedAt(data.published_at)}</time>
            </p>
          ) : null}

          {resolveApiAssetUrl(data.cover_url) ? (
            <div className="overflow-hidden border-2 border-border bg-accent shadow-shadow">
              <img
                src={resolveApiAssetUrl(data.cover_url) ?? undefined}
                alt={`Cover berita: ${data.judul}`}
                className="aspect-[16/8] w-full object-cover"
              />
            </div>
          ) : (
            <div
              className="hero-grid flex aspect-[16/6] w-full items-center justify-center border-2 border-border bg-accent shadow-shadow"
              role="img"
              aria-label={`Tidak ada cover untuk berita: ${data.judul}`}
            >
              <ImageOff className="size-8 text-foreground" aria-hidden="true" />
            </div>
          )}

          {data.ringkasan ? (
            <p className="max-w-3xl text-lg leading-relaxed font-medium text-foreground">
              {data.ringkasan}
            </p>
          ) : null}

          <div className="border-2 border-border bg-card p-5 shadow-shadow sm:p-8">
            <div className="whitespace-pre-wrap break-words text-base leading-relaxed text-foreground">
              {data.isi}
            </div>
          </div>

          <div>
            <ButtonLink variant="neutral" to="/berita">
              <ArrowLeft className="size-4" aria-hidden="true" />
              Kembali ke daftar berita
            </ButtonLink>
          </div>
        </article>
      ) : null}
    </div>
  )
}
