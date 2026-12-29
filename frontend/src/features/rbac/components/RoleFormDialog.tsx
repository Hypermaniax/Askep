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
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { describeApiError } from '@/lib/api-errors'

import type { Role } from '../api'
import { useRoleForm } from '../hooks/useRoleForm'

type RoleFormDialogProps = {
  asramaId: string
  role: Role | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function RoleFormDialog({ asramaId, role, open, onOpenChange }: RoleFormDialogProps) {
  const { form, submit, isSubmitting, error } = useRoleForm({
    asramaId,
    role,
    onSuccess: () => onOpenChange(false),
  })
  const {
    register,
    formState: { errors },
  } = form
  const isEdit = Boolean(role)
  const errorMessage = error ? describeApiError(error, 'Role gagal disimpan. Coba lagi.') : null

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{isEdit ? 'Ubah role' : 'Tambah role'}</DialogTitle>
          <DialogDescription>
            Role hanya berlaku di asrama aktif. Atur izin menu setelah role dibuat.
          </DialogDescription>
        </DialogHeader>

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          {errorMessage ? (
            <Alert variant="destructive">
              <AlertTitle>Gagal menyimpan role</AlertTitle>
              <AlertDescription>{errorMessage}</AlertDescription>
            </Alert>
          ) : null}

          <FormField id="role-nama" label="Nama role" error={errors.nama?.message}>
            <Input id="role-nama" aria-invalid={Boolean(errors.nama)} {...register('nama')} />
          </FormField>

          <FormField
            id="role-slug"
            label="Slug"
            error={errors.slug?.message}
            hint="Huruf kecil, angka, dan garis bawah. Contoh: pengelola_keuangan."
          >
            <Input id="role-slug" aria-invalid={Boolean(errors.slug)} {...register('slug')} />
          </FormField>

          <FormField
            id="role-deskripsi"
            label="Deskripsi"
            error={errors.deskripsi?.message}
            hint="Opsional, maksimal 1000 karakter."
          >
            <Textarea
              id="role-deskripsi"
              aria-invalid={Boolean(errors.deskripsi)}
              {...register('deskripsi')}
            />
          </FormField>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isSubmitting}
            >
              Batal
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Menyimpan…' : isEdit ? 'Simpan perubahan' : 'Tambah role'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
