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
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { describeApiError } from '@/lib/api-errors'

import type { Asrama } from '../api'
import { JENIS_ASRAMA_OPTIONS, PERIODE_TAGIHAN_OPTIONS } from '../constants'
import { useAsramaForm } from '../hooks/useAsramaForm'

type AsramaFormDialogProps = {
  asrama: Asrama | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function AsramaFormDialog({ asrama, open, onOpenChange }: AsramaFormDialogProps) {
  const { form, submit, isSubmitting, error } = useAsramaForm({
    asrama,
    onSuccess: () => onOpenChange(false),
  })
  const {
    register,
    control,
    formState: { errors },
  } = form
  const isEdit = Boolean(asrama)
  const errorMessage = error ? describeApiError(error, 'Asrama gagal disimpan. Coba lagi.') : null

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{isEdit ? 'Ubah asrama' : 'Tambah asrama'}</DialogTitle>
          <DialogDescription>
            {isEdit
              ? 'Perbarui konfigurasi asrama. Perubahan berlaku untuk seluruh data di asrama ini.'
              : 'Asrama baru otomatis mendapat role default Pengelola dan Warga.'}
          </DialogDescription>
        </DialogHeader>

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          {errorMessage ? (
            <Alert variant="destructive">
              <AlertTitle>Gagal menyimpan asrama</AlertTitle>
              <AlertDescription>{errorMessage}</AlertDescription>
            </Alert>
          ) : null}

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <FormField id="asrama-nama" label="Nama asrama" error={errors.nama?.message}>
                <Input id="asrama-nama" aria-invalid={Boolean(errors.nama)} {...register('nama')} />
              </FormField>
            </div>

            <FormField id="asrama-jenis" label="Jenis asrama" error={errors.jenis?.message}>
              <NativeSelect id="asrama-jenis" {...register('jenis')}>
                {JENIS_ASRAMA_OPTIONS.map((option) => (
                  <NativeSelectOption key={option.value} value={option.value}>
                    {option.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>

            <FormField
              id="asrama-iuran"
              label="Iuran nominal (Rp)"
              error={errors.iuran_nominal?.message}
            >
              <Input
                id="asrama-iuran"
                type="number"
                min={0}
                step={1000}
                aria-invalid={Boolean(errors.iuran_nominal)}
                {...register('iuran_nominal', { valueAsNumber: true })}
              />
            </FormField>

            <FormField
              id="asrama-periode"
              label="Periode tagihan"
              error={errors.periode_tagihan?.message}
            >
              <NativeSelect id="asrama-periode" {...register('periode_tagihan')}>
                {PERIODE_TAGIHAN_OPTIONS.map((option) => (
                  <NativeSelectOption key={option.value} value={option.value}>
                    {option.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormField>

            <FormField
              id="asrama-jatuh-tempo"
              label="Tanggal jatuh tempo"
              error={errors.tanggal_jatuh_tempo?.message}
              hint="Angka 1–28."
            >
              <Input
                id="asrama-jatuh-tempo"
                type="number"
                min={1}
                max={28}
                aria-invalid={Boolean(errors.tanggal_jatuh_tempo)}
                {...register('tanggal_jatuh_tempo', { valueAsNumber: true })}
              />
            </FormField>

            <div className="sm:col-span-2">
              <FormField id="asrama-alamat" label="Alamat" error={errors.alamat?.message}>
                <Textarea
                  id="asrama-alamat"
                  aria-invalid={Boolean(errors.alamat)}
                  {...register('alamat')}
                />
              </FormField>
            </div>

            <div className="sm:col-span-2">
              <FormField
                id="asrama-aturan"
                label="Aturan keanggotaan"
                error={errors.aturan_keanggotaan?.message}
              >
                <Textarea
                  id="asrama-aturan"
                  aria-invalid={Boolean(errors.aturan_keanggotaan)}
                  {...register('aturan_keanggotaan')}
                />
              </FormField>
            </div>

            <FormField
              id="asrama-syarat-daerah"
              label="Syarat asal daerah"
              error={errors.syarat_asal_daerah?.message}
              hint="Opsional, maksimal 100 karakter."
            >
              <Input
                id="asrama-syarat-daerah"
                aria-invalid={Boolean(errors.syarat_asal_daerah)}
                {...register('syarat_asal_daerah')}
              />
            </FormField>

            <div className="sm:col-span-2">
              <FormField
                id="asrama-dokumen"
                label="Dokumen wajib"
                error={errors.dokumen_wajib_text?.message}
                hint="Gunakan kode ktp, kk, atau kartu_pelajar; satu per baris, maksimal 10 dokumen."
              >
                <Textarea
                  id="asrama-dokumen"
                  aria-invalid={Boolean(errors.dokumen_wajib_text)}
                  {...register('dokumen_wajib_text')}
                />
              </FormField>
            </div>
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <Controller
              control={control}
              name="wajib_status_pelajar"
              render={({ field }) => (
                <div className="flex items-start justify-between gap-3 rounded-base border-2 border-border bg-background p-3">
                  <div className="flex flex-col gap-1">
                    <Label htmlFor="asrama-wajib-pelajar">Wajib status pelajar</Label>
                    <p className="text-xs text-muted-foreground">
                      Pendaftar harus mengisi status pelajar.
                    </p>
                  </div>
                  <Switch
                    id="asrama-wajib-pelajar"
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </div>
              )}
            />
            <Controller
              control={control}
              name="pendaftaran_dibuka"
              render={({ field }) => (
                <div className="flex items-start justify-between gap-3 rounded-base border-2 border-border bg-background p-3">
                  <div className="flex flex-col gap-1">
                    <Label htmlFor="asrama-pendaftaran">Pendaftaran dibuka</Label>
                    <p className="text-xs text-muted-foreground">
                      Calon warga dapat mengirim pendaftaran.
                    </p>
                  </div>
                  <Switch
                    id="asrama-pendaftaran"
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </div>
              )}
            />
            <Controller
              control={control}
              name="is_active"
              render={({ field }) => (
                <div className="flex items-start justify-between gap-3 rounded-base border-2 border-border bg-background p-3 sm:col-span-2">
                  <div className="flex flex-col gap-1">
                    <Label htmlFor="asrama-aktif">Asrama aktif</Label>
                    <p className="text-xs text-muted-foreground">
                      Asrama nonaktif tidak dapat dipilih sebagai konteks aktif.
                    </p>
                  </div>
                  <Switch
                    id="asrama-aktif"
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </div>
              )}
            />
          </div>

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
              {isSubmitting ? 'Menyimpan…' : isEdit ? 'Simpan perubahan' : 'Tambah asrama'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
