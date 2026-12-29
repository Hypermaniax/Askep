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
import { Textarea } from '@/components/ui/textarea'
import { formatKapasitasKamar, isKamarPenuh, kamarSisa } from '@/lib/kamar'

import { usePindahKamarForm } from '../hooks/usePindahKamarForm'
import type { KamarOption } from '../types'

type PindahKamarDialogProps = {
  warga: { id: string; nama: string; kamar_id: string | null; kamar_kode: string }
  kamars: KamarOption[]
  kamarsLoading: boolean
  kamarsError: unknown
  onRetryKamars: () => void
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess?: () => void
}

export function PindahKamarDialog({
  warga,
  kamars,
  kamarsLoading,
  kamarsError,
  onRetryKamars,
  open,
  onOpenChange,
  onSuccess,
}: PindahKamarDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = usePindahKamarForm({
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
  const destinations = kamars.filter((kamar) => kamar.is_active && kamar.id !== warga.kamar_id)

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Pindah kamar</DialogTitle>
          <DialogDescription>
            Pindahkan {warga.nama} dari kamar {warga.kamar_kode || '-'} ke kamar tujuan aktif.
            Alasan perpindahan wajib diisi dan tercatat di riwayat mutasi.
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal memindahkan kamar</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        {kamarsLoading ? (
          <LoadingState rows={1} label="Memuat daftar kamar…" />
        ) : kamarsError ? (
          <QueryErrorState error={kamarsError} onRetry={onRetryKamars} />
        ) : (
          <form noValidate onSubmit={submit} className="flex flex-col gap-4">
            <FormField
              id="pindah-kamar-tujuan"
              label="Kamar tujuan"
              error={errors.kamar_tujuan_id?.message}
            >
              <NativeSelect
                id="pindah-kamar-tujuan"
                aria-invalid={Boolean(errors.kamar_tujuan_id)}
                aria-describedby={errors.kamar_tujuan_id ? 'pindah-kamar-tujuan-error' : undefined}
                disabled={isSubmitting || destinations.length === 0}
                {...register('kamar_tujuan_id')}
              >
                <NativeSelectOption value="">Pilih kamar tujuan…</NativeSelectOption>
                {destinations.map((kamar) => (
                  <NativeSelectOption key={kamar.id} value={kamar.id}>
                    {kamar.kode} — {formatKapasitasKamar(kamar)}
                    {isKamarPenuh(kamar) ? ' (penuh)' : ` (sisa ${kamarSisa(kamar)})`}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>

            <FormField
              id="pindah-kamar-alasan"
              label="Alasan perpindahan"
              error={errors.alasan?.message}
            >
              <Textarea
                id="pindah-kamar-alasan"
                aria-invalid={Boolean(errors.alasan)}
                aria-describedby={errors.alasan ? 'pindah-kamar-alasan-error' : undefined}
                disabled={isSubmitting}
                {...register('alasan')}
              />
            </FormField>

            {destinations.length === 0 ? (
              <p className="text-xs text-muted-foreground">
                Tidak ada kamar tujuan aktif lain di asrama ini.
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
                {isSubmitting ? 'Memproses…' : 'Pindah kamar'}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
