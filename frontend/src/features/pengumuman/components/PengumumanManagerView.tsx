import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'

import type { Pengumuman } from '../api'
import { PENGUMUMAN_PER_PAGE } from '../constants'
import { usePengumumanActions } from '../hooks/usePengumumanActions'
import { usePengumumanList } from '../hooks/usePengumumanList'
import { describePengumumanError } from '../utils'
import { PengumumanActionError, PengumumanCard } from './PengumumanCard'
import { PengumumanFormDialog } from './PengumumanFormDialog'

export function PengumumanManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { activeAsrama, activeAsramaId } = useActiveAsrama()
  const { canManage } = usePermissions()

  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? Math.floor(rawPage) : 1

  const { items, meta, allAsrama, isLoading, isFetching, error, refetch } = usePengumumanList({
    page,
    perPage: PENGUMUMAN_PER_PAGE,
  })
  const { publish, unpublish, remove } = usePengumumanActions()

  const [formState, setFormState] = useState<{ pengumuman: Pengumuman | null } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Pengumuman | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const canWrite = canManage('pengumuman') && !allAsrama && Boolean(activeAsramaId)

  const updatePage = useCallback(
    (nextPage: number) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous)
          if (nextPage <= 1) next.delete('page')
          else next.set('page', String(nextPage))
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const openCreate = useCallback(() => setFormState({ pengumuman: null }), [])
  const openEdit = useCallback((item: Pengumuman) => setFormState({ pengumuman: item }), [])
  const closeForm = useCallback(() => setFormState(null), [])

  const handleTogglePublish = useCallback(
    async (item: Pengumuman) => {
      setActionError(null)
      try {
        if (item.is_published) {
          await unpublish.mutateAsync(item.id)
        } else {
          await publish.mutateAsync(item.id)
        }
      } catch (actionFailure) {
        setActionError(
          describePengumumanError(actionFailure, 'Status publikasi gagal diubah. Coba lagi.'),
        )
      }
    },
    [publish, unpublish],
  )

  const openDelete = useCallback(
    (item: Pengumuman) => {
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

  const togglePendingId = publish.isPending
    ? publish.variables
    : unpublish.isPending
      ? unpublish.variables
      : null

  const totalPages = Math.max(1, Math.ceil(meta.total / PENGUMUMAN_PER_PAGE))
  const start = meta.total === 0 ? 0 : (page - 1) * PENGUMUMAN_PER_PAGE + 1
  const end = Math.min(meta.total, page * PENGUMUMAN_PER_PAGE)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Layanan & Kegiatan
          </p>
          <PixelHeading as="h1" size="lg">
            Pengumuman
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Kelola pengumuman asrama sebagai draf atau terbitkan untuk dibaca warga.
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
              Buat pengumuman
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar menampilkan pengumuman seluruh asrama, termasuk draf. Pilih asrama aktif di
            header untuk membuat, mengubah, menerbitkan, atau menghapus pengumuman.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat membaca pengumuman yang sudah terbit pada asrama aktif ini.
          </AlertDescription>
        </Alert>
      ) : null}

      <PengumumanActionError message={actionError} />

      {isLoading ? (
        <LoadingState label="Memuat pengumuman…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada pengumuman</EmptyTitle>
            <EmptyDescription>
              {canWrite
                ? 'Belum ada pengumuman pada asrama aktif ini. Buat pengumuman pertama sebagai draf.'
                : 'Belum ada pengumuman yang diterbitkan untuk asrama aktif ini.'}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <>
          <div className="flex flex-col gap-4">
            {items.map((item) => (
              <PengumumanCard
                key={item.id}
                item={item}
                canWrite={canWrite}
                showAsrama={allAsrama}
                isToggling={togglePendingId === item.id}
                onEdit={openEdit}
                onTogglePublish={(target) => void handleTogglePublish(target)}
                onDelete={openDelete}
              />
            ))}
          </div>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted-foreground">
              Menampilkan {start}–{end} dari {meta.total} data
            </p>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => updatePage(page - 1)}
                disabled={page <= 1}
              >
                Sebelumnya
              </Button>
              <span className="text-xs font-semibold">
                {page} / {totalPages}
              </span>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => updatePage(page + 1)}
                disabled={page >= totalPages}
              >
                Berikutnya
              </Button>
            </div>
          </div>
        </>
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {formState ? (
        <PengumumanFormDialog
          key={formState.pengumuman?.id ?? 'new'}
          open
          pengumuman={formState.pengumuman}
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
        title="Hapus pengumuman?"
        description={
          deleteTarget
            ? `Pengumuman “${deleteTarget.judul}” akan dihapus permanen dari asrama aktif.`
            : ''
        }
        confirmLabel="Hapus pengumuman"
        onConfirm={() => void handleConfirmDelete()}
        isPending={remove.isPending}
        errorMessage={
          remove.error
            ? describePengumumanError(remove.error, 'Pengumuman gagal dihapus. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
