import { AuthPageLayout } from '@/features/auth/components/AuthPageLayout'
import { RegisterForm } from '@/features/auth/components/RegisterForm'
import { usePageMeta } from '@/hooks/usePageMeta'

export function RegisterPage() {
  usePageMeta({
    title: 'Daftar Akun — Askep',
    description: 'Buat akun Askep untuk memulai pendaftaran dan mengelola layanan asrama.',
  })

  return (
    <AuthPageLayout
      eyebrow="Akun baru"
      title="Daftar akun"
      description="Lengkapi data dasar. Setelah mendaftar, Anda dapat masuk dan melanjutkan pendaftaran asrama."
    >
      <RegisterForm />
    </AuthPageLayout>
  )
}
