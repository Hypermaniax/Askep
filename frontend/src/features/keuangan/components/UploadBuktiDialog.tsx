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
import { Textarea } from '@/components/ui/textarea'
import { formatRupiah } from '@/lib/format'

import type { Tagihan } from '../api'
import { useUploadBuktiForm } from '../hooks/useUploadBuktiForm'

type UploadBuktiDialogProps = {
  tagihan: Tagihan
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess?: () => void
}

export function UploadBuktiDialog({
  tagihan,
  open,
  onOpenChange,
  onSuccess,
}: UploadBuktiDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useUploadBuktiForm({
    tagihanId: tagihan.id,
    onSuccess: () => {
      onOpenChange(false)
      onSuccess?.()
    },
  })
  const {
    register,
    control,
    formState: { errors },
  } = form

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Upload bukti pembayaran</DialogTitle>
          <DialogDescription>
            Tagihan periode {tagihan.periode} sebesar {formatRupiah(tagihan.nominal)}. Bukti akan
            diperiksa pengelola asrama.
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mengunggah bukti</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <Controller
            control={control}
            name="file"
            render={({ field }) => {
              const selectedFile = field.value instanceof File ? field.value : null
              return (
                <FormField
                  id="upload-bukti-file"
                  label="Bukti pembayaran"
                  hint="Format JPG, PNG, atau PDF, maksimal 5 MB."
                  error={errors.file?.message}
                >
                  <Input
                    id="upload-bukti-file"
                    type="file"
                    accept=".jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf"
                    aria-invalid={Boolean(errors.file)}
                    aria-describedby={
                      errors.file ? 'upload-bukti-file-error' : 'upload-bukti-file-hint'
                    }
                    disabled={isSubmitting}
                    onChange={(event) => field.onChange(event.target.files?.[0] ?? null)}
                  />
                  {selectedFile ? (
                    <p className="text-xs text-muted-foreground">Dipilih: {selectedFile.name}</p>
                  ) : null}
                </FormField>
              )
            }}
          />

          <FormField
            id="upload-bukti-catatan"
            label="Catatan (opsional)"
            error={errors.catatan?.message}
          >
            <Textarea
              id="upload-bukti-catatan"
              aria-invalid={Boolean(errors.catatan)}
              aria-describedby={errors.catatan ? 'upload-bukti-catatan-error' : undefined}
              disabled={isSubmitting}
              {...register('catatan')}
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
              {isSubmitting ? 'Mengunggah…' : 'Kirim bukti pembayaran'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
