import { Link } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { PixelHeading } from '@/components/ui/pixel-heading'

export function NotFoundPage() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-background px-4 text-center">
      <PixelHeading as="h1" size="xl">
        404
      </PixelHeading>
      <p className="text-muted-foreground">Halaman tidak ditemukan.</p>
      <Button asChild>
        <Link to="/">Kembali ke Beranda</Link>
      </Button>
    </div>
  )
}
