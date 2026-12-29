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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { formatKapasitasKamar, isKamarPenuh, kamarSisa } from '@/lib/kamar'

import { useTempatKamarForm } from '../hooks/useTempatKamarForm'
import type { KamarOption } from '../types'

type TempatKamarDialogProps = {
  warga: { id: string; nama: string; kamar_kode: string }
  kamars: KamarOption[]
  kamarsLoading: boolean
  kamarsError: unknown
  onRetryKamars: () => void
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess?: () => void
}

export function TempatKamarDialog({
  warga,
  kamars,
  kamarsLoading,
  kamarsError,
  onRetryKamars,
  open,
  onOpenChange,
  onSuccess,
}: TempatKamarDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useTempatKamarForm({
    wargaId: warga.id,
    onSuccess: () => {
      onOpenChange(false)
      onSuccess?.()
    },
  })
  const {
    register,
    formState: { errors },
  } = form
  const destinations = kamars.filter((kamar) => kamar.is_active)

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Tempatkan warga di kamar</DialogTitle>
          <DialogDescription>
            Pilih kamar aktif untuk {warga.nama}. Kapasitas dicek ulang oleh server saat penempatan.
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menempatkan warga</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        {kamarsLoading ? (
          <LoadingState rows={1} label="Memuat daftar kamar…" />
        ) : kamarsError ? (
          <QueryErrorState error={kamarsError} onRetry={onRetryKamars} />
        ) : (
          <form noValidate onSubmit={submit} className="flex flex-col gap-4">
            <FormField id="tempat-kamar" label="Kamar tujuan" error={errors.kamar_id?.message}>
              <NativeSelect
                id="tempat-kamar"
                aria-invalid={Boolean(errors.kamar_id)}
                aria-describedby={errors.kamar_id ? 'tempat-kamar-error' : undefined}
                disabled={isSubmitting || destinations.length === 0}
                {...register('kamar_id')}
              >
                <NativeSelectOption value="">Pilih kamar…</NativeSelectOption>
                {destinations.map((kamar) => (
                  <NativeSelectOption key={kamar.id} value={kamar.id}>
                    {kamar.kode} — {formatKapasitasKamar(kamar)}
                    {isKamarPenuh(kamar) ? ' (penuh)' : ` (sisa ${kamarSisa(kamar)})`}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>
            {destinations.length === 0 ? (
              <p className="text-xs text-muted-foreground">
                Belum ada kamar aktif di asrama ini. Tambahkan atau aktifkan kamar terlebih dahulu.
              </p>
            ) : null}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={isSubmitting}
              >
                Batal
              </Button>
              <Button type="submit" disabled={isSubmitting || destinations.length === 0}>
                {isSubmitting ? 'Memproses…' : 'Tempatkan warga'}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
