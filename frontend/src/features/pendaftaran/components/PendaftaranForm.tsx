import { Link } from 'react-router-dom'
import { Controller, type Path } from 'react-hook-form'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Textarea } from '@/components/ui/textarea'
import type { User } from '@/features/auth/api'
import { formatRupiah } from '@/lib/format'

import type { AsramaOption } from '../api'
import {
  JENIS_ASRAMA_LABEL,
  JENIS_KELAMIN_LABEL,
  STATUS_PELAJAR_LABEL,
  labelDokumen,
} from '../constants'
import { usePendaftaranForm } from '../hooks/usePendaftaranForm'
import type { PendaftaranFormValues } from '../schemas'

type PendaftaranFormProps = {
  user: User
  asramas: AsramaOption[]
}

export function PendaftaranForm({ user, asramas }: PendaftaranFormProps) {
  const openAsramas = asramas.filter((item) => item.pendaftaran_dibuka)
  const { form, submit, isSubmitting, errorMessage, profileErrors } = usePendaftaranForm({
    asramas: openAsramas,
  })
  const {
    register,
    control,
    watch,
    formState: { errors },
  } = form

  const selectedId = watch('asrama_id')
  const selected = openAsramas.find((item) => item.id === selectedId) ?? null
  const profileItems = [
    { key: 'nama', label: 'Nama lengkap', value: user.nama },
    { key: 'email', label: 'Email', value: user.email },
    { key: 'no_hp', label: 'Nomor HP', value: user.no_hp || 'Belum diisi' },
    {
      key: 'jenis_kelamin',
      label: 'Jenis kelamin',
      value: JENIS_KELAMIN_LABEL[user.jenis_kelamin] ?? (user.jenis_kelamin || 'Belum diisi'),
    },
    { key: 'asal_daerah', label: 'Asal daerah', value: user.asal_daerah || 'Belum diisi' },
    {
      key: 'status_pelajar',
      label: 'Status pelajar',
      value: STATUS_PELAJAR_LABEL[user.status_pelajar] ?? (user.status_pelajar || 'Belum diisi'),
    },
  ]

  return (
    <div className="flex flex-col gap-6">
      <section
        aria-labelledby="pendaftaran-data-diri-heading"
        className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
      >
        <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2
              id="pendaftaran-data-diri-heading"
              className="font-display text-xs tracking-[0.16em] text-primary uppercase"
            >
              Data diri
            </h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Data diri diambil dari profil akun Anda dan divalidasi ulang oleh server saat
              pendaftaran dikirim.
            </p>
          </div>
          <Link
            to="/profile"
            className="text-sm font-semibold text-primary underline underline-offset-4"
          >
            Ubah di Profil
          </Link>
        </div>

        {profileErrors.user ? (
          <Alert variant="destructive" className="mb-4">
            <AlertTitle>Data diri tidak valid</AlertTitle>
            <AlertDescription>{profileErrors.user}</AlertDescription>
          </Alert>
        ) : null}

        <dl className="grid gap-4 sm:grid-cols-2">
          {profileItems.map((item) => (
            <div key={item.key} className="flex flex-col gap-1">
              <dt className="text-xs text-muted-foreground">{item.label}</dt>
              <dd className="text-sm font-semibold">{item.value}</dd>
              {profileErrors[item.key] ? (
                <p role="alert" className="text-xs font-medium text-destructive">
                  {profileErrors[item.key]}
                </p>
              ) : null}
            </div>
          ))}
        </dl>
      </section>

      <form
        noValidate
        onSubmit={submit}
        className="flex flex-col gap-5 border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
      >
        <div>
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Formulir pendaftaran
          </p>
          <h2 className="mt-2 font-display text-2xl uppercase">Pilih asrama tujuan</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            Satu pendaftaran hanya untuk satu asrama. Anda dapat mengganti asrama tujuan selama
            status masih menunggu persetujuan.
          </p>
        </div>

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Pendaftaran gagal dikirim</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        <FormField id="pendaftaran-asrama" label="Asrama tujuan" error={errors.asrama_id?.message}>
          <NativeSelect
            id="pendaftaran-asrama"
            aria-invalid={Boolean(errors.asrama_id)}
            aria-describedby={errors.asrama_id ? 'pendaftaran-asrama-error' : undefined}
            {...register('asrama_id')}
          >
            <NativeSelectOption value="">Pilih asrama…</NativeSelectOption>
            {openAsramas.map((item) => (
              <NativeSelectOption key={item.id} value={item.id}>
                {item.nama} — {JENIS_ASRAMA_LABEL[item.jenis] ?? item.jenis}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormField>

        {selected ? (
          <div className="rounded-base border-2 border-border bg-background p-4">
            <dl className="grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs text-muted-foreground">Jenis asrama</dt>
                <dd className="font-semibold">
                  {JENIS_ASRAMA_LABEL[selected.jenis] ?? selected.jenis}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Iuran</dt>
                <dd className="font-semibold">
                  {formatRupiah(selected.iuran_nominal)} / {selected.periode_tagihan}
                </dd>
              </div>
              {selected.alamat ? (
                <div className="sm:col-span-2">
                  <dt className="text-xs text-muted-foreground">Alamat</dt>
                  <dd>{selected.alamat}</dd>
                </div>
              ) : null}
              {selected.syarat_asal_daerah ? (
                <div className="sm:col-span-2">
                  <dt className="text-xs text-muted-foreground">Syarat asal daerah</dt>
                  <dd>{selected.syarat_asal_daerah}</dd>
                </div>
              ) : null}
              <div>
                <dt className="text-xs text-muted-foreground">Wajib status pelajar</dt>
                <dd>{selected.wajib_status_pelajar ? 'Ya' : 'Tidak'}</dd>
              </div>
              <div className="sm:col-span-2">
                <dt className="text-xs text-muted-foreground">Aturan keanggotaan</dt>
                <dd className="whitespace-pre-line">
                  {selected.aturan_keanggotaan || 'Belum ada aturan tambahan.'}
                </dd>
              </div>
            </dl>
          </div>
        ) : null}

        <FormField id="pendaftaran-alamat" label="Alamat (opsional)" error={errors.alamat?.message}>
          <Textarea
            id="pendaftaran-alamat"
            aria-invalid={Boolean(errors.alamat)}
            aria-describedby={errors.alamat ? 'pendaftaran-alamat-error' : undefined}
            {...register('alamat')}
          />
        </FormField>

        <FormField
          id="pendaftaran-catatan"
          label="Catatan (opsional)"
          error={errors.catatan?.message}
        >
          <Textarea
            id="pendaftaran-catatan"
            aria-invalid={Boolean(errors.catatan)}
            aria-describedby={errors.catatan ? 'pendaftaran-catatan-error' : undefined}
            {...register('catatan')}
          />
        </FormField>

        {selected ? (
          <fieldset className="flex flex-col gap-3">
            <legend className="text-sm font-semibold">Dokumen wajib</legend>
            {selected.dokumen_wajib.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                Asrama ini tidak mewajibkan dokumen tambahan.
              </p>
            ) : (
              selected.dokumen_wajib.map((jenis) => {
                const fieldName = `dokumen.${jenis}` as Path<PendaftaranFormValues>
                const error = errors.dokumen?.[jenis]?.message
                const inputId = `pendaftaran-dokumen-${jenis}`
                return (
                  <Controller
                    key={jenis}
                    control={control}
                    name={fieldName}
                    render={({ field }) => {
                      const selectedFile = field.value instanceof File ? field.value : null
                      return (
                        <FormField
                          id={inputId}
                          label={`Dokumen ${labelDokumen(jenis)}`}
                          hint="Format JPG, PNG, atau PDF, maksimal 5 MB."
                          error={error}
                        >
                          <Input
                            id={inputId}
                            type="file"
                            accept=".jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf"
                            aria-invalid={Boolean(error)}
                            aria-describedby={error ? `${inputId}-error` : `${inputId}-hint`}
                            onChange={(event) => field.onChange(event.target.files?.[0] ?? null)}
                          />
                          {selectedFile ? (
                            <p className="text-xs text-muted-foreground">
                              Dipilih: {selectedFile.name}
                            </p>
                          ) : null}
                        </FormField>
                      )
                    }}
                  />
                )
              })
            )}
          </fieldset>
        ) : null}

        <Button type="submit" size="lg" disabled={isSubmitting} className="w-fit">
          {isSubmitting ? 'Mengirim pendaftaran…' : 'Kirim pendaftaran'}
        </Button>
      </form>
    </div>
  )
}
