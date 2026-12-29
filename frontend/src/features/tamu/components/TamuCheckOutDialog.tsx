import { zodResolver } from '@hookform/resolvers/zod'
import { useMemo, useState } from 'react'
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
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { applyApiFieldErrors } from '@/lib/form-errors'
import { formatTanggalWaktu } from '@/lib/format'

import type { Tamu } from '../api'
import { useTamuActions } from '../hooks/useTamuActions'
import { tamuCheckoutSchema, tamuToCheckoutValues, type TamuCheckoutValues } from '../schemas'
import { describeTamuError, fromDateTimeLocalValue } from '../utils'

const fields = ['waktu_keluar', 'catatan'] as const

type TamuCheckOutDialogProps = {
  tamu: Tamu
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function TamuCheckOutDialog({ tamu, open, onOpenChange }: TamuCheckOutDialogProps) {
  const { checkOut } = useTamuActions()
  const schema = useMemo(() => tamuCheckoutSchema(tamu.waktu_masuk), [tamu.waktu_masuk])
  const [defaultValues] = useState(() => tamuToCheckoutValues(tamu))
  const form = useForm<TamuCheckoutValues>({
    resolver: zodResolver(schema),
    defaultValues,
  })
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = form

  const submit = handleSubmit(async (values) => {
    try {
      await checkOut.mutateAsync({
        id: tamu.id,
        payload: {
          waktu_keluar: fromDateTimeLocalValue(values.waktu_keluar),
          catatan: values.catatan.trim(),
        },
      })
      onOpenChange(false)
    } catch (error) {
      applyApiFieldErrors(error, setError, fields)
    }
  })

  const errorMessage = checkOut.error
    ? describeTamuError(checkOut.error, 'Jam keluar gagal disimpan. Coba lagi.')
    : null

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => (!checkOut.isPending ? onOpenChange(next) : undefined)}
    >
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{tamu.waktu_keluar ? 'Ubah jam keluar' : 'Isi jam keluar'}</DialogTitle>
          <DialogDescription>
            {tamu.waktu_keluar
              ? `Perbarui jam keluar atau catatan untuk tamu ${tamu.nama}.`
              : `Catat jam keluar untuk tamu ${tamu.nama}.`}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan jam keluar</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <div className="flex flex-col gap-1 rounded-base border-2 border-border bg-background p-3 text-sm">
          <p className="font-semibold">{tamu.nama}</p>
          <p className="text-xs text-muted-foreground">
            Waktu masuk: {formatTanggalWaktu(tamu.waktu_masuk)}
          </p>
          {tamu.warga_nama ? (
            <p className="text-xs text-muted-foreground">Warga dituju: {tamu.warga_nama}</p>
          ) : null}
        </div>

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField
            id="tamu-waktu-keluar"
            label="Jam keluar"
            error={errors.waktu_keluar?.message}
            hint="Harus sama atau setelah waktu masuk."
          >
            <Input
              id="tamu-waktu-keluar"
              type="datetime-local"
              aria-invalid={Boolean(errors.waktu_keluar)}
              aria-describedby={
                errors.waktu_keluar ? 'tamu-waktu-keluar-error' : 'tamu-waktu-keluar-hint'
              }
              {...register('waktu_keluar')}
            />
          </FormField>

          <FormField
            id="tamu-catatan-keluar"
            label="Catatan"
            error={errors.catatan?.message}
            hint="Opsional."
          >
            <Textarea
              id="tamu-catatan-keluar"
              aria-invalid={Boolean(errors.catatan)}
              aria-describedby={
                errors.catatan ? 'tamu-catatan-keluar-error' : 'tamu-catatan-keluar-hint'
              }
              {...register('catatan')}
            />
          </FormField>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={checkOut.isPending}
            >
              Batal
            </Button>
            <Button type="submit" disabled={checkOut.isPending}>
              {checkOut.isPending
                ? 'Menyimpan…'
                : tamu.waktu_keluar
                  ? 'Simpan perubahan'
                  : 'Simpan jam keluar'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
