import { Link } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { AsramaOption } from '../api'
import { JENIS_ASRAMA_LABEL } from '../constants'
import { useChangeAsramaForm } from '../hooks/useChangeAsramaForm'

type ChangeAsramaSectionProps = {
  asramas: AsramaOption[]
  currentAsramaId: string
}

export function ChangeAsramaSection({ asramas, currentAsramaId }: ChangeAsramaSectionProps) {
  const openOptions = asramas.filter(
    (item) => item.pendaftaran_dibuka && item.id !== currentAsramaId,
  )
  const initialAsramaId = openOptions.some((item) => item.id === currentAsramaId)
    ? currentAsramaId
    : ''
  const { form, submit, isSubmitting, isSuccess, errorMessage, profileErrors, requirementErrors } =
    useChangeAsramaForm({ initialAsramaId })
  const {
    register,
    formState: { errors },
  } = form
  const profileMessages = Object.values(profileErrors)

  if (openOptions.length === 0) {
    return (
      <section className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6">
        <h2 className="font-display text-sm tracking-[0.12em] text-primary uppercase">
          Ganti asrama tujuan
        </h2>
        <p className="mt-2 text-sm text-muted-foreground">
          Tidak ada asrama lain yang membuka pendaftaran saat ini. Asrama tujuan tetap terkunci
          setelah pendaftaran diputuskan.
        </p>
      </section>
    )
  }

  return (
    <section
      aria-labelledby="ganti-asrama-heading"
      className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
    >
      <h2
        id="ganti-asrama-heading"
        className="font-display text-sm tracking-[0.12em] text-primary uppercase"
      >
        Ganti asrama tujuan
      </h2>
      <p className="mt-2 text-sm text-muted-foreground">
        Selama status menunggu, Anda dapat memindahkan pendaftaran ke asrama lain yang membuka
        pendaftaran. Syarat dan dokumen wajib asrama baru akan divalidasi ulang.
      </p>

      {isSuccess ? (
        <Alert className="mt-4">
          <AlertTitle>Asrama tujuan diperbarui</AlertTitle>
          <AlertDescription>
            Pendaftaran Anda sekarang ditujukan ke asrama yang dipilih.
          </AlertDescription>
        </Alert>
      ) : null}
      {errorMessage ? (
        <Alert variant="destructive" className="mt-4">
          <AlertTitle>Gagal mengganti asrama</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}
      {profileMessages.length > 0 ? (
        <Alert variant="destructive" className="mt-4">
          <AlertTitle>Syarat data diri belum terpenuhi</AlertTitle>
          <AlertDescription>
            {profileMessages.join(' ')}{' '}
            <Link to="/profile" className="font-semibold underline underline-offset-4">
              Perbarui profil
            </Link>
          </AlertDescription>
        </Alert>
      ) : null}
      {requirementErrors.length > 0 ? (
        <Alert variant="destructive" className="mt-4">
          <AlertTitle>Syarat asrama baru belum terpenuhi</AlertTitle>
          <AlertDescription>{requirementErrors.join(' ')}</AlertDescription>
        </Alert>
      ) : null}

      <form noValidate onSubmit={submit} className="mt-4 flex flex-col gap-4 sm:max-w-md">
        <FormField
          id="ganti-asrama-tujuan"
          label="Asrama tujuan baru"
          error={errors.asrama_id?.message}
        >
          <NativeSelect
            id="ganti-asrama-tujuan"
            aria-invalid={Boolean(errors.asrama_id)}
            aria-describedby={errors.asrama_id ? 'ganti-asrama-tujuan-error' : undefined}
            {...register('asrama_id')}
          >
            <NativeSelectOption value="">Pilih asrama…</NativeSelectOption>
            {openOptions.map((item) => (
              <NativeSelectOption key={item.id} value={item.id}>
                {item.nama} — {JENIS_ASRAMA_LABEL[item.jenis] ?? item.jenis}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormField>
        <Button type="submit" disabled={isSubmitting} className="w-fit">
          {isSubmitting ? 'Menyimpan…' : 'Simpan asrama tujuan'}
        </Button>
      </form>
    </section>
  )
}
