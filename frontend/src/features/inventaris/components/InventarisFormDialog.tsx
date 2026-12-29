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

import type { Inventaris } from '../api'
import { KATEGORI_SUGGESTIONS, KONDISI_OPTIONS, LOKASI_OPTIONS } from '../constants'
import { useInventarisForm } from '../hooks/useInventarisForm'
import { useKamarOptions } from '../hooks/useKamarOptions'

type InventarisFormDialogProps = {
  inventaris: Inventaris | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function InventarisFormDialog({
  inventaris,
  open,
  onOpenChange,
}: InventarisFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useInventarisForm({
    inventaris,
    onSuccess: () => onOpenChange(false),
  })
  const {
    register,
    watch,
    formState: { errors },
  } = form
  const lokasi = watch('lokasi')

  const kamarOptions = useKamarOptions(lokasi === 'kamar')

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{inventaris ? 'Ubah inventaris' : 'Tambah inventaris'}</DialogTitle>
          <DialogDescription>
            {inventaris
              ? 'Perbarui lokasi, jumlah, kondisi, atau catatan inventaris pada asrama aktif.'
              : 'Tambahkan inventaris kamar atau fasilitas umum pada asrama aktif.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan inventaris</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="inventaris-lokasi" label="Lokasi" error={errors.lokasi?.message}>
            <NativeSelect
              id="inventaris-lokasi"
              aria-invalid={Boolean(errors.lokasi)}
              aria-describedby={errors.lokasi ? 'inventaris-lokasi-error' : undefined}
              {...register('lokasi')}
            >
              {LOKASI_OPTIONS.map((option) => (
                <NativeSelectOption key={option.value} value={option.value}>
                  {option.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>

          {lokasi === 'kamar' ? (
            <FormField id="inventaris-kamar" label="Kamar" error={errors.kamar_id?.message}>
              {kamarOptions.isLoading ? (
                <LoadingState rows={1} label="Memuat kamar aktif…" />
              ) : kamarOptions.error ? (
                <QueryErrorState
                  error={kamarOptions.error}
                  onRetry={() => void kamarOptions.refetch()}
                />
              ) : (
                <>
                  <NativeSelect
                    id="inventaris-kamar"
                    aria-invalid={Boolean(errors.kamar_id)}
                    aria-describedby={
                      errors.kamar_id
                        ? 'inventaris-kamar-error'
                        : kamarOptions.data?.length
                          ? 'inventaris-kamar-hint'
                          : undefined
                    }
                    {...register('kamar_id')}
                  >
                    <NativeSelectOption value="">Pilih kamar</NativeSelectOption>
                    {(kamarOptions.data ?? []).map((option) => (
                      <NativeSelectOption key={option.id} value={option.id}>
                        {option.kode} — {option.asrama_nama} (kapasitas {option.kapasitas})
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                  {kamarOptions.data?.length === 0 ? (
                    <p className="text-xs text-muted-foreground">
                      Belum ada kamar aktif di asrama ini. Pilih Fasilitas umum atau tambahkan kamar
                      lebih dulu.
                    </p>
                  ) : (
                    <p id="inventaris-kamar-hint" className="text-xs text-muted-foreground">
                      Hanya kamar aktif pada asrama aktif yang dapat dipilih.
                    </p>
                  )}
                </>
              )}
            </FormField>
          ) : null}

          <FormField id="inventaris-nama" label="Nama barang" error={errors.nama?.message}>
            <Input
              id="inventaris-nama"
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'inventaris-nama-error' : undefined}
              autoComplete="off"
              {...register('nama')}
            />
          </FormField>

          <FormField id="inventaris-kategori" label="Kategori" error={errors.kategori?.message}>
            <Input
              id="inventaris-kategori"
              list="inventaris-kategori-options"
              aria-invalid={Boolean(errors.kategori)}
              aria-describedby={errors.kategori ? 'inventaris-kategori-error' : undefined}
              autoComplete="off"
              {...register('kategori')}
            />
            <datalist id="inventaris-kategori-options">
              {KATEGORI_SUGGESTIONS.map((kategori) => (
                <option key={kategori} value={kategori} />
              ))}
            </datalist>
          </FormField>

          <FormField id="inventaris-jumlah" label="Jumlah" error={errors.jumlah?.message}>
            <Input
              id="inventaris-jumlah"
              type="number"
              min={1}
              aria-invalid={Boolean(errors.jumlah)}
              aria-describedby={errors.jumlah ? 'inventaris-jumlah-error' : undefined}
              {...register('jumlah', { valueAsNumber: true })}
            />
          </FormField>

          <FormField id="inventaris-kondisi" label="Kondisi" error={errors.kondisi?.message}>
            <NativeSelect
              id="inventaris-kondisi"
              aria-invalid={Boolean(errors.kondisi)}
              aria-describedby={errors.kondisi ? 'inventaris-kondisi-error' : undefined}
              {...register('kondisi')}
            >
              {KONDISI_OPTIONS.map((option) => (
                <NativeSelectOption key={option.value} value={option.value}>
                  {option.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>

          <FormField id="inventaris-catatan" label="Catatan" error={errors.catatan?.message}>
            <Textarea
              id="inventaris-catatan"
              aria-invalid={Boolean(errors.catatan)}
              aria-describedby={errors.catatan ? 'inventaris-catatan-error' : undefined}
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
              {isSubmitting ? 'Menyimpan…' : inventaris ? 'Simpan perubahan' : 'Tambah inventaris'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
