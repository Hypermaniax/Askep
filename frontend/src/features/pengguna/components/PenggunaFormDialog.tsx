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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { CreatePenggunaResponse } from '../api'
import { JENIS_KELAMIN_OPTIONS, STATUS_PELAJAR_OPTIONS } from '../constants'
import { usePenggunaForm } from '../hooks/usePenggunaForm'

type PenggunaFormDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (created: CreatePenggunaResponse) => void
}

export function PenggunaFormDialog({ open, onOpenChange, onCreated }: PenggunaFormDialogProps) {
  const { form, submit, isSubmitting, formError } = usePenggunaForm({
    onSuccess: onCreated,
  })
  const {
    register,
    formState: { errors },
  } = form

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && isSubmitting) return
        onOpenChange(next)
      }}
    >
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Tambah pengguna</DialogTitle>
          <DialogDescription>
            Buat akun pengguna baru. Sistem akan membuat password sementara yang hanya ditampilkan
            sekali; pengguna tidak memiliki role sampai ditambahkan ke role asrama.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={submit} noValidate className="flex flex-col gap-4">
          {formError ? (
            <Alert variant="destructive">
              <AlertTitle>Gagal membuat pengguna</AlertTitle>
              <AlertDescription>{formError}</AlertDescription>
            </Alert>
          ) : null}

          <FormField id="pengguna-nama" label="Nama" error={errors.nama?.message}>
            <Input
              id="pengguna-nama"
              type="text"
              autoComplete="off"
              maxLength={120}
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'pengguna-nama-error' : undefined}
              {...register('nama')}
            />
          </FormField>

          <FormField
            id="pengguna-email"
            label="Email"
            error={errors.email?.message}
            hint="Email dipakai untuk login dan harus unik."
          >
            <Input
              id="pengguna-email"
              type="email"
              autoComplete="off"
              maxLength={160}
              aria-invalid={Boolean(errors.email)}
              aria-describedby={errors.email ? 'pengguna-email-error' : undefined}
              {...register('email')}
            />
          </FormField>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField id="pengguna-no_hp" label="No HP" error={errors.no_hp?.message}>
              <Input
                id="pengguna-no_hp"
                type="tel"
                autoComplete="off"
                maxLength={30}
                aria-invalid={Boolean(errors.no_hp)}
                aria-describedby={errors.no_hp ? 'pengguna-no_hp-error' : undefined}
                {...register('no_hp')}
              />
            </FormField>

            <FormField
              id="pengguna-jenis_kelamin"
              label="Jenis kelamin"
              error={errors.jenis_kelamin?.message}
            >
              <NativeSelect
                id="pengguna-jenis_kelamin"
                aria-invalid={Boolean(errors.jenis_kelamin)}
                aria-describedby={errors.jenis_kelamin ? 'pengguna-jenis_kelamin-error' : undefined}
                {...register('jenis_kelamin')}
              >
                {JENIS_KELAMIN_OPTIONS.map((option) => (
                  <NativeSelectOption key={option.value} value={option.value}>
                    {option.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              id="pengguna-asal_daerah"
              label="Asal daerah"
              error={errors.asal_daerah?.message}
            >
              <Input
                id="pengguna-asal_daerah"
                type="text"
                autoComplete="off"
                maxLength={100}
                aria-invalid={Boolean(errors.asal_daerah)}
                aria-describedby={errors.asal_daerah ? 'pengguna-asal_daerah-error' : undefined}
                {...register('asal_daerah')}
              />
            </FormField>

            <FormField
              id="pengguna-status_pelajar"
              label="Status pelajar"
              error={errors.status_pelajar?.message}
            >
              <NativeSelect
                id="pengguna-status_pelajar"
                aria-invalid={Boolean(errors.status_pelajar)}
                aria-describedby={
                  errors.status_pelajar ? 'pengguna-status_pelajar-error' : undefined
                }
                {...register('status_pelajar')}
              >
                {STATUS_PELAJAR_OPTIONS.map((option) => (
                  <NativeSelectOption key={option.value} value={option.value}>
                    {option.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>
          </div>

          <DialogFooter className="-mx-4 -mb-4">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isSubmitting}
            >
              Batal
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Membuat akun…' : 'Buat akun'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
