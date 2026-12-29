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
import { describeApiError } from '@/lib/api-errors'

import type { Kamar } from '../api'
import { KAMAR_ACTIVE_FILTER_OPTIONS, parseKamarAktifFilter } from '../constants'
import { useKamarActions } from '../hooks/useKamarActions'
import { useKamarList } from '../hooks/useKamarList'
import { KamarFormDialog } from './KamarFormDialog'
import { KamarTable } from './KamarTable'

const PER_PAGE = 10

type KamarManagerViewProps = {
  onOpenDetail: (kamar: Kamar) => void
}

export function KamarManagerView({ onOpenDetail }: KamarManagerViewProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId } = useActiveAsrama()
  const { canManage } = usePermissions()

  const qParam = searchParams.get('q') ?? ''
  const activeFilter = searchParams.get('status') ?? ''
  const aktif = parseKamarAktifFilter(activeFilter || null)
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const [search, setSearch] = useState(qParam)
  const debouncedSearch = useDebounce(search, 300)

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = useKamarList({
    aktif,
    q: debouncedSearch,
    page,
    perPage: PER_PAGE,
  })
  const { setActive } = useKamarActions()

  const [formState, setFormState] = useState<{ kamar: Kamar | null } | null>(null)
  const [toggleTarget, setToggleTarget] = useState<Kamar | null>(null)

  const canWrite = canManage('kamar') && !allAsrama && Boolean(activeAsramaId)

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

  const openCreate = useCallback(() => setFormState({ kamar: null }), [])
  const openEdit = useCallback((item: Kamar) => setFormState({ kamar: item }), [])
  const closeForm = useCallback(() => setFormState(null), [])

  const openToggle = useCallback(
    (item: Kamar) => {
      setActive.reset()
      setToggleTarget(item)
    },
    [setActive],
  )

  const handleConfirmToggle = useCallback(async () => {
    if (!toggleTarget) return
    try {
      await setActive.mutateAsync({ id: toggleTarget.id, isActive: !toggleTarget.is_active })
      setToggleTarget(null)
    } catch {
      return
    }
  }, [setActive, toggleTarget])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Data Asrama
          </p>
          <PixelHeading as="h1" size="lg">
            Kamar
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Kelola kamar, kapasitas, dan penghuni aktif pada asrama aktif.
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
              Tambah kamar
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan kamar seluruh asrama. Pilih asrama aktif di header untuk menambah
            atau mengubah kamar.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat detail kamar dan penghuninya. Aksi tambah dan ubah
            disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex flex-col gap-2 sm:max-w-sm sm:flex-1">
          <Label htmlFor="kamar-search">Cari kamar</Label>
          <div className="relative">
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="kamar-search"
              type="search"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Cari kode atau keterangan…"
              className="pl-9"
            />
          </div>
        </div>
        <div className="flex flex-col gap-2 sm:max-w-xs sm:flex-1">
          <Label htmlFor="kamar-status">Filter status</Label>
          <NativeSelect
            id="kamar-status"
            value={activeFilter}
            onChange={(event) => updateParams({ status: event.target.value || null, page: null })}
          >
            {KAMAR_ACTIVE_FILTER_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
      </div>

      {isLoading ? (
        <LoadingState label="Memuat kamar…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <KamarTable
          items={items}
          meta={meta}
          page={page}
          perPage={PER_PAGE}
          canWrite={canWrite}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onOpenDetail={onOpenDetail}
          onEdit={openEdit}
          onToggleActive={openToggle}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {formState ? (
        <KamarFormDialog
          key={formState.kamar?.id ?? 'new'}
          open
          kamar={formState.kamar}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(toggleTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setToggleTarget(null)
            setActive.reset()
          }
        }}
        title={toggleTarget?.is_active ? 'Nonaktifkan kamar?' : 'Aktifkan kamar?'}
        description={
          toggleTarget
            ? toggleTarget.is_active
              ? `Kamar “${toggleTarget.kode}” akan dinonaktifkan sehingga tidak dapat dipilih untuk penempatan atau pindah kamar. Kamar yang masih ditempati tetap menampilkan penghuninya.`
              : `Kamar “${toggleTarget.kode}” akan diaktifkan kembali dan dapat dipilih untuk penempatan atau pindah kamar.`
            : ''
        }
        confirmLabel={toggleTarget?.is_active ? 'Nonaktifkan kamar' : 'Aktifkan kamar'}
        onConfirm={() => void handleConfirmToggle()}
        isPending={setActive.isPending}
        errorMessage={
          setActive.error
            ? describeApiError(setActive.error, 'Status kamar gagal diperbarui. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
