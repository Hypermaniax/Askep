import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { PixelHeading } from './pixel-heading'

describe('PixelHeading', () => {
  it('merender heading dengan font display dan teks kapital', () => {
    render(
      <PixelHeading as="h1" size="xl">
        ASKEP
      </PixelHeading>,
    )

    const heading = screen.getByRole('heading', { level: 1, name: 'ASKEP' })
    expect(heading).toHaveClass('font-display')
    expect(heading).toHaveClass('uppercase')
  })
})
