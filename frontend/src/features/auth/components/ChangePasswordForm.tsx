import { useNavigate } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'

import { useChangePasswordForm } from '../hooks/useChangePasswordForm'
import { markPasswordChanged } from '../notices'
import { FormField } from './FormField'
import { PasswordInput } from './PasswordInput'

export function ChangePasswordForm() {
  const navigate = useNavigate()
  const { form, submit, isSubmitting, errorMessage } = useChangePasswordForm({
    onSuccess: () => {
      markPasswordChanged()
      navigate('/login', { replace: true, state: { passwordChanged: true } })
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
          <AlertTitle>Gagal mengubah password</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}

      <FormField
        id="current-password"
        label="Password saat ini"
        error={errors.current_password?.message}
      >
        <PasswordInput
          id="current-password"
          autoComplete="current-password"
          aria-invalid={Boolean(errors.current_password)}
          aria-describedby={errors.current_password ? 'current-password-error' : undefined}
          {...register('current_password')}
        />
      </FormField>
      <FormField
        id="new-password"
        label="Password baru"
        hint="Minimal 8 karakter dan berbeda dari password saat ini."
        error={errors.new_password?.message}
      >
        <PasswordInput
          id="new-password"
          autoComplete="new-password"
          aria-invalid={Boolean(errors.new_password)}
          aria-describedby={errors.new_password ? 'new-password-error' : 'new-password-hint'}
          {...register('new_password')}
        />
      </FormField>
      <FormField
        id="confirm-password"
        label="Konfirmasi password baru"
        error={errors.confirm_password?.message}
      >
        <PasswordInput
          id="confirm-password"
          autoComplete="new-password"
          aria-invalid={Boolean(errors.confirm_password)}
          aria-describedby={errors.confirm_password ? 'confirm-password-error' : undefined}
          {...register('confirm_password')}
        />
      </FormField>

      <Button type="submit" size="lg" disabled={isSubmitting} className="w-fit">
        {isSubmitting ? 'Menyimpan…' : 'Ubah password'}
      </Button>
    </form>
  )
}
