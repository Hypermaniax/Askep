import { PixelHeading } from '@/components/ui/pixel-heading'

export function KegiatanPublikPage() {
  return (
    <div className="flex flex-col gap-4">
      <PixelHeading as="h1" size="lg">
        Agenda Kegiatan
      </PixelHeading>
      <p className="max-w-2xl text-muted-foreground">
        Agenda kegiatan mendatang akan tampil di halaman ini.
      </p>
    </div>
  )
}
