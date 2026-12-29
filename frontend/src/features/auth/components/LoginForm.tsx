import { useState } from 'react'

import {
  ArrowRight,
  ArrowUpRight,
  CheckCircle2,
  KeyRound,
  LoaderCircle,
  TriangleAlert,
} from 'lucide-react'

import { Link, useLocation, useNavigate } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

import { useLoginForm } from '../hooks/useLoginForm'
import { consumePasswordChangedNotice } from '../notices'
import { FormField } from './FormField'
import { PasswordInput } from './PasswordInput'

type LoginLocationState = {
  from?: string
  registeredEmail?: string
  passwordChanged?: boolean
  backgroundLocation?: unknown
}

function safeRedirect(value: unknown): string {
  if (typeof value === 'string' && value.startsWith('/') && !value.startsWith('/login')) {
    return value
  }
  return '/dashboard'
}

export function LoginForm() {
  const navigate = useNavigate()
  const location = useLocation()
  const state = (location.state as LoginLocationState | null) ?? null
  const authSwitchState = state?.backgroundLocation
    ? { backgroundLocation: state.backgroundLocation }
    : undefined
  const [showPasswordChanged] = useState(() => {
    const noticed = consumePasswordChangedNotice()
    return Boolean(state?.passwordChanged) || noticed
  })

  const { form, submit, isSubmitting, errorMessage } = useLoginForm({
    initialEmail: state?.registeredEmail ?? '',
    onSuccess: () => {
      navigate(showPasswordChanged ? '/dashboard' : safeRedirect(state?.from), { replace: true })
    },
  })
  const {
    register,
    formState: { errors },
  } = form

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-4">
      {state?.registeredEmail ? (
        <Alert className="bg-accent">
          <CheckCircle2 aria-hidden="true" />
          <AlertTitle>Akun berhasil dibuat</AlertTitle>
          <AlertDescription>
            Silakan masuk dengan email <strong>{state.registeredEmail}</strong>.
          </AlertDescription>
        </Alert>
      ) : null}
      {showPasswordChanged ? (
        <Alert className="bg-accent">
          <KeyRound aria-hidden="true" />
          <AlertTitle>Password berhasil diubah</AlertTitle>
          <AlertDescription>Silakan masuk kembali dengan password baru Anda.</AlertDescription>
        </Alert>
      ) : null}
      {errorMessage ? (
        <Alert variant="destructive">
          <TriangleAlert aria-hidden="true" />
          <AlertTitle>Gagal masuk</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}

      <FormField id="login-email" label="Email" error={errors.email?.message}>
        <Input
          id="login-email"
          type="email"
          autoComplete="email"
          placeholder="nama@contoh.com"
          className="h-11 bg-background text-base"
          aria-invalid={Boolean(errors.email)}
          aria-describedby={errors.email ? 'login-email-error' : undefined}
          {...register('email')}
        />
      </FormField>
      <FormField id="login-password" label="Password" error={errors.password?.message}>
        <PasswordInput
          id="login-password"
          autoComplete="current-password"
          aria-invalid={Boolean(errors.password)}
          aria-describedby={errors.password ? 'login-password-error' : undefined}
          {...register('password')}
        />
      </FormField>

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
            Masuk
            <ArrowRight aria-hidden="true" />
          </>
        )}
      </Button>
      <div className="mt-1 flex flex-wrap items-center justify-between gap-2 border-t-2 border-dashed border-border pt-4 text-sm">
        <span className="text-muted-foreground">Belum punya akun?</span>
        <Link
          to="/register"
          replace
          state={authSwitchState}
          className="group inline-flex items-center gap-1 font-bold text-primary underline decoration-2 underline-offset-4 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          Daftar sekarang
          <ArrowUpRight
            className="size-4 transition-transform duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 motion-reduce:transition-none"
            aria-hidden="true"
          />
        </Link>
      </div>
    </form>
  )
}
