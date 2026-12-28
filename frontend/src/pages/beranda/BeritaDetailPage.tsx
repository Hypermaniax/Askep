import { PixelHeading } from '@/components/ui/pixel-heading'

export function BeritaDetailPage() {
  return (
    <div className="flex flex-col gap-4">
      <PixelHeading as="h1" size="lg">
        Detail Berita
      </PixelHeading>
      <p className="max-w-2xl text-muted-foreground">
        Konten berita publik akan tampil di halaman ini.
      </p>
    </div>
  )
}
