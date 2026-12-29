import { Link } from 'react-router-dom'

import {
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'

export function PublicPagination({
  page,
  totalPages,
  buildHref,
}: {
  page: number
  totalPages: number
  buildHref: (page: number) => string
}) {
  if (totalPages <= 1) {
    return null
  }
  const safePage = Math.min(Math.max(page, 1), totalPages)
  const pages = Array.from({ length: totalPages }, (_, index) => index + 1).filter(
    (value) => value === 1 || value === totalPages || Math.abs(value - safePage) <= 1,
  )

  return (
    <Pagination>
      <PaginationContent className="flex-wrap">
        <PaginationItem>
          {safePage > 1 ? (
            <PaginationPrevious render={<Link to={buildHref(safePage - 1)} />} />
          ) : (
            <PaginationLink
              render={<span />}
              aria-disabled="true"
              className="pointer-events-none opacity-50"
              size="default"
            >
              <span aria-hidden="true">←</span>
              <span>Sebelumnya</span>
            </PaginationLink>
          )}
        </PaginationItem>
        {pages.map((value, index) => {
          const previous = pages[index - 1]
          const showEllipsis = previous !== undefined && value - previous > 1
          return (
            <span key={value} className="contents">
              {showEllipsis ? (
                <PaginationItem>
                  <span className="px-1 text-sm" aria-hidden="true">
                    …
                  </span>
                </PaginationItem>
              ) : null}
              <PaginationItem>
                <PaginationLink
                  render={<Link to={buildHref(value)} />}
                  isActive={value === safePage}
                  size="icon"
                  aria-label={`Halaman ${value}`}
                >
                  {value}
                </PaginationLink>
              </PaginationItem>
            </span>
          )
        })}
        <PaginationItem>
          {safePage < totalPages ? (
            <PaginationNext render={<Link to={buildHref(safePage + 1)} />} />
          ) : (
            <PaginationLink
              render={<span />}
              aria-disabled="true"
              className="pointer-events-none opacity-50"
              size="default"
            >
              <span>Berikutnya</span>
              <span aria-hidden="true">→</span>
            </PaginationLink>
          )}
        </PaginationItem>
      </PaginationContent>
    </Pagination>
  )
}
