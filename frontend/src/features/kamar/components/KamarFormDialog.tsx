import { Controller } from 'react-hook-form'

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
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'

import type { Kamar } from '../api'
import { useKamarForm } from '../hooks/useKamarForm'

type KamarFormDialogProps = {
  kamar: Kamar | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function KamarFormDialog({ kamar, open, onOpenChange }: KamarFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useKamarForm({
    kamar,
    onSuccess: () => onOpenChange(false),
  })
  const {
    register,
    control,
    formState: { errors },
  } = form

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{kamar ? 'Ubah kamar' : 'Tambah kamar'}</DialogTitle>
          <DialogDescription>
            {kamar
              ? 'Perbarui kode, kapasitas, atau keterangan kamar pada asrama aktif.'
              : 'Tambahkan kamar baru pada asrama aktif.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan kamar</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="kamar-kode" label="Kode kamar" error={errors.kode?.message}>
            <Input
              id="kamar-kode"
              aria-invalid={Boolean(errors.kode)}
              aria-describedby={errors.kode ? 'kamar-kode-error' : undefined}
              autoComplete="off"
              {...register('kode')}
            />
          </FormField>

          <FormField
            id="kamar-kapasitas"
            label="Kapasitas"
            error={errors.kapasitas?.message}
            hint="Jumlah maksimal penghuni aktif di kamar ini (1–100)."
          >
            <Input
              id="kamar-kapasitas"
              type="number"
              min={1}
              max={100}
              aria-invalid={Boolean(errors.kapasitas)}
              aria-describedby={errors.kapasitas ? 'kamar-kapasitas-error' : 'kamar-kapasitas-hint'}
              {...register('kapasitas', { valueAsNumber: true })}
            />
          </FormField>

          <FormField id="kamar-keterangan" label="Keterangan" error={errors.keterangan?.message}>
            <Textarea
              id="kamar-keterangan"
              aria-invalid={Boolean(errors.keterangan)}
              aria-describedby={errors.keterangan ? 'kamar-keterangan-error' : undefined}
              {...register('keterangan')}
            />
          </FormField>

          <Controller
            control={control}
            name="is_active"
            render={({ field }) => (
              <div className="flex items-center gap-3">
                <Switch
                  id="kamar-aktif"
                  checked={field.value}
                  onCheckedChange={field.onChange}
                  disabled={isSubmitting}
                />
                <label htmlFor="kamar-aktif" className="text-sm font-medium">
                  Kamar aktif
                </label>
              </div>
            )}
          />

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
              {isSubmitting ? 'Menyimpan…' : kamar ? 'Simpan perubahan' : 'Tambah kamar'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
