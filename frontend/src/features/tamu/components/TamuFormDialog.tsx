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
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { Textarea } from '@/components/ui/textarea'

import { useTamuForm } from '../hooks/useTamuForm'
import { useTamuWargaOptions } from '../hooks/useTamuWargaOptions'
import { formatWargaOptionLabel } from '../utils'

type TamuFormDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function TamuFormDialog({ open, onOpenChange }: TamuFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useTamuForm({
    onSuccess: () => onOpenChange(false),
  })
  const wargaOptions = useTamuWargaOptions()
  const {
    register,
    formState: { errors },
  } = form

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Catat tamu</DialogTitle>
          <DialogDescription>
            Catat kunjungan tamu pada asrama aktif. Waktu masuk diisi otomatis oleh server saat data
            disimpan.
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal mencatat tamu</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="tamu-nama" label="Nama tamu" error={errors.nama?.message}>
            <Input
              id="tamu-nama"
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'tamu-nama-error' : undefined}
              autoComplete="off"
              {...register('nama')}
            />
          </FormField>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField id="tamu-no-hp" label="Nomor HP" error={errors.no_hp?.message}>
              <Input
                id="tamu-no-hp"
                type="tel"
                inputMode="tel"
                aria-invalid={Boolean(errors.no_hp)}
                aria-describedby={errors.no_hp ? 'tamu-no-hp-error' : undefined}
                autoComplete="off"
                placeholder="0812…"
                {...register('no_hp')}
              />
            </FormField>
            <FormField id="tamu-asal" label="Asal" error={errors.asal?.message}>
              <Input
                id="tamu-asal"
                aria-invalid={Boolean(errors.asal)}
                aria-describedby={errors.asal ? 'tamu-asal-error' : undefined}
                autoComplete="off"
                placeholder="Mis. Batam"
                {...register('asal')}
              />
            </FormField>
          </div>

          <FormField id="tamu-tujuan" label="Tujuan" error={errors.tujuan?.message}>
            <Textarea
              id="tamu-tujuan"
              aria-invalid={Boolean(errors.tujuan)}
              aria-describedby={errors.tujuan ? 'tamu-tujuan-error' : undefined}
              {...register('tujuan')}
            />
          </FormField>

          <FormField
            id="tamu-warga"
            label="Warga dituju (opsional)"
            error={errors.warga_id?.message}
          >
            {wargaOptions.isLoading ? (
              <LoadingState rows={1} label="Memuat warga aktif…" />
            ) : wargaOptions.error ? (
              <QueryErrorState
                error={wargaOptions.error}
                onRetry={() => void wargaOptions.refetch()}
              />
            ) : (
              <>
                <NativeSelect
                  id="tamu-warga"
                  aria-invalid={Boolean(errors.warga_id)}
                  aria-describedby={
                    errors.warga_id
                      ? 'tamu-warga-error'
                      : wargaOptions.items.length > 0
                        ? 'tamu-warga-hint'
                        : undefined
                  }
                  {...register('warga_id')}
                >
                  <NativeSelectOption value="">Tidak ada (umum)</NativeSelectOption>
                  {wargaOptions.items.map((option) => (
                    <NativeSelectOption key={option.user_id} value={option.user_id}>
                      {formatWargaOptionLabel(option)}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
                {wargaOptions.items.length === 0 ? (
                  <p className="text-xs text-muted-foreground">
                    Belum ada warga aktif di asrama ini. Tamu tetap dapat dicatat tanpa warga
                    dituju.
                  </p>
                ) : (
                  <p id="tamu-warga-hint" className="text-xs text-muted-foreground">
                    Hanya warga aktif pada asrama aktif yang dapat dipilih.
                  </p>
                )}
              </>
            )}
          </FormField>

          <FormField
            id="tamu-catatan"
            label="Catatan"
            error={errors.catatan?.message}
            hint="Opsional."
          >
            <Textarea
              id="tamu-catatan"
              aria-invalid={Boolean(errors.catatan)}
              aria-describedby={errors.catatan ? 'tamu-catatan-error' : 'tamu-catatan-hint'}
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
              {isSubmitting ? 'Menyimpan…' : 'Catat tamu'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
