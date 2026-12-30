import { Controller } from 'react-hook-form'
import { useMemo, useState } from 'react'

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
import { formatUkuranBerkas } from '@/lib/format'

import type { KamarOption, Pengaduan } from '../api'
import { PENGADUAN_FOTO_ACCEPT } from '../constants'
import { usePengaduanForm } from '../hooks/usePengaduanForm'
import { usePengaduanKamarOptions } from '../hooks/usePengaduanKamarOptions'
import { formatKamarOptionLabel } from '../utils'
import { PengaduanFoto } from './PengaduanFoto'

type PengaduanFormDialogProps = {
  pengaduan: Pengaduan | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSaved: (saved: Pengaduan, mode: 'create' | 'edit') => void
}

export function PengaduanFormDialog({
  pengaduan,
  open,
  onOpenChange,
  onSaved,
}: PengaduanFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = usePengaduanForm({
    pengaduan,
    onSuccess: onSaved,
  })
  const { canView } = usePermissions()
  const canViewKamar = canView('kamar')
  const kamarOptions = usePengaduanKamarOptions(canViewKamar)
  const {
    register,
    control,
    watch,
    clearErrors,
    formState: { errors },
  } = form
  const foto = watch('foto')
  const [fotoInputKey, setFotoInputKey] = useState(0)

  const options = useMemo<KamarOption[]>(() => {
    const list = [...kamarOptions.items]
    if (pengaduan?.kamar_id && !list.some((option) => option.id === pengaduan.kamar_id)) {
      list.unshift({
        id: pengaduan.kamar_id,
        asrama_id: pengaduan.asrama_id,
        kode: pengaduan.kamar_kode || 'Kamar saat ini',
        is_active: true,
        asrama_nama: '',
      })
    }
    return list
  }, [kamarOptions.items, pengaduan])

  const kamarDescribedBy = errors.kamar_id
    ? 'pengaduan-form-kamar_id-error'
    : canViewKamar
      ? 'pengaduan-form-kamar_id-hint'
      : undefined

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{pengaduan ? 'Ubah pengaduan' : 'Catat pengaduan'}</DialogTitle>
          <DialogDescription>
            {pengaduan
              ? 'Perbarui informasi pengaduan, kamar, atau foto pada asrama aktif.'
              : 'Catat temuan kerusakan atau keluhan pada asrama aktif. Status awal adalah Baru.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan pengaduan</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="pengaduan-form-judul" label="Judul" error={errors.judul?.message}>
            <Input
              id="pengaduan-form-judul"
              aria-invalid={Boolean(errors.judul)}
              aria-describedby={errors.judul ? 'pengaduan-form-judul-error' : undefined}
              autoComplete="off"
              maxLength={160}
              placeholder="Mis. Keran kamar bocor"
              {...register('judul')}
            />
          </FormField>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              id="pengaduan-form-kategori"
              label="Kategori"
              error={errors.kategori?.message}
            >
              <Input
                id="pengaduan-form-kategori"
                aria-invalid={Boolean(errors.kategori)}
                aria-describedby={errors.kategori ? 'pengaduan-form-kategori-error' : undefined}
                autoComplete="off"
                maxLength={60}
                placeholder="Mis. Listrik, Kebersihan, Fasilitas"
                {...register('kategori')}
              />
            </FormField>

            <FormField
              id="pengaduan-form-kamar_id"
              label="Kamar (opsional)"
              error={errors.kamar_id?.message}
              hint={
                canViewKamar
                  ? 'Hanya kamar pada asrama aktif yang dapat dipilih.'
                  : 'Daftar kamar memerlukan akses menu Kamar.'
              }
            >
              {!canViewKamar ? (
                <NativeSelect
                  id="pengaduan-form-kamar_id"
                  disabled
                  aria-invalid={Boolean(errors.kamar_id)}
                  aria-describedby={kamarDescribedBy}
                  {...register('kamar_id')}
                >
                  <NativeSelectOption value="">Tanpa kamar</NativeSelectOption>
                  {pengaduan?.kamar_id ? (
                    <NativeSelectOption value={pengaduan.kamar_id}>
                      {pengaduan.kamar_kode || 'Kamar saat ini'}
                    </NativeSelectOption>
                  ) : null}
                </NativeSelect>
              ) : kamarOptions.isLoading ? (
                <LoadingState rows={1} label="Memuat daftar kamar…" />
              ) : kamarOptions.error ? (
                <QueryErrorState
                  error={kamarOptions.error}
                  onRetry={() => void kamarOptions.refetch()}
                />
              ) : (
                <NativeSelect
                  id="pengaduan-form-kamar_id"
                  aria-invalid={Boolean(errors.kamar_id)}
                  aria-describedby={kamarDescribedBy}
                  {...register('kamar_id')}
                >
                  <NativeSelectOption value="">Tanpa kamar</NativeSelectOption>
                  {options.map((option) => (
                    <NativeSelectOption key={option.id} value={option.id}>
                      {formatKamarOptionLabel(option)}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              )}
            </FormField>
          </div>

          <FormField
            id="pengaduan-form-deskripsi"
            label="Deskripsi"
            error={errors.deskripsi?.message}
          >
            <Textarea
              id="pengaduan-form-deskripsi"
              aria-invalid={Boolean(errors.deskripsi)}
              aria-describedby={errors.deskripsi ? 'pengaduan-form-deskripsi-error' : undefined}
              maxLength={5000}
              placeholder="Jelaskan temuan atau keluhan secara rinci."
              {...register('deskripsi')}
            />
          </FormField>

          {pengaduan?.foto_url ? (
            <section className="flex flex-col gap-2">
              <h3 className="text-sm font-medium">Foto saat ini</h3>
              <PengaduanFoto id={pengaduan.id} hasFoto alt={`Foto pengaduan ${pengaduan.judul}`} />
            </section>
          ) : null}

          <Controller
            control={control}
            name="foto"
            render={({ field }) => (
              <FormField
                id="pengaduan-form-foto"
                label={pengaduan?.foto_url ? 'Ganti foto (opsional)' : 'Foto (opsional)'}
                error={errors.foto?.message}
                hint="Format JPG atau PNG. Ukuran maksimal 5 MB."
              >
                <Input
                  key={fotoInputKey}
                  id="pengaduan-form-foto"
                  type="file"
                  accept={PENGADUAN_FOTO_ACCEPT}
                  aria-invalid={Boolean(errors.foto)}
                  aria-describedby={
                    errors.foto ? 'pengaduan-form-foto-error' : 'pengaduan-form-foto-hint'
                  }
                  disabled={isSubmitting}
                  onChange={(event) => {
                    field.onChange(event.target.files?.[0] ?? null)
                    clearErrors('foto')
                  }}
                />
                {foto instanceof File ? (
                  <div className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-base border-2 border-border bg-background p-3">
                    <p className="text-xs text-muted-foreground">
                      File dipilih: <span className="font-medium text-foreground">{foto.name}</span>{' '}
                      ({formatUkuranBerkas(foto.size)})
                    </p>
                    <Button
                      type="button"
                      variant="outline"
                      size="xs"
                      onClick={() => {
                        field.onChange(null)
                        clearErrors('foto')
                        setFotoInputKey((value) => value + 1)
                      }}
                      disabled={isSubmitting}
                    >
                      Batalkan pilihan
                    </Button>
                  </div>
                ) : null}
              </FormField>
            )}
          />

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
              {isSubmitting ? 'Menyimpan…' : pengaduan ? 'Simpan perubahan' : 'Catat pengaduan'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
