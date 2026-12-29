import { Link } from 'react-router-dom'

import { ChangePasswordForm } from '@/features/auth/components/ChangePasswordForm'
import { usePageMeta } from '@/hooks/usePageMeta'

export function ChangePasswordPage() {
  usePageMeta({
    title: 'Ubah Password — Askep',
    description: 'Ubah password akun Askep Anda.',
  })

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-5">
      <div>
        <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
          Akun / Keamanan
        </p>
        <h1 className="mt-3 font-display text-3xl leading-[1.08] uppercase sm:text-4xl">
          Ubah password
        </h1>
        <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
          Gunakan password yang kuat dan tidak sama dengan password sebelumnya.
        </p>
      </div>
      <section className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6">
        <ChangePasswordForm />
        <p className="mt-4 text-xs text-muted-foreground">
          <Link
            to="/profile"
            className="font-semibold text-primary underline underline-offset-4 hover:text-foreground"
          >
            ← Kembali ke profil
          </Link>
        </p>
      </section>
    </div>
  )
}
