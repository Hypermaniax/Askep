import { Plus, Search } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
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

import type { Kegiatan } from '../api'
import { PUBLIKASI_FILTER_OPTIONS, parsePublikasiFilter } from '../constants'
import { useKegiatanActions } from '../hooks/useKegiatanActions'
import { useKegiatanList } from '../hooks/useKegiatanList'
import { describeKegiatanError } from '../utils'
import { KegiatanFormDialog } from './KegiatanFormDialog'
import { KegiatanTable } from './KegiatanTable'

const PER_PAGE = 10

export function KegiatanManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId } = useActiveAsrama()
  const { canManage } = usePermissions()

  const qParam = searchParams.get('q') ?? ''
  const publikasiParam = searchParams.get('publikasi') ?? ''
  const tampilDiPublik = parsePublikasiFilter(publikasiParam || null)
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [search, setSearch] = useState(qParam)
  const debouncedSearch = useDebounce(search, 300)

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = useKegiatanList({
    q: debouncedSearch,
    tampil_di_publik: tampilDiPublik,
    page,
    perPage: PER_PAGE,
  })
  const { remove } = useKegiatanActions()

  const [formState, setFormState] = useState<{ kegiatan: Kegiatan | null } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Kegiatan | null>(null)

  const canWrite = canManage('absensi_kegiatan') && !allAsrama && Boolean(activeAsramaId)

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

  const openCreate = useCallback(() => setFormState({ kegiatan: null }), [])
  const openEdit = useCallback((item: Kegiatan) => setFormState({ kegiatan: item }), [])
  const closeForm = useCallback(() => setFormState(null), [])

  const openDelete = useCallback(
    (item: Kegiatan) => {
      remove.reset()
      setDeleteTarget(item)
    },
    [remove],
  )

  const handleConfirmDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await remove.mutateAsync(deleteTarget.id)
      setDeleteTarget(null)
    } catch {
      return
    }
  }, [deleteTarget, remove])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Layanan & Kegiatan
          </p>
          <PixelHeading as="h1" size="lg">
            Kegiatan
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Jadwalkan kegiatan asrama, kelola publikasi ke agenda publik, dan catat kehadiran warga.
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
              Tambah kegiatan
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan kegiatan seluruh asrama. Pilih asrama aktif di header untuk menambah,
            mengubah, atau menandai kehadiran.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar dan detail kegiatan. Aksi tambah, ubah, hapus, dan
            tandai kehadiran disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex flex-col gap-2 sm:max-w-sm sm:flex-1">
          <Label htmlFor="kegiatan-search">Cari kegiatan</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="kegiatan-search"
              type="search"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Cari nama, deskripsi, atau lokasi…"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 sm:max-w-xs sm:flex-1">
          <Label htmlFor="kegiatan-publikasi-filter">Filter publikasi</Label>
          <NativeSelect
            id="kegiatan-publikasi-filter"
            value={publikasiParam}
            onChange={(event) =>
              updateParams({ publikasi: event.target.value || null, page: null })
            }
          >
            {PUBLIKASI_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat kegiatan…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <KegiatanTable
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
        <KegiatanFormDialog
          key={formState.kegiatan?.id ?? 'new'}
          open
          kegiatan={formState.kegiatan}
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
        title="Hapus kegiatan?"
        description={
          deleteTarget
            ? `Kegiatan “${deleteTarget.nama}” akan dihapus permanen dari asrama aktif. Kegiatan yang sudah memiliki data absensi tidak dapat dihapus.`
            : ''
        }
        confirmLabel="Hapus kegiatan"
        onConfirm={() => void handleConfirmDelete()}
        isPending={remove.isPending}
        errorMessage={
          remove.error
            ? describeKegiatanError(remove.error, 'Kegiatan gagal dihapus. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
