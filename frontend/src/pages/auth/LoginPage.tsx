import { AuthPageLayout } from '@/features/auth/components/AuthPageLayout'
import { LoginForm } from '@/features/auth/components/LoginForm'
import { usePageMeta } from '@/hooks/usePageMeta'

export function LoginPage() {
  usePageMeta({
    title: 'Masuk — Askep',
    description: 'Masuk ke portal Askep untuk mengelola informasi dan layanan asrama.',
  })

  return (
    <AuthPageLayout
      eyebrow="Selamat datang kembali"
      title="Masuk ke Askep"
      description="Gunakan email dan password akun Anda untuk melanjutkan."
    >
      <LoginForm />
    </AuthPageLayout>
  )
}
