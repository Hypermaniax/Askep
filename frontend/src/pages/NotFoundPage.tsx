import { ButtonLink } from '@/components/ui/button-link'
import { PixelHeading } from '@/components/ui/pixel-heading'

export function NotFoundPage() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-background px-4 text-center">
      <PixelHeading as="h1" size="xl">
        404
      </PixelHeading>
      <p className="text-muted-foreground">Halaman tidak ditemukan.</p>
      <ButtonLink to="/">Kembali ke Beranda</ButtonLink>
    </div>
  )
}
