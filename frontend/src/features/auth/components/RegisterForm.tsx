import { ArrowRight, ArrowUpRight, LoaderCircle, TriangleAlert } from 'lucide-react'

import { Link, useLocation, useNavigate } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import { useRegisterForm } from '../hooks/useRegisterForm'
import { FormField } from './FormField'
import { PasswordInput } from './PasswordInput'

type RegisterLocationState = {
  backgroundLocation?: unknown
}

export function RegisterForm() {
  const navigate = useNavigate()
  const location = useLocation()
  const backgroundLocation = (location.state as RegisterLocationState | null)?.backgroundLocation
  const authSwitchState = backgroundLocation ? { backgroundLocation } : undefined
  const { form, submit, isSubmitting, errorMessage } = useRegisterForm({
    onSuccess: (user) => {
      navigate('/login', {
        replace: true,
        state: {
          registeredEmail: user.email,
          ...(backgroundLocation ? { backgroundLocation } : {}),
        },
      })
    },
  })
  const {
    register,
    formState: { errors },
  } = form

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-4">
      {errorMessage ? (
        <Alert variant="destructive">
          <TriangleAlert aria-hidden="true" />
          <AlertTitle>Pendaftaran gagal</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="sm:col-span-2">
          <FormField id="register-nama" label="Nama lengkap" error={errors.nama?.message}>
            <Input
              id="register-nama"
              autoComplete="name"
              className="h-11 bg-background text-base"
              aria-invalid={Boolean(errors.nama)}
              aria-describedby={errors.nama ? 'register-nama-error' : undefined}
              {...register('nama')}
            />
          </FormField>
        </div>
        <div className="sm:col-span-2">
          <FormField id="register-email" label="Email" error={errors.email?.message}>
            <Input
              id="register-email"
              type="email"
              autoComplete="email"
              placeholder="nama@contoh.com"
              className="h-11 bg-background text-base"
              aria-invalid={Boolean(errors.email)}
              aria-describedby={errors.email ? 'register-email-error' : undefined}
              {...register('email')}
            />
          </FormField>
        </div>
        <div className="sm:col-span-2">
          <FormField
            id="register-password"
            label="Password"
            hint="Minimal 8 karakter."
            error={errors.password?.message}
          >
            <PasswordInput
              id="register-password"
              autoComplete="new-password"
              aria-invalid={Boolean(errors.password)}
              aria-describedby={
                errors.password ? 'register-password-error' : 'register-password-hint'
              }
              {...register('password')}
            />
          </FormField>
        </div>
        <FormField id="register-no-hp" label="Nomor HP (opsional)" error={errors.no_hp?.message}>
          <Input
            id="register-no-hp"
            type="tel"
            autoComplete="tel"
            className="h-11 bg-background text-base"
            aria-invalid={Boolean(errors.no_hp)}
            aria-describedby={errors.no_hp ? 'register-no-hp-error' : undefined}
            {...register('no_hp')}
          />
        </FormField>
        <FormField
          id="register-jenis-kelamin"
          label="Jenis kelamin (opsional)"
          error={errors.jenis_kelamin?.message}
        >
          <NativeSelect
            id="register-jenis-kelamin"
            className="h-11 bg-background text-base"
            {...register('jenis_kelamin')}
          >
            <NativeSelectOption value="">Tidak diisi</NativeSelectOption>
            <NativeSelectOption value="L">Laki-laki</NativeSelectOption>
            <NativeSelectOption value="P">Perempuan</NativeSelectOption>
          </NativeSelect>
        </FormField>
        <FormField
          id="register-asal-daerah"
          label="Asal daerah (opsional)"
          error={errors.asal_daerah?.message}
        >
          <Input
            id="register-asal-daerah"
            autoComplete="address-level1"
            className="h-11 bg-background text-base"
            aria-invalid={Boolean(errors.asal_daerah)}
            aria-describedby={errors.asal_daerah ? 'register-asal-daerah-error' : undefined}
            {...register('asal_daerah')}
          />
        </FormField>
        <FormField
          id="register-status-pelajar"
          label="Status pelajar (opsional)"
          error={errors.status_pelajar?.message}
        >
          <NativeSelect
            id="register-status-pelajar"
            className="h-11 bg-background text-base"
            {...register('status_pelajar')}
          >
            <NativeSelectOption value="">Tidak diisi</NativeSelectOption>
            <NativeSelectOption value="pelajar">Pelajar</NativeSelectOption>
            <NativeSelectOption value="mahasiswa">Mahasiswa</NativeSelectOption>
            <NativeSelectOption value="lainnya">Lainnya</NativeSelectOption>
          </NativeSelect>
        </FormField>
      </div>

      <Button
        type="submit"
        size="lg"
        disabled={isSubmitting}
        className="mt-1 h-12 w-full text-base font-bold"
      >
        {isSubmitting ? (
          <>
            <LoaderCircle className="animate-spin motion-reduce:animate-none" aria-hidden="true" />
            Memproses…
          </>
        ) : (
          <>
            Buat akun
            <ArrowRight aria-hidden="true" />
          </>
        )}
      </Button>
      <div className="mt-1 flex flex-wrap items-center justify-between gap-2 border-t-2 border-dashed border-border pt-4 text-sm">
        <span className="text-muted-foreground">Sudah punya akun?</span>
        <Link
          to="/login"
          replace
          state={authSwitchState}
          className="group inline-flex items-center gap-1 font-bold text-primary underline decoration-2 underline-offset-4 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          Masuk sekarang
          <ArrowUpRight
            className="size-4 transition-transform duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 motion-reduce:transition-none"
            aria-hidden="true"
          />
        </Link>
      </div>
    </form>
  )
}
