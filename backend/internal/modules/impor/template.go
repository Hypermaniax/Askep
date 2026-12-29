package impor

import "askep/backend/internal/export"

var (
	wargaColumns = []string{
		"nama",
		"email",
		"no_hp",
		"jenis_kelamin",
		"asal_daerah",
		"status_pelajar",
		"kamar_kode",
	}

	inventarisColumns = []string{
		"nama",
		"kategori",
		"jumlah",
		"kondisi",
		"kamar_kode",
		"catatan",
	}
)

func renderTemplate(jenis string) ([]byte, string, error) {
	switch jenis {
	case JenisWarga:
		data, err := export.RenderTemplate(export.Template{
			Sheet:  "Data",
			Kolom:  wargaColumns,
			Contoh: []any{"Budi Santoso", "budi@example.com", "081234567890", "L", "Batam", "mahasiswa", "A1"},
			Petunjuk: []string{
				"Isi data mulai baris 2 pada sheet Data. Jangan mengubah nama kolom.",
				"Kolom wajib: nama, email, no_hp, jenis_kelamin, asal_daerah, status_pelajar. kamar_kode opsional; kosongkan jika belum menempati kamar.",
				"jenis_kelamin: L atau P (harus sesuai jenis asrama). status_pelajar: pelajar, mahasiswa, atau lainnya.",
				"kamar_kode harus kode kamar aktif di asrama yang dipilih. Baris contoh ada di sheet Contoh dan tidak ikut diimpor.",
				"Maksimal 5 MB dan 2000 baris data. Format file .xlsx atau .csv.",
			},
		})
		if err != nil {
			return nil, "", err
		}
		return data, "template-impor-warga.xlsx", nil
	case JenisInventaris:
		data, err := export.RenderTemplate(export.Template{
			Sheet:  "Data",
			Kolom:  inventarisColumns,
			Contoh: []any{"Kasur", "Furniture", 2, "baik", "A1", "Kondisi baik"},
			Petunjuk: []string{
				"Isi data mulai baris 2 pada sheet Data. Jangan mengubah nama kolom.",
				"Kolom wajib: nama, kategori, jumlah, kondisi. kamar_kode dan catatan opsional; kosongkan kamar_kode untuk fasilitas umum.",
				"jumlah harus bilangan bulat lebih dari 0. kondisi: baik, rusak_ringan, atau rusak_berat.",
				"kamar_kode harus kode kamar milik asrama yang dipilih. Baris contoh ada di sheet Contoh dan tidak ikut diimpor.",
				"Maksimal 5 MB dan 2000 baris data. Format file .xlsx atau .csv.",
			},
		})
		if err != nil {
			return nil, "", err
		}
		return data, "template-impor-inventaris.xlsx", nil
	default:
		return nil, "", ErrInvalidJenis
	}
}
