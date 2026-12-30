import { zodResolver } from '@hookform/resolvers/zod'
import { useForm, useWatch } from 'react-hook-form'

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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Textarea } from '@/components/ui/textarea'

import type { Pengaduan } from '../api'
import { PENGADUAN_STATUS_FORM_OPTIONS } from '../constants'
import {
  pengaduanStatusSchema,
  pengaduanToStatusValues,
  type PengaduanStatusValues,
} from '../schemas'

type PengaduanStatusDialogProps = {
  pengaduan: Pengaduan
  open: boolean
  onOpenChange: (open: boolean) => void
  onReview: (values: PengaduanStatusValues) => void
}

export function PengaduanStatusDialog({
  pengaduan,
  open,
  onOpenChange,
  onReview,
}: PengaduanStatusDialogProps) {
  const {
    control,
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<PengaduanStatusValues>({
    resolver: zodResolver(pengaduanStatusSchema),
    defaultValues: pengaduanToStatusValues(pengaduan),
  })
  const status = useWatch({ control, name: 'status' })
  const tanggapan = useWatch({ control, name: 'tanggapan' })
  const hasChanges =
    status !== pengaduan.status || tanggapan.trim() !== (pengaduan.tanggapan ?? '').trim()

  const submit = handleSubmit((values) => {
    onReview({ status: values.status, tanggapan: values.tanggapan.trim() })
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Ubah status & tanggapan</DialogTitle>
          <DialogDescription>
            Perbarui status penanganan dan tanggapan untuk pengaduan “{pengaduan.judul}”. Alur umum:
            Baru → Diproses → Selesai/Ditolak.
          </DialogDescription>
        </DialogHeader>

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField
            id="pengaduan-status-form"
            label="Status pengaduan"
            error={errors.status?.message}
          >
            <NativeSelect
              id="pengaduan-status-form"
              aria-invalid={Boolean(errors.status)}
              aria-describedby={errors.status ? 'pengaduan-status-form-error' : undefined}
              {...register('status')}
            >
              {PENGADUAN_STATUS_FORM_OPTIONS.map((option) => (
                <NativeSelectOption key={option.value} value={option.value}>
                  {option.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>

          <FormField
            id="pengaduan-tanggapan"
            label="Tanggapan"
            error={errors.tanggapan?.message}
            hint="Opsional. Kosongkan untuk menghapus tanggapan."
          >
            <Textarea
              id="pengaduan-tanggapan"
              aria-invalid={Boolean(errors.tanggapan)}
              aria-describedby={
                errors.tanggapan ? 'pengaduan-tanggapan-error' : 'pengaduan-tanggapan-hint'
              }
              maxLength={5000}
              placeholder="Tuliskan tindak lanjut atau alasan penolakan."
              {...register('tanggapan')}
            />
          </FormField>

          {!hasChanges ? (
            <p className="text-xs text-muted-foreground">
              Ubah status atau tanggapan terlebih dahulu untuk melanjutkan.
            </p>
          ) : null}

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <Button type="submit" disabled={!hasChanges}>
              Lanjutkan
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
