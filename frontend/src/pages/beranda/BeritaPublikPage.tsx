import { RotateCcw } from 'lucide-react'
import { useSearchParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { ButtonLink } from '@/components/ui/button-link'
import { Card, CardContent } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { BeritaCard } from '@/features/beranda/components/BeritaCard'
import {
  CardGridSkeleton,
  PublicEmptyState,
  PublicErrorState,
  PublicLoadingLabel,
} from '@/features/beranda/components/PublicStates'
import { PublicPagination } from '@/features/beranda/components/PublicPagination'
import { useBeritaFilterOptions } from '@/features/beranda/hooks/useBeritaFilterOptions'
import { useBeritaPublikList } from '@/features/beranda/hooks/useBeritaPublikList'
import { usePageMeta } from '@/hooks/usePageMeta'

const PER_PAGE = 9

function parsePage(value: string | null): number {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 1
}

export function BeritaPublikPage() {
  usePageMeta({
    title: 'Berita — Askep',
    description:
      'Daftar berita terbit dari asrama di Askep, lengkap dengan kategori dan asal asrama.',
  })

  const [searchParams, setSearchParams] = useSearchParams()
  const page = parsePage(searchParams.get('page'))
  const kategori = searchParams.get('kategori')?.trim() ?? ''
  const asramaId = searchParams.get('asrama_id')?.trim() ?? ''

  const { data, isLoading, isError, refetch } = useBeritaPublikList({
    page,
    per_page: PER_PAGE,
    kategori: kategori || undefined,
    asrama_id: asramaId || undefined,
  })
  const optionsQuery = useBeritaFilterOptions()
  const items = data?.items ?? []
  const total = data?.meta.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / PER_PAGE))
  const hasFilter = Boolean(kategori || asramaId)
  const options = optionsQuery.data

  function updateFilter(key: 'kategori' | 'asrama_id', value: string) {
    const next = new URLSearchParams(searchParams)
    if (value) {
      next.set(key, value)
    } else {
      next.delete(key)
    }
    next.delete('page')
    setSearchParams(next)
  }

  function resetFilters() {
    setSearchParams(new URLSearchParams())
  }

  function buildPageHref(targetPage: number): string {
    const next = new URLSearchParams(searchParams)
    next.set('page', String(targetPage))
    return `/berita?${next.toString()}`
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">Informasi</p>
        <PixelHeading as="h1" size="lg">
          Berita
        </PixelHeading>
        <p className="max-w-2xl text-muted-foreground">
          Berita terbaru yang diterbitkan oleh asrama di Askep.
        </p>
      </div>

      <Card>
        <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-[1fr_1fr_auto] lg:items-end">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="filter-kategori">Kategori</Label>
            <NativeSelect
              id="filter-kategori"
              value={kategori}
              disabled={optionsQuery.isLoading}
              onChange={(event) => updateFilter('kategori', event.target.value)}
            >
              <NativeSelectOption value="">Semua kategori</NativeSelectOption>
              {kategori && !options?.kategori.includes(kategori) ? (
                <NativeSelectOption value={kategori}>{kategori}</NativeSelectOption>
              ) : null}
              {options?.kategori.map((item) => (
                <NativeSelectOption key={item} value={item}>
                  {item}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="filter-asrama">Asrama</Label>
            <NativeSelect
              id="filter-asrama"
              value={asramaId}
              disabled={optionsQuery.isLoading}
              onChange={(event) => updateFilter('asrama_id', event.target.value)}
            >
              <NativeSelectOption value="">Semua asrama</NativeSelectOption>
              {asramaId && !options?.asrama.some((item) => item.id === asramaId) ? (
                <NativeSelectOption value={asramaId}>Asrama terpilih</NativeSelectOption>
              ) : null}
              {options?.asrama.map((item) => (
                <NativeSelectOption key={item.id} value={item.id}>
                  {item.nama}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </div>
          <div className="flex items-end">
            <Button
              type="button"
              variant="neutral"
              size="sm"
              className="w-full sm:w-auto"
              disabled={!hasFilter}
              onClick={resetFilters}
            >
              <RotateCcw className="size-3.5" aria-hidden="true" />
              Reset filter
            </Button>
          </div>
        </CardContent>
      </Card>

      {isLoading ? (
        <>
          <PublicLoadingLabel label="Memuat berita..." />
          <CardGridSkeleton count={6} />
        </>
      ) : isError ? (
        <PublicErrorState
          message="Daftar berita belum dapat dimuat. Periksa koneksi lalu coba lagi."
          onRetry={() => void refetch()}
        />
      ) : items.length === 0 ? (
        <PublicEmptyState
          title={hasFilter ? 'Tidak ada berita yang cocok' : 'Belum ada berita terbit'}
          description={
            hasFilter
              ? 'Coba ubah atau hapus filter untuk melihat berita lainnya.'
              : 'Berita yang diterbitkan pengelola asrama akan tampil di sini.'
          }
          action={
            hasFilter ? (
              <Button variant="neutral" size="sm" onClick={resetFilters}>
                <RotateCcw className="size-3.5" aria-hidden="true" />
                Reset filter
              </Button>
            ) : (
              <ButtonLink variant="neutral" size="sm" to="/">
                Kembali ke beranda
              </ButtonLink>
            )
          }
        />
      ) : (
        <>
          <p className="text-sm text-muted-foreground" role="status">
            Menampilkan {items.length} dari {total} berita
            {page > 1 ? ` · halaman ${page}` : ''}
          </p>
          <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
            {items.map((berita) => (
              <BeritaCard key={berita.id} berita={berita} headingLevel={2} />
            ))}
          </div>
          <PublicPagination page={page} totalPages={totalPages} buildHref={buildPageHref} />
        </>
      )}
    </div>
  )
}
