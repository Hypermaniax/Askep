import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'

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
import { Textarea } from '@/components/ui/textarea'
import { formatRupiah } from '@/lib/format'

import type { Pembayaran } from '../api'
import { rejectPembayaranSchema, type RejectPembayaranValues } from '../schemas'
import { describeKeuanganError, extractKeuanganFieldErrors } from '../utils'

type RejectPembayaranDialogProps = {
  pembayaran: Pembayaran
  open: boolean
  onOpenChange: (open: boolean) => void
  isPending: boolean
  onSubmit: (catatan: string) => Promise<void>
}

export function RejectPembayaranDialog({
  pembayaran,
  open,
  onOpenChange,
  isPending,
  onSubmit,
}: RejectPembayaranDialogProps) {
  const [generalError, setGeneralError] = useState<string | null>(null)
  const form = useForm<RejectPembayaranValues>({
    resolver: zodResolver(rejectPembayaranSchema),
    defaultValues: { catatan: '' },
  })
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = form

  const submit = handleSubmit(async (values) => {
    setGeneralError(null)
    try {
      await onSubmit(values.catatan.trim())
    } catch (error) {
      const fields = extractKeuanganFieldErrors(error)
      if (fields.catatan) {
        setError('catatan', { type: 'server', message: fields.catatan })
      } else {
        setGeneralError(
          describeKeuanganError(error, 'Pembayaran gagal ditolak. Coba lagi.', 'reject'),
        )
      }
    }
  })

  return (
    <Dialog open={open} onOpenChange={(next) => (!isPending ? onOpenChange(next) : undefined)}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Tolak pembayaran?</DialogTitle>
          <DialogDescription>
            Pembayaran {formatRupiah(pembayaran.nominal)} dari {pembayaran.user_nama} untuk periode{' '}
            {pembayaran.periode} akan ditolak dan tagihan kembali belum lunas.
          </DialogDescription>
        </DialogHeader>

        {generalError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menolak pembayaran</AlertTitle>
            <AlertDescription>{generalError}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField
            id="catatan-penolakan-pembayaran"
            label="Catatan penolakan"
            error={errors.catatan?.message}
          >
            <Textarea
              id="catatan-penolakan-pembayaran"
              aria-invalid={Boolean(errors.catatan)}
              aria-describedby={errors.catatan ? 'catatan-penolakan-pembayaran-error' : undefined}
              disabled={isPending}
              {...register('catatan')}
            />
          </FormField>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isPending}
            >
              Batal
            </Button>
            <Button type="submit" variant="destructive" disabled={isPending}>
              {isPending ? 'Memproses…' : 'Tolak pembayaran'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
