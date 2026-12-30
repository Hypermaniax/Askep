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
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { Textarea } from '@/components/ui/textarea'
import { usePermissions } from '@/hooks/usePermissions'

import type { Pelanggaran } from '../api'
import {
  PELANGGARAN_DESKRIPSI_MAX,
  PELANGGARAN_JENIS_MAX,
  PELANGGARAN_SANKSI_MAX,
} from '../constants'
import { usePelanggaranForm } from '../hooks/usePelanggaranForm'
import { usePelanggaranWargaOptions } from '../hooks/usePelanggaranWargaOptions'
import { formatWargaOptionLabel } from '../utils'

type PelanggaranFormDialogProps = {
  pelanggaran: Pelanggaran | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSaved: (saved: Pelanggaran, mode: 'create' | 'edit') => void
}

export function PelanggaranFormDialog({
  pelanggaran,
  open,
  onOpenChange,
  onSaved,
}: PelanggaranFormDialogProps) {
  const { canView } = usePermissions()
  const canReadWarga = canView('data_warga')
  const wargaOptions = usePelanggaranWargaOptions(canReadWarga)
  const { form, submit, isSubmitting, errorMessage } = usePelanggaranForm({
    pelanggaran,
    onSuccess: onSaved,
  })
  const {
    register,
    control,
    formState: { errors },
  } = form

  const wargaReady =
    canReadWarga && !wargaOptions.isLoading && !wargaOptions.error && wargaOptions.items.length > 0
  const submitBlocked = isSubmitting || (!pelanggaran && !wargaReady)
  const showCurrentWargaFallback =
    Boolean(pelanggaran) &&
    !wargaOptions.items.some((option) => option.user_id === pelanggaran?.user_id)
  const wargaHint = !canReadWarga
    ? 'Daftar warga memerlukan akses menu Data Warga.'
    : wargaOptions.isLoading || wargaOptions.error
      ? undefined
      : wargaOptions.items.length === 0
        ? 'Belum ada warga aktif di asrama ini.'
        : 'Hanya warga aktif pada asrama aktif yang dapat dipilih.'

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{pelanggaran ? 'Ubah pelanggaran' : 'Catat pelanggaran'}</DialogTitle>
          <DialogDescription>
            {pelanggaran
              ? 'Perbarui data pelanggaran warga pada asrama aktif.'
              : 'Catat pelanggaran baru untuk warga aktif di asrama aktif.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan pelanggaran</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField
            id="pelanggaran-form-user_id"
            label="Warga"
            error={errors.user_id?.message}
            hint={wargaHint}
          >
            {!canReadWarga ? (
              <div className="flex flex-col gap-1 text-sm text-muted-foreground">
                <p>Daftar warga tidak dapat dimuat tanpa akses menu Data Warga.</p>
                {pelanggaran ? (
                  <p>
                    Warga saat ini:{' '}
                    <span className="font-medium text-foreground">{pelanggaran.warga_nama}</span>
                  </p>
                ) : null}
              </div>
            ) : wargaOptions.isLoading ? (
              <LoadingState rows={1} label="Memuat warga aktif…" />
            ) : wargaOptions.error ? (
              <div className="flex flex-col gap-2">
                <QueryErrorState
                  error={wargaOptions.error}
                  onRetry={() => void wargaOptions.refetch()}
                />
                {pelanggaran ? (
                  <p className="text-sm text-muted-foreground">
                    Warga saat ini:{' '}
                    <span className="font-medium text-foreground">{pelanggaran.warga_nama}</span>
                  </p>
                ) : null}
              </div>
            ) : (
              <Controller
                control={control}
                name="user_id"
                render={({ field }) => (
                  <NativeSelect
                    id="pelanggaran-form-user_id"
                    value={field.value}
                    disabled={isSubmitting}
                    aria-invalid={Boolean(errors.user_id)}
                    aria-describedby={
                      errors.user_id
                        ? 'pelanggaran-form-user_id-error'
                        : 'pelanggaran-form-user_id-hint'
                    }
                    onChange={field.onChange}
                  >
                    <NativeSelectOption value="">Pilih warga</NativeSelectOption>
                    {showCurrentWargaFallback && pelanggaran ? (
                      <NativeSelectOption value={pelanggaran.user_id}>
                        {pelanggaran.warga_nama} (saat ini)
                      </NativeSelectOption>
                    ) : null}
                    {wargaOptions.items.map((option) => (
                      <NativeSelectOption key={option.user_id} value={option.user_id}>
                        {formatWargaOptionLabel(option)}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                )}
              />
            )}
          </FormField>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              id="pelanggaran-form-jenis"
              label="Jenis pelanggaran"
              error={errors.jenis?.message}
            >
              <Input
                id="pelanggaran-form-jenis"
                aria-invalid={Boolean(errors.jenis)}
                aria-describedby={errors.jenis ? 'pelanggaran-form-jenis-error' : undefined}
                autoComplete="off"
                maxLength={PELANGGARAN_JENIS_MAX}
                placeholder="Mis. Keterlambatan"
                {...register('jenis')}
              />
            </FormField>
            <FormField
              id="pelanggaran-form-tanggal"
              label="Tanggal"
              error={errors.tanggal?.message}
            >
              <Input
                id="pelanggaran-form-tanggal"
                type="date"
                aria-invalid={Boolean(errors.tanggal)}
                aria-describedby={errors.tanggal ? 'pelanggaran-form-tanggal-error' : undefined}
                {...register('tanggal')}
              />
            </FormField>
          </div>

          <FormField
            id="pelanggaran-form-deskripsi"
            label="Deskripsi"
            error={errors.deskripsi?.message}
          >
            <Textarea
              id="pelanggaran-form-deskripsi"
              aria-invalid={Boolean(errors.deskripsi)}
              aria-describedby={errors.deskripsi ? 'pelanggaran-form-deskripsi-error' : undefined}
              maxLength={PELANGGARAN_DESKRIPSI_MAX}
              {...register('deskripsi')}
            />
          </FormField>

          <FormField
            id="pelanggaran-form-sanksi"
            label="Sanksi"
            error={errors.sanksi?.message}
            hint="Opsional."
          >
            <Textarea
              id="pelanggaran-form-sanksi"
              aria-invalid={Boolean(errors.sanksi)}
              aria-describedby={
                errors.sanksi ? 'pelanggaran-form-sanksi-error' : 'pelanggaran-form-sanksi-hint'
              }
              maxLength={PELANGGARAN_SANKSI_MAX}
              {...register('sanksi')}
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
            <Button type="submit" disabled={submitBlocked}>
              {isSubmitting ? 'Menyimpan…' : pelanggaran ? 'Simpan perubahan' : 'Catat pelanggaran'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
