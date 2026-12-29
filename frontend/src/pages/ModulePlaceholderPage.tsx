import { Construction } from 'lucide-react'

import { ButtonLink } from '@/components/ui/button-link'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { usePageMeta } from '@/hooks/usePageMeta'

type ModulePlaceholderPageProps = {
  title: string
  description?: string
}

export function ModulePlaceholderPage({ title, description }: ModulePlaceholderPageProps) {
  usePageMeta({
    title: `${title} — Askep`,
    description: `Modul ${title} Askep belum tersedia.`,
  })

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">Modul</p>
        <PixelHeading as="h1" size="lg">
          {title}
        </PixelHeading>
      </header>
      <Empty className="min-h-72">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Construction aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle>Halaman belum tersedia</EmptyTitle>
          <EmptyDescription>
            {description ??
              `Route untuk menu ${title} sudah terhubung, tetapi isi modulnya belum diimplementasikan.`}
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <ButtonLink to="/dashboard" variant="neutral" size="sm">
            Kembali ke Dashboard
          </ButtonLink>
        </EmptyContent>
      </Empty>
    </div>
  )
}
