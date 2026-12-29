import { useEffect } from 'react'

type PageMeta = {
  title: string
  description?: string
}

export function usePageMeta({ title, description }: PageMeta) {
  useEffect(() => {
    const previousTitle = document.title
    document.title = title

    let meta = document.head.querySelector<HTMLMetaElement>('meta[name="description"]')
    const created = !meta
    const previousDescription = meta?.getAttribute('content') ?? null
    if (!meta) {
      meta = document.createElement('meta')
      meta.setAttribute('name', 'description')
      document.head.appendChild(meta)
    }
    if (description !== undefined) {
      meta.setAttribute('content', description)
    }

    return () => {
      document.title = previousTitle
      if (!meta) {
        return
      }
      if (created) {
        meta.remove()
        return
      }
      if (previousDescription !== null) {
        meta.setAttribute('content', previousDescription)
      }
    }
  }, [title, description])
}
