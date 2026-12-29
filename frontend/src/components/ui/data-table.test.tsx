import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { describe, expect, it } from 'vitest'

import { DataTable, type DataTableColumn } from './data-table'

type Item = {
  id: string
  nama: string
}

const items: Item[] = Array.from({ length: 12 }, (_, index) => ({
  id: String(index + 1),
  nama: `Item ${index + 1}`,
}))

const columns: DataTableColumn<Item>[] = [
  { accessorKey: 'nama', header: 'Nama' },
  { accessorKey: 'id', header: 'ID' },
]

function LocationProbe() {
  const location = useLocation()
  return <p data-testid="lokasi">{`${location.pathname}${location.search}`}</p>
}

function renderTable() {
  return render(
    <MemoryRouter initialEntries={['/daftar']}>
      <DataTable
        data={items}
        columns={columns}
        getRowId={(item) => item.id}
        filterText={(item) => item.nama}
        searchLabel="Cari item"
        searchPlaceholder="Cari item…"
        emptyTitle="Belum ada item"
        pageSize={10}
      />
      <LocationProbe />
    </MemoryRouter>,
  )
}

describe('DataTable', () => {
  it('menampilkan pagination, menyimpan halaman dan pencarian di URL', async () => {
    const user = userEvent.setup()
    renderTable()

    expect(screen.getByText('Menampilkan 1–10 dari 12 data')).toBeInTheDocument()
    expect(screen.getByText('Item 1')).toBeInTheDocument()
    expect(screen.queryByText('Item 11')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Berikutnya' }))

    expect(await screen.findByText('Item 11')).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 11–12 dari 12 data')).toBeInTheDocument()
    expect(screen.getByTestId('lokasi')).toHaveTextContent('/daftar?page=2')

    await user.type(screen.getByRole('searchbox', { name: 'Cari item' }), 'Item 12')

    expect(await screen.findByText('Item 12')).toBeInTheDocument()
    expect(screen.queryByText('Item 1')).not.toBeInTheDocument()
    expect(screen.getByTestId('lokasi')).toHaveTextContent('/daftar?q=Item+12')
  })
})
