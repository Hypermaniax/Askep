import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { HeroAsramaScene } from './HeroAsramaScene'

afterEach(cleanup)

describe('HeroAsramaScene', () => {
  it('menampilkan ilustrasi 3D asrama dengan nama aksesibel', () => {
    render(<HeroAsramaScene />)

    expect(
      screen.getByRole('img', { name: 'Ilustrasi 3D gedung Asrama Kepulauan Riau' }),
    ).toBeInTheDocument()
  })
})
