import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { AsramaFormDialog } from '@/features/asrama/components/AsramaFormDialog'
import { AsramaTable } from '@/features/asrama/components/AsramaTable'
import { useAsramaActions } from '@/features/asrama/hooks/useAsramaActions'
import { useAsramaList } from '@/features/asrama/hooks/useAsramaList'
import type { Asrama } from '@/features/asrama/api'
import { usePageMeta } from '@/hooks/usePageMeta'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePermissions } from '@/hooks/usePermissions'
import { describeApiError } from '@/lib/api-errors'
import { useAuth } from '@/lib/auth-context'

type FormState = {
  asrama: Asrama | null
}

export function AsramaListPage() {
  usePageMeta({
    title: 'Manajemen Asrama — Askep',
    description: 'Kelola konfigurasi asrama, pendaftaran, iuran, dan aturan keanggotaan.',
  })

  const { isSuperAdmin } = useAuth()
  const { allAsrama, activeAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()
  const { items, isLoading, isFetching, error, refetch } = useAsramaList()
  const { removeAsrama } = useAsramaActions()
  const [formState, setFormState] = useState<FormState | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Asrama | null>(null)

  const canWrite = canManage('pengaturan.asrama') && !allAsrama && Boolean(activeAsrama)
  const canCreate = isSuperAdmin

  const openCreate = useCallback(() => setFormState({ asrama: null }), [])
  const openEdit = useCallback((item: Asrama) => setFormState({ asrama: item }), [])
  const closeForm = useCallback(() => setFormState(null), [])
  const openDelete = useCallback((item: Asrama) => setDeleteTarget(item), [])
  const closeDelete = useCallback(
    (open: boolean) => {
      if (!open) {
        setDeleteTarget(null)
        removeAsrama.reset()
      }
    },
    [removeAsrama],
  )

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await removeAsrama.mutateAsync(deleteTarget.id)
      setDeleteTarget(null)
    } catch {
      return
    }
  }, [deleteTarget, removeAsrama])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Pengaturan
          </p>
          <PixelHeading as="h1" size="lg">
            Manajemen Asrama
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Atur identitas, pendaftaran, iuran, dan aturan keanggotaan asrama.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
          {canCreate ? (
            <Button type="button" onClick={openCreate}>
              <Plus aria-hidden="true" />
              Tambah asrama
            </Button>
          ) : null}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Daftar ini menampilkan seluruh asrama. Pilih asrama aktif di header untuk mengubah
            konfigurasi asrama.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya memiliki izin melihat data asrama. Aksi ubah dan hapus disembunyikan.
          </AlertDescription>
        </Alert>
      ) : null}

      {isLoading ? (
        <LoadingState label="Memuat asrama…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <AsramaTable items={items} canManage={canWrite} onEdit={openEdit} onDelete={openDelete} />
      )}

      {formState ? (
        <AsramaFormDialog
          key={formState.asrama?.id ?? 'new'}
          open
          asrama={formState.asrama}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={closeDelete}
        title="Hapus asrama?"
        description={
          deleteTarget
            ? `Asrama “${deleteTarget.nama}” akan dihapus. Penghapusan gagal jika asrama masih memiliki anggota atau data terkait.`
            : ''
        }
        confirmLabel="Hapus asrama"
        onConfirm={() => void handleDelete()}
        isPending={removeAsrama.isPending}
        errorMessage={
          removeAsrama.error
            ? describeApiError(removeAsrama.error, 'Asrama gagal dihapus. Coba lagi.')
            : null
        }
      />
      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}
    </div>
  )
}
