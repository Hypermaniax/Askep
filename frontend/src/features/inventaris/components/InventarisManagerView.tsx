import { Plus, Search } from 'lucide-react'
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { usePermissions } from '@/hooks/usePermissions'
import { describeApiError } from '@/lib/api-errors'

import type { Inventaris, InventarisKondisi, InventarisLokasi } from '../api'
import {
  KATEGORI_SUGGESTIONS,
  KONDISI_FILTER_OPTIONS,
  LOKASI_FILTER_OPTIONS,
  parseKondisiFilter,
  parseLokasiFilter,
} from '../constants'
import { useInventarisActions } from '../hooks/useInventarisActions'
import { useInventarisList } from '../hooks/useInventarisList'
import { InventarisFormDialog } from './InventarisFormDialog'
import { InventarisTable } from './InventarisTable'

const PER_PAGE = 10

type InventarisManagerViewProps = {
  renderDataActions?: (filters: {
    lokasi: InventarisLokasi | ''
    kategori: string
    kondisi: InventarisKondisi | ''
    q: string
  }) => ReactNode
}

export function InventarisManagerView({ renderDataActions }: InventarisManagerViewProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId } = useActiveAsrama()
  const { canManage } = usePermissions()

  const qParam = searchParams.get('q') ?? ''
  const kategoriParam = searchParams.get('kategori') ?? ''
  const lokasiParam = searchParams.get('lokasi') ?? ''
  const kondisiParam = searchParams.get('kondisi') ?? ''
  const lokasi = parseLokasiFilter(lokasiParam || null)
  const kondisi = parseKondisiFilter(kondisiParam || null)
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [search, setSearch] = useState(qParam)
  const [kategori, setKategori] = useState(kategoriParam)
  const debouncedSearch = useDebounce(search, 300)
  const debouncedKategori = useDebounce(kategori, 300)

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = useInventarisList({
    lokasi: lokasi || undefined,
    kategori: debouncedKategori,
    kondisi: kondisi || undefined,
    q: debouncedSearch,
    page,
    perPage: PER_PAGE,
  })
  const { remove } = useInventarisActions()

  const [formState, setFormState] = useState<{ inventaris: Inventaris | null } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Inventaris | null>(null)

  const canWrite = canManage('inventaris') && !allAsrama && Boolean(activeAsramaId)

  const updateParams = useCallback(
    (changes: Record<string, string | null>) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous)
          for (const [key, value] of Object.entries(changes)) {
            if (value === null || value === '') next.delete(key)
            else next.set(key, value)
          }
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  useEffect(() => {
    if (debouncedSearch === qParam) return
    updateParams({ q: debouncedSearch.trim() || null, page: null })
  }, [debouncedSearch, qParam, updateParams])

  useEffect(() => {
    if (debouncedKategori === kategoriParam) return
    updateParams({ kategori: debouncedKategori.trim() || null, page: null })
  }, [debouncedKategori, kategoriParam, updateParams])

  const openCreate = useCallback(() => setFormState({ inventaris: null }), [])
  const openEdit = useCallback((item: Inventaris) => setFormState({ inventaris: item }), [])
  const closeForm = useCallback(() => setFormState(null), [])

  const openDelete = useCallback(
    (item: Inventaris) => {
      remove.reset()
      setDeleteTarget(item)
    },
    [remove, setDeleteTarget],
  )

  const handleConfirmDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await remove.mutateAsync(deleteTarget.id)
      setDeleteTarget(null)
    } catch {
      return
    }
  }, [deleteTarget, remove, setDeleteTarget])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Data Asrama
          </p>
          <PixelHeading as="h1" size="lg">
            Inventaris &amp; Fasilitas
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Kelola barang inventaris per kamar dan fasilitas umum pada asrama aktif.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
          {canWrite ? (
            <Button type="button" onClick={openCreate}>
              <Plus aria-hidden="true" />
              Tambah inventaris
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan inventaris seluruh asrama. Pilih asrama aktif di header untuk
            menambah, mengubah, mengimpor, atau mengekspor inventaris.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar inventaris. Aksi tambah, ubah, dan hapus disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      {renderDataActions?.({ lokasi, kategori: kategoriParam, kondisi, q: qParam })}

      <div className="flex flex-col gap-3 md:flex-row md:flex-wrap md:items-end">
        <div className="flex flex-col gap-2 md:min-w-60 md:flex-1">
          <Label htmlFor="inventaris-search">Cari inventaris</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="inventaris-search"
              type="search"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Cari nama, kategori, atau catatan…"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 md:w-44">
          <Label htmlFor="inventaris-lokasi-filter">Filter lokasi</Label>
          <NativeSelect
            id="inventaris-lokasi-filter"
            value={lokasiParam}
            onChange={(event) => updateParams({ lokasi: event.target.value || null, page: null })}
          >
            {LOKASI_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-2 md:w-48">
          <Label htmlFor="inventaris-kategori-filter">Filter kategori</Label>
          <Input
            id="inventaris-kategori-filter"
            list="inventaris-kategori-filter-options"
            value={kategori}
            onChange={(event) => setKategori(event.target.value)}
            placeholder="Mis. Elektronik"
            autoComplete="off"
          />
          <datalist id="inventaris-kategori-filter-options">
            {KATEGORI_SUGGESTIONS.map((item) => (
              <option key={item} value={item} />
            ))}
          </datalist>
        </div>
        <div className="flex flex-col gap-2 md:w-44">
          <Label htmlFor="inventaris-kondisi-filter">Filter kondisi</Label>
          <NativeSelect
            id="inventaris-kondisi-filter"
            value={kondisiParam}
            onChange={(event) => updateParams({ kondisi: event.target.value || null, page: null })}
          >
            {KONDISI_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat inventaris…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <InventarisTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          canWrite={canWrite}
          showAsrama={allAsrama}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onEdit={openEdit}
          onDelete={openDelete}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {formState ? (
        <InventarisFormDialog
          key={formState.inventaris?.id ?? 'new'}
          open
          inventaris={formState.inventaris}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setDeleteTarget(null)
            remove.reset()
          }
        }}
        title="Hapus inventaris?"
        description={
          deleteTarget
            ? `Inventaris “${deleteTarget.nama}” (${deleteTarget.kamar_id ? `Kamar ${deleteTarget.kamar_kode}` : 'Fasilitas umum'}) akan dihapus permanen dari asrama aktif.`
            : ''
        }
        confirmLabel="Hapus inventaris"
        onConfirm={() => void handleConfirmDelete()}
        isPending={remove.isPending}
        errorMessage={
          remove.error
            ? describeApiError(remove.error, 'Inventaris gagal dihapus. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
