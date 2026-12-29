import { Link } from 'react-router-dom'

import { ButtonLink } from '@/components/ui/button-link'
import { ProfileForm } from '@/features/auth/components/ProfileForm'
import { usePageMeta } from '@/hooks/usePageMeta'
import { useAuth } from '@/lib/auth-context'

export function ProfilePage() {
  usePageMeta({
    title: 'Profil — Askep',
    description: 'Kelola data profil akun Askep Anda.',
  })

  const { user, isSuperAdmin, activeAsrama, asramas } = useAuth()
  if (!user) return null

  const roleLabel = isSuperAdmin ? 'Super Admin' : (activeAsrama?.role_nama ?? 'Calon Warga')

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-5">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="font-display text-xs tracking-[0.18em] text-primary uppercase">
            Akun / Profil
          </p>
          <h1 className="mt-3 font-display text-3xl leading-[1.08] uppercase sm:text-4xl">
            Profil dasar
          </h1>
        </div>
        <ButtonLink variant="neutral" size="sm" to="/profile/password">
          Ubah password
        </ButtonLink>
      </div>

      <div className="grid gap-5 lg:grid-cols-[0.72fr_1.28fr]">
        <aside className="flex flex-col gap-4 border-2 border-border bg-primary p-5 text-primary-foreground shadow-shadow sm:p-6">
          <div
            className="hero-grid flex size-16 items-center justify-center border-2 border-border bg-secondary font-display text-2xl text-secondary-foreground shadow-hard-sm"
            aria-hidden="true"
          >
            {user.nama.slice(0, 2).toUpperCase()}
          </div>
          <div>
            <p className="font-display text-xs tracking-[0.16em] text-secondary uppercase">
              {roleLabel}
            </p>
            <p className="mt-2 text-xl leading-tight font-bold">{user.nama}</p>
            <p className="mt-1 text-sm break-all text-primary-foreground/80">{user.email}</p>
          </div>
          <dl className="flex flex-col gap-2 border-t-2 border-primary-foreground/25 pt-4 text-sm">
            <div className="flex items-center justify-between gap-3">
              <dt className="text-primary-foreground/75">Asrama aktif</dt>
              <dd className="text-right font-medium">
                {isSuperAdmin && !activeAsrama ? 'Semua Asrama' : (activeAsrama?.nama ?? '—')}
              </dd>
            </div>
            <div className="flex items-center justify-between gap-3">
              <dt className="text-primary-foreground/75">Asrama tersedia</dt>
              <dd className="font-medium">{asramas.length}</dd>
            </div>
          </dl>
          <p className="mt-auto text-xs leading-relaxed text-primary-foreground/75">
            Perubahan password akan mengakhiri semua sesi dan meminta Anda masuk kembali.
          </p>
        </aside>

        <section
          aria-labelledby="profile-form-heading"
          className="border-2 border-border bg-card p-5 shadow-shadow sm:p-6"
        >
          <div className="mb-5 flex items-center gap-3">
            <h2
              id="profile-form-heading"
              className="font-display text-xs tracking-[0.16em] text-primary uppercase"
            >
              Data diri
            </h2>
            <span className="h-0.5 flex-1 bg-border" aria-hidden="true" />
          </div>
          <ProfileForm user={user} />
          <p className="mt-4 text-xs text-muted-foreground">
            Email <strong>{user.email}</strong> tidak dapat diubah dari halaman ini. Kembali ke{' '}
            <Link
              to="/dashboard"
              className="font-semibold text-primary underline underline-offset-4"
            >
              dashboard
            </Link>
            .
          </p>
        </section>
      </div>
    </div>
  )
}
