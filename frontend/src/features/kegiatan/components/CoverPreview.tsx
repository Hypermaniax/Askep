import { FileText } from 'lucide-react'
import { useEffect, useMemo } from 'react'

type CoverPreviewProps = {
  blob: Blob
  alt: string
  caption?: string
}

export function CoverPreview({ blob, alt, caption }: CoverPreviewProps) {
  const url = useMemo(() => URL.createObjectURL(blob), [blob])

  useEffect(() => {
    return () => URL.revokeObjectURL(url)
  }, [url])

  if (blob.type.startsWith('image/')) {
    return (
      <figure className="flex max-w-sm flex-col gap-1.5">
        <img
          src={url}
          alt={alt}
          className="max-h-56 w-auto rounded-base border-2 border-border object-contain"
        />
        {caption ? (
          <figcaption className="text-xs text-muted-foreground">{caption}</figcaption>
        ) : null}
      </figure>
    )
  }

  return (
    <div className="flex max-w-sm items-center gap-3 rounded-base border-2 border-border bg-background p-3">
      <FileText aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
      <div className="min-w-0">
        <p className="text-sm font-medium">{caption || 'Cover PDF tersimpan'}</p>
        <p className="text-xs text-muted-foreground">Pratinjau gambar tidak tersedia untuk PDF.</p>
      </div>
    </div>
  )
}
