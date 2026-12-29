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
import { describeApiError } from '@/lib/api-errors'

import type { Pendaftaran } from '../api'
import { rejectPendaftaranSchema, type RejectPendaftaranValues } from '../schemas'
import { extractFieldErrors } from '../utils'

type RejectPendaftaranDialogProps = {
  item: Pendaftaran
  open: boolean
  onOpenChange: (open: boolean) => void
  isPending: boolean
  onSubmit: (alasan: string) => Promise<void>
}

export function RejectPendaftaranDialog({
  item,
  open,
  onOpenChange,
  isPending,
  onSubmit,
}: RejectPendaftaranDialogProps) {
  const [generalError, setGeneralError] = useState<string | null>(null)
  const form = useForm<RejectPendaftaranValues>({
    resolver: zodResolver(rejectPendaftaranSchema),
    defaultValues: { alasan_penolakan: '' },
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
      await onSubmit(values.alasan_penolakan.trim())
    } catch (error) {
      const fields = extractFieldErrors(error)
      if (fields.alasan_penolakan) {
        setError('alasan_penolakan', { type: 'server', message: fields.alasan_penolakan })
      } else {
        setGeneralError(describeApiError(error, 'Pendaftaran gagal ditolak. Coba lagi.'))
      }
    }
  })

  return (
    <Dialog open={open} onOpenChange={(next) => (!isPending ? onOpenChange(next) : undefined)}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Tolak pendaftaran?</DialogTitle>
          <DialogDescription>
            Pendaftaran {item.user_nama} ke {item.asrama_nama} akan ditolak. Calon warga dapat
            mengajukan pendaftaran baru setelah ditolak.
          </DialogDescription>
        </DialogHeader>

        {generalError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menolak pendaftaran</AlertTitle>
            <AlertDescription>{generalError}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField
            id="alasan-penolakan"
            label="Alasan penolakan"
            error={errors.alasan_penolakan?.message}
          >
            <Textarea
              id="alasan-penolakan"
              aria-invalid={Boolean(errors.alasan_penolakan)}
              aria-describedby={errors.alasan_penolakan ? 'alasan-penolakan-error' : undefined}
              {...register('alasan_penolakan')}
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
              {isPending ? 'Memproses…' : 'Tolak pendaftaran'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
