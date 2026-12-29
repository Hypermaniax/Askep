import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { User } from '../api'
import { useProfileForm } from '../hooks/useProfileForm'
import { FormField } from './FormField'

export function ProfileForm({ user }: { user: User }) {
  const { form, submit, isSubmitting, isSuccess, errorMessage } = useProfileForm(user)
  const {
    register,
    formState: { errors },
  } = form

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-4">
      {isSuccess ? (
        <Alert>
          <AlertTitle>Profil tersimpan</AlertTitle>
          <AlertDescription>Perubahan profil Anda sudah diperbarui.</AlertDescription>
        </Alert>
      ) : null}
      {errorMessage ? (
        <Alert variant="destructive">
          <AlertTitle>Gagal menyimpan</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="sm:col-span-2">
          <FormField id="profile-nama" label="Nama lengkap" error={errors.nama?.message}>
            <Input
              id="profile-nama"
              autoComplete="name"
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'profile-nama-error' : undefined}
              {...register('nama')}
            />
          </FormField>
        </div>
        <FormField id="profile-no-hp" label="Nomor HP" error={errors.no_hp?.message}>
          <Input
            id="profile-no-hp"
            type="tel"
            autoComplete="tel"
            aria-invalid={Boolean(errors.no_hp)}
            aria-describedby={errors.no_hp ? 'profile-no-hp-error' : undefined}
            {...register('no_hp')}
          />
        </FormField>
        <FormField
          id="profile-jenis-kelamin"
          label="Jenis kelamin"
          error={errors.jenis_kelamin?.message}
        >
          <NativeSelect id="profile-jenis-kelamin" {...register('jenis_kelamin')}>
            <NativeSelectOption value="">Tidak diisi</NativeSelectOption>
            <NativeSelectOption value="L">Laki-laki</NativeSelectOption>
            <NativeSelectOption value="P">Perempuan</NativeSelectOption>
          </NativeSelect>
        </FormField>
        <FormField id="profile-asal-daerah" label="Asal daerah" error={errors.asal_daerah?.message}>
          <Input
            id="profile-asal-daerah"
            autoComplete="address-level1"
            aria-invalid={Boolean(errors.asal_daerah)}
            aria-describedby={errors.asal_daerah ? 'profile-asal-daerah-error' : undefined}
            {...register('asal_daerah')}
          />
        </FormField>
        <FormField
          id="profile-status-pelajar"
          label="Status pelajar"
          error={errors.status_pelajar?.message}
        >
          <NativeSelect id="profile-status-pelajar" {...register('status_pelajar')}>
            <NativeSelectOption value="">Tidak diisi</NativeSelectOption>
            <NativeSelectOption value="pelajar">Pelajar</NativeSelectOption>
            <NativeSelectOption value="mahasiswa">Mahasiswa</NativeSelectOption>
            <NativeSelectOption value="lainnya">Lainnya</NativeSelectOption>
          </NativeSelect>
        </FormField>
      </div>

      <Button type="submit" size="lg" disabled={isSubmitting} className="w-fit">
        {isSubmitting ? 'Menyimpan…' : 'Simpan perubahan'}
      </Button>
    </form>
  )
}
