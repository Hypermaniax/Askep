import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import type { PenggunaCredential } from '../types'
import { formatPenggunaCount } from '../utils'

type PenggunaPasswordDialogProps = {
  credential: PenggunaCredential
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function PenggunaPasswordDialog({
  credential,
  open,
  onOpenChange,
}: PenggunaPasswordDialogProps) {
  const isCreate = credential.kind === 'create'
  const title = isCreate ? 'Akun berhasil dibuat' : 'Password berhasil direset'
  const description = isCreate
    ? `Password sementara untuk ${credential.nama}${credential.email ? ` (${credential.email})` : ''} hanya ditampilkan sekali.`
    : `Password sementara baru untuk ${credential.nama} hanya ditampilkan sekali.`

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="sm:max-w-lg"
        onEscapeKeyDown={(event) => event.preventDefault()}
        onInteractOutside={(event) => event.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-3">
          <div className="rounded-base border-2 border-border bg-muted p-3">
            <p className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
              Password sementara
            </p>
            <code className="mt-1 block text-lg font-semibold break-all text-foreground">
              {credential.password}
            </code>
          </div>

          {typeof credential.revokedSessions === 'number' ? (
            <p className="text-sm text-muted-foreground">
              Semua sesi aktif lama telah dicabut ({formatPenggunaCount(credential.revokedSessions)}{' '}
              sesi).
            </p>
          ) : null}

          <Alert>
            <AlertTitle>Hanya ditampilkan sekali</AlertTitle>
            <AlertDescription>
              Salin password sekarang dan minta pengguna menggantinya di halaman Profil setelah
              masuk. Password tidak dapat dilihat lagi setelah dialog ini ditutup.
            </AlertDescription>
          </Alert>
        </div>

        <DialogFooter>
          <Button type="button" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
