import { Controller } from 'react-hook-form'
import { useState } from 'react'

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
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { formatUkuranBerkas } from '@/lib/format'

import type { Kegiatan } from '../api'
import { COVER_ACCEPT } from '../constants'
import { useKegiatanActions } from '../hooks/useKegiatanActions'
import { useKegiatanCover } from '../hooks/useKegiatanCover'
import { useKegiatanForm } from '../hooks/useKegiatanForm'
import { describeKegiatanError } from '../utils'
import { CoverPreview } from './CoverPreview'

type KegiatanFormDialogProps = {
  kegiatan: Kegiatan | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function KegiatanFormDialog({ kegiatan, open, onOpenChange }: KegiatanFormDialogProps) {
  const { form, submit, isSubmitting, errorMessage } = useKegiatanForm({
    kegiatan,
    onSuccess: () => onOpenChange(false),
  })
  const { removeCover } = useKegiatanActions()
  const {
    register,
    control,
    watch,
    formState: { errors },
  } = form
  const cover = watch('cover')
  const [coverInputKey, setCoverInputKey] = useState(0)
  const [existingCoverRemoved, setExistingCoverRemoved] = useState(false)
  const showExistingCover = Boolean(kegiatan?.cover_url) && !existingCoverRemoved
  const existingCover = useKegiatanCover(kegiatan?.id ?? null, showExistingCover)

  const handleRemoveCover = async () => {
    if (!kegiatan) return
    try {
      await removeCover.mutateAsync(kegiatan.id)
      setExistingCoverRemoved(true)
    } catch {
      return
    }
  }

  return (
    <Dialog open={open} onOpenChange={(next) => (!isSubmitting ? onOpenChange(next) : undefined)}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{kegiatan ? 'Ubah kegiatan' : 'Tambah kegiatan'}</DialogTitle>
          <DialogDescription>
            {kegiatan
              ? 'Perbarui informasi kegiatan, publikasi, atau cover pada asrama aktif.'
              : 'Jadwalkan kegiatan baru pada asrama aktif. Toggle tampil di publik default nonaktif.'}
          </DialogDescription>
        </DialogHeader>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan kegiatan</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <form noValidate onSubmit={submit} className="flex flex-col gap-4">
          <FormField id="kegiatan-nama" label="Nama kegiatan" error={errors.nama?.message}>
            <Input
              id="kegiatan-nama"
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'kegiatan-nama-error' : undefined}
              autoComplete="off"
              {...register('nama')}
            />
          </FormField>

          <div className="grid gap-4 sm:grid-cols-3">
            <FormField id="kegiatan-tanggal" label="Tanggal" error={errors.tanggal?.message}>
              <Input
                id="kegiatan-tanggal"
                type="date"
                aria-invalid={Boolean(errors.tanggal)}
                aria-describedby={errors.tanggal ? 'kegiatan-tanggal-error' : undefined}
                {...register('tanggal')}
              />
            </FormField>
            <FormField
              id="kegiatan-waktu-mulai"
              label="Waktu mulai"
              error={errors.waktu_mulai?.message}
            >
              <Input
                id="kegiatan-waktu-mulai"
                type="time"
                aria-invalid={Boolean(errors.waktu_mulai)}
                aria-describedby={errors.waktu_mulai ? 'kegiatan-waktu-mulai-error' : undefined}
                {...register('waktu_mulai')}
              />
            </FormField>
            <FormField
              id="kegiatan-waktu-selesai"
              label="Waktu selesai"
              error={errors.waktu_selesai?.message}
              hint="Opsional."
            >
              <Input
                id="kegiatan-waktu-selesai"
                type="time"
                aria-invalid={Boolean(errors.waktu_selesai)}
                aria-describedby={
                  errors.waktu_selesai
                    ? 'kegiatan-waktu-selesai-error'
                    : 'kegiatan-waktu-selesai-hint'
                }
                {...register('waktu_selesai')}
              />
            </FormField>
          </div>

          <FormField id="kegiatan-lokasi" label="Lokasi" error={errors.lokasi?.message}>
            <Input
              id="kegiatan-lokasi"
              aria-invalid={Boolean(errors.lokasi)}
              aria-describedby={errors.lokasi ? 'kegiatan-lokasi-error' : undefined}
              autoComplete="off"
              placeholder="Mis. Masjid asrama"
              {...register('lokasi')}
            />
          </FormField>

          <FormField id="kegiatan-deskripsi" label="Deskripsi" error={errors.deskripsi?.message}>
            <Textarea
              id="kegiatan-deskripsi"
              aria-invalid={Boolean(errors.deskripsi)}
              aria-describedby={errors.deskripsi ? 'kegiatan-deskripsi-error' : undefined}
              {...register('deskripsi')}
            />
          </FormField>

          {showExistingCover && kegiatan ? (
            <section className="flex flex-col gap-2">
              <h3 className="text-sm font-medium">Cover saat ini</h3>
              {existingCover.isLoading ? (
                <LoadingState rows={1} label="Memuat cover kegiatan…" />
              ) : existingCover.error ? (
                <QueryErrorState
                  error={existingCover.error}
                  onRetry={() => void existingCover.refetch()}
                />
              ) : existingCover.data ? (
                <CoverPreview blob={existingCover.data} alt={`Cover kegiatan ${kegiatan.nama}`} />
              ) : null}
              <div>
                <Button
                  type="button"
                  variant="destructive"
                  size="xs"
                  onClick={() => void handleRemoveCover()}
                  disabled={removeCover.isPending || isSubmitting}
                >
                  {removeCover.isPending ? 'Menghapus cover…' : 'Hapus cover'}
                </Button>
              </div>
              {removeCover.error ? (
                <p role="alert" className="text-xs font-medium text-destructive">
                  {describeKegiatanError(removeCover.error, 'Cover gagal dihapus. Coba lagi.')}
                </p>
              ) : null}
            </section>
          ) : null}

          <Controller
            control={control}
            name="cover"
            render={({ field }) => (
              <FormField
                id="kegiatan-cover"
                label={showExistingCover ? 'Ganti cover (opsional)' : 'Cover (opsional)'}
                error={errors.cover?.message}
                hint="Format JPG, PNG, atau PDF. Ukuran maksimal 5 MB."
              >
                <Input
                  key={coverInputKey}
                  id="kegiatan-cover"
                  type="file"
                  accept={COVER_ACCEPT}
                  aria-invalid={Boolean(errors.cover)}
                  aria-describedby={errors.cover ? 'kegiatan-cover-error' : 'kegiatan-cover-hint'}
                  onChange={(event) => field.onChange(event.target.files?.[0] ?? null)}
                />
                {cover instanceof File ? (
                  <div className="mt-2 flex flex-col gap-2 rounded-base border-2 border-border bg-background p-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <p className="text-xs text-muted-foreground">
                        File dipilih:{' '}
                        <span className="font-medium text-foreground">{cover.name}</span> (
                        {formatUkuranBerkas(cover.size)})
                      </p>
                      <Button
                        type="button"
                        variant="outline"
                        size="xs"
                        onClick={() => {
                          field.onChange(null)
                          setCoverInputKey((value) => value + 1)
                        }}
                        disabled={isSubmitting}
                      >
                        Batalkan pilihan
                      </Button>
                    </div>
                    <CoverPreview blob={cover} alt="Pratinjau cover" caption={cover.name} />
                  </div>
                ) : null}
              </FormField>
            )}
          />

          <Controller
            control={control}
            name="tampil_di_publik"
            render={({ field }) => (
              <div className="flex flex-col gap-1.5">
                <div className="flex items-center gap-3">
                  <Switch
                    id="kegiatan-publik"
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    disabled={isSubmitting}
                  />
                  <label htmlFor="kegiatan-publik" className="text-sm font-medium">
                    Tampil di publik
                  </label>
                </div>
                <p className="text-xs text-muted-foreground">
                  Default nonaktif. Aktifkan agar kegiatan tampil di agenda publik untuk tanggal
                  mendatang.
                </p>
              </div>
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
              {isSubmitting ? 'Menyimpan…' : kegiatan ? 'Simpan perubahan' : 'Tambah kegiatan'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
