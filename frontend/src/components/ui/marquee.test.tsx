import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import Marquee from './marquee'

afterEach(cleanup)

describe('Marquee', () => {
  it('menampilkan label berulang tanpa tombol jeda', () => {
    render(<Marquee items={['BERITA', 'KEGIATAN']} />)

    const track = screen.getByTestId('marquee-track')
    expect(track).toHaveTextContent('BERITA')
    expect(track).toHaveTextContent('KEGIATAN')
    expect(track.querySelectorAll('.marquee-sequence')).toHaveLength(8)
    expect(screen.queryByRole('button', { name: /teks berjalan/ })).not.toBeInTheDocument()
  })
})
