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

import type { Pengumuman } from '../api'
import { usePengumumanForm } from '../hooks/usePengumumanForm'

type PengumumanFormDialogProps = {
  pengumuman: Pengumuman | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function PengumumanFormDialog({
  pengumuman,
  open,
  onOpenChange,
}: PengumumanFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = usePengumumanForm({
    pengumuman,
    onSuccess: () => onOpenChange(false),
  })
  const {
    register,
    formState: { errors },
  } = form

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{pengumuman ? 'Ubah pengumuman' : 'Buat pengumuman'}</DialogTitle>
          <DialogDescription>
            {pengumuman
              ? 'Perbarui judul dan isi pengumuman pada asrama aktif.'
              : 'Pengumuman baru disimpan sebagai draf. Terbitkan setelah siap dibaca warga.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan pengumuman</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="pengumuman-judul" label="Judul" error={errors.judul?.message}>
            <Input
              id="pengumuman-judul"
              aria-invalid={Boolean(errors.judul)}
              aria-describedby={errors.judul ? 'pengumuman-judul-error' : undefined}
              autoComplete="off"
              {...register('judul')}
            />
          </FormField>

          <FormField id="pengumuman-isi" label="Isi pengumuman" error={errors.isi?.message}>
            <Textarea
              id="pengumuman-isi"
              rows={8}
              aria-invalid={Boolean(errors.isi)}
              aria-describedby={errors.isi ? 'pengumuman-isi-error' : undefined}
              {...register('isi')}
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
              {isSubmitting ? 'Menyimpan…' : pengumuman ? 'Simpan perubahan' : 'Buat pengumuman'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
