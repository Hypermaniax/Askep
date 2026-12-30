import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, NoAccessState, QueryErrorState } from '@/components/ui/query-states'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { useDebounce } from '@/hooks/useDebounce'
import { ApiError } from '@/lib/api-client'
import { useAuth } from '@/lib/auth-context'

import type { CreatePenggunaResponse, Pengguna } from '../api'
import { PENGGUNA_PER_PAGE, type PenggunaFilterField } from '../constants'
import { usePenggunaActions } from '../hooks/usePenggunaActions'
import { usePenggunaList } from '../hooks/usePenggunaList'
import type { PenggunaCredential } from '../types'
import {
  describePenggunaActionError,
  describePenggunaValidationError,
  formatPenggunaCount,
  getPenggunaServerFieldErrors,
  hasPenggunaFilter,
  parsePenggunaPage,
  readPenggunaFilterValues,
  toPenggunaFilterParams,
  validatePenggunaFilter,
} from '../utils'
import { PenggunaFilterPanel } from './PenggunaFilterPanel'
import { PenggunaFormDialog } from './PenggunaFormDialog'
import { PenggunaPasswordDialog } from './PenggunaPasswordDialog'
import { PenggunaTable } from './PenggunaTable'

type ConfirmState =
  | { kind: 'reset'; pengguna: Pengguna }
  | { kind: 'toggle'; pengguna: Pengguna }
  | { kind: 'revoke'; pengguna: Pengguna }

function confirmCopy(state: ConfirmState | null): {
  title: string
  description: string
  confirmLabel: string
} {
  if (!state) return { title: '', description: '', confirmLabel: '' }
  const { pengguna } = state
  if (state.kind === 'reset') {
    return {
      title: `Reset password ${pengguna.nama}?`,
      description: `Password sementara baru untuk ${pengguna.nama} (${pengguna.email}) akan dibuat dan ditampilkan sekali. Semua sesi aktif pengguna akan dicabut.`,
      confirmLabel: 'Reset password',
    }
  }
  if (state.kind === 'toggle') {
    return pengguna.is_active
      ? {
          title: `Nonaktifkan ${pengguna.nama}?`,
          description: `Akun ${pengguna.nama} (${pengguna.email}) akan dinonaktifkan dan semua sesi aktifnya dicabut. Pengguna tidak dapat login sampai diaktifkan kembali.`,
          confirmLabel: 'Nonaktifkan',
        }
      : {
          title: `Aktifkan ${pengguna.nama}?`,
          description: `Akun ${pengguna.nama} (${pengguna.email}) akan diaktifkan kembali dan dapat login menggunakan password terakhirnya.`,
          confirmLabel: 'Aktifkan',
        }
  }
  return {
    title: `Cabut semua sesi ${pengguna.nama}?`,
    description: `Semua sesi aktif milik ${pengguna.nama} (${pengguna.email}) akan dicabut. Password tidak berubah sehingga pengguna dapat masuk kembali setelahnya.`,
    confirmLabel: 'Cabut sesi',
  }
}

export function PenggunaManagerView() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { isSuperAdmin } = useAuth()
  const { asramas, isLoading: asramasLoading } = useActiveAsrama()

  const rawValues = readPenggunaFilterValues(searchParams)
  const validation = validatePenggunaFilter(rawValues)
  const filterParams = toPenggunaFilterParams(validation.valid ? validation.values : rawValues)
  const page = parsePenggunaPage(searchParams.get('page'))
  const debouncedQ = useDebounce(validation.valid ? (filterParams.q ?? '') : '', 300)

  const { items, meta, isLoading, isFetching, error, refetch } = usePenggunaList({
    ...filterParams,
    q: debouncedQ || undefined,
    page,
    perPage: PENGGUNA_PER_PAGE,
    enabled: isSuperAdmin && validation.valid,
  })

  const { resetPassword, setActive, revokeSessions } = usePenggunaActions()

  const [formOpen, setFormOpen] = useState(false)
  const [credential, setCredential] = useState<PenggunaCredential | null>(null)
  const [confirmState, setConfirmState] = useState<ConfirmState | null>(null)
  const [notice, setNotice] = useState<string | null>(null)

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

  const handleFieldChange = (field: PenggunaFilterField, value: string) => {
    updateParams({ [field]: value, page: null })
  }

  const handleReset = () => {
    updateParams({ q: null, status: null, asrama_id: null, page: null })
  }

  const openCreate = useCallback(() => {
    setNotice(null)
    setFormOpen(true)
  }, [])
  const closeForm = useCallback(() => setFormOpen(false), [])

  const handleCreated = useCallback((created: CreatePenggunaResponse) => {
    setFormOpen(false)
    setNotice(null)
    setCredential({
      kind: 'create',
      nama: created.nama,
      email: created.email,
      password: created.password_sementara,
    })
  }, [])

  const closeCredential = useCallback((open: boolean) => {
    if (!open) setCredential(null)
  }, [])

  const openReset = useCallback((pengguna: Pengguna) => {
    setNotice(null)
    setConfirmState({ kind: 'reset', pengguna })
  }, [])
  const openToggle = useCallback((pengguna: Pengguna) => {
    setNotice(null)
    setConfirmState({ kind: 'toggle', pengguna })
  }, [])
  const openRevoke = useCallback((pengguna: Pengguna) => {
    setNotice(null)
    setConfirmState({ kind: 'revoke', pengguna })
  }, [])

  const isActionPending = resetPassword.isPending || setActive.isPending || revokeSessions.isPending

  const closeConfirm = useCallback(
    (open: boolean) => {
      if (open || isActionPending) return
      setConfirmState(null)
      resetPassword.reset()
      setActive.reset()
      revokeSessions.reset()
    },
    [isActionPending, resetPassword, revokeSessions, setActive],
  )

  const handleConfirm = useCallback(async () => {
    if (!confirmState || isActionPending) return
    const { kind, pengguna } = confirmState
    try {
      if (kind === 'reset') {
        const response = await resetPassword.mutateAsync(pengguna.id)
        resetPassword.reset()
        setConfirmState(null)
        setCredential({
          kind: 'reset',
          nama: pengguna.nama,
          email: pengguna.email,
          password: response.password_sementara,
          revokedSessions: response.revoked_sessions,
        })
        return
      }
      if (kind === 'toggle') {
        await setActive.mutateAsync({ id: pengguna.id, active: !pengguna.is_active })
        setActive.reset()
        setConfirmState(null)
        setNotice(
          pengguna.is_active
            ? `Akun ${pengguna.nama} berhasil dinonaktifkan. Semua sesi aktifnya telah dicabut.`
            : `Akun ${pengguna.nama} berhasil diaktifkan.`,
        )
        return
      }
      const response = await revokeSessions.mutateAsync(pengguna.id)
      revokeSessions.reset()
      setConfirmState(null)
      setNotice(
        `Sesi untuk ${pengguna.nama} berhasil dicabut (${formatPenggunaCount(response.revoked_sessions)} sesi).`,
      )
    } catch {
      return
    }
  }, [confirmState, isActionPending, resetPassword, revokeSessions, setActive])

  if (!isSuperAdmin) {
    return <NoAccessState description="Manajemen Pengguna hanya dapat diakses oleh Super Admin." />
  }

  const serverFieldErrors = getPenggunaServerFieldErrors(error)
  const fieldErrors = { ...validation.errors, ...serverFieldErrors }
  const isServerValidationError = error instanceof ApiError && error.status === 422
  const actionError =
    confirmState?.kind === 'reset'
      ? resetPassword.error
      : confirmState?.kind === 'toggle'
        ? setActive.error
        : confirmState?.kind === 'revoke'
          ? revokeSessions.error
          : null
  const copy = confirmCopy(confirmState)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Pengaturan
          </p>
          <PixelHeading as="h1" size="lg">
            Manajemen Pengguna
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Kelola akun pengguna lintas asrama: buat akun, reset password, cabut sesi, dan
            nonaktifkan/aktifkan akun. Keanggotaan asrama dan role bersifat baca saja.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="secondary">Super Admin</Badge>
          <Button type="button" onClick={openCreate}>
            <Plus aria-hidden="true" />
            Tambah pengguna
          </Button>
        </div>
      </header>

      <Alert>
        <AlertTitle>Manajemen akun global</AlertTitle>
        <AlertDescription>
          Halaman ini hanya untuk Super Admin dan tidak dibatasi asrama aktif. Keanggotaan asrama
          dan role ditampilkan sebagai informasi baca saja; pengelolaan keanggotaan dilakukan lewat
          halaman Role &amp; Akses.
        </AlertDescription>
      </Alert>

      <PenggunaFilterPanel
        values={rawValues}
        errors={fieldErrors}
        hasActiveFilters={hasPenggunaFilter(rawValues)}
        asramas={asramas}
        asramasLoading={asramasLoading}
        onFieldChange={handleFieldChange}
        onReset={handleReset}
      />

      {!validation.valid ? (
        <Alert variant="destructive">
          <AlertTitle>Filter pengguna tidak valid</AlertTitle>
          <AlertDescription>
            Perbaiki isian filter yang ditandai sebelum memuat daftar pengguna.
          </AlertDescription>
        </Alert>
      ) : isLoading ? (
        <LoadingState label="Memuat pengguna…" />
      ) : error ? (
        isServerValidationError ? (
          <Alert variant="destructive">
            <AlertTitle>Filter pengguna tidak valid</AlertTitle>
            <AlertDescription>{describePenggunaValidationError(error)}</AlertDescription>
          </Alert>
        ) : (
          <QueryErrorState error={error} onRetry={() => void refetch()} />
        )
      ) : (
        <PenggunaTable
          items={items}
          meta={meta}
          page={page}
          onPageChange={(nextPage) =>
            updateParams({ page: nextPage <= 1 ? null : String(nextPage) })
          }
          onResetPassword={openReset}
          onToggleActive={openToggle}
          onRevokeSessions={openRevoke}
        />
      )}

      {notice ? (
        <div
          role="status"
          className="rounded-base border-2 border-border bg-card px-3 py-2 text-sm font-medium shadow-shadow"
        >
          {notice}
        </div>
      ) : null}

      {isFetching && !isLoading && validation.valid && !error ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}

      {formOpen ? (
        <PenggunaFormDialog
          key="new"
          open
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
          onCreated={handleCreated}
        />
      ) : null}

      {credential ? (
        <PenggunaPasswordDialog
          key={`${credential.kind}:${credential.nama}`}
          open
          credential={credential}
          onOpenChange={closeCredential}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(confirmState)}
        onOpenChange={closeConfirm}
        title={copy.title}
        description={copy.description}
        confirmLabel={copy.confirmLabel}
        onConfirm={() => void handleConfirm()}
        isPending={isActionPending}
        errorMessage={
          actionError
            ? describePenggunaActionError(actionError, 'Aksi pengguna gagal diproses. Coba lagi.')
            : null
        }
      />
    </div>
  )
}
