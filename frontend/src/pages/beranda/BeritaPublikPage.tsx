import { PixelHeading } from '@/components/ui/pixel-heading'

export function BeritaPublikPage() {
  return (
    <div className="flex flex-col gap-4">
      <PixelHeading as="h1" size="lg">
        Berita
      </PixelHeading>
      <p className="max-w-2xl text-muted-foreground">
        Daftar berita publik akan tampil di halaman ini.
      </p>
    </div>
  )
}
