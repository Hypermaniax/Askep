import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { WhyAsramaSection } from './WhyAsramaSection'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('WhyAsramaSection', () => {
  it('menampilkan empat alasan dan langsung terlihat tanpa IntersectionObserver', () => {
    vi.stubGlobal('IntersectionObserver', undefined)

    const { container } = render(<WhyAsramaSection />)

    expect(screen.getAllByRole('heading', { level: 3 })).toHaveLength(4)
    expect(screen.getByText('Informasi asrama terbuka')).toBeInTheDocument()
    expect(screen.getByText('Pendaftaran lebih terarah')).toBeInTheDocument()
    expect(screen.getByText('Kegiatan mudah dipantau')).toBeInTheDocument()
    expect(screen.getByText('Data tiap asrama terjaga')).toBeInTheDocument()
    expect(screen.getByText('Berita terbaru')).toBeInTheDocument()
    expect(screen.getByText('Agenda terbuka')).toBeInTheDocument()
    expect(screen.getByText('Tanpa login')).toBeInTheDocument()
    expect(container.querySelectorAll('[data-revealed="true"]')).toHaveLength(4)
  })

  it('mengungkap semua tile sekali saat grid masuk viewport', () => {
    let observerCallback: IntersectionObserverCallback | undefined
    const disconnect = vi.fn()

    class MockIntersectionObserver implements IntersectionObserver {
      readonly root = null
      readonly rootMargin = ''
      readonly scrollMargin = ''
      readonly thresholds = [0.15]

      constructor(callback: IntersectionObserverCallback) {
        observerCallback = callback
      }

      observe = vi.fn()
      unobserve = vi.fn()
      disconnect = disconnect
      takeRecords = () => []
    }

    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)

    const { container } = render(<WhyAsramaSection />)
    expect(container.querySelectorAll('[data-revealed="false"]')).toHaveLength(4)

    act(() => {
      observerCallback?.(
        [{ isIntersecting: true } as IntersectionObserverEntry],
        {} as IntersectionObserver,
      )
    })

    expect(container.querySelectorAll('[data-revealed="true"]')).toHaveLength(4)
    expect(disconnect).toHaveBeenCalled()
  })
})
