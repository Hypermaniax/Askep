package impor

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/mail"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"askep/backend/internal/audit"
	"askep/backend/internal/export"
	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	auditEntityWarga      = "penghuni"
	auditEntityInventaris = "inventaris"

	maxNamaLength       = 120
	maxEmailLength      = 160
	maxNoHPLength       = 30
	maxAsalLength       = 100
	maxKategoriLength   = 80
	maxCatatanLength    = 2000
	statusPelajarLain   = "lainnya"
	jenisKelaminLaki    = "L"
	jenisKelaminPeremp  = "P"
	formatTanggalExport = "2006-01-02 15:04"
)

type Access interface {
	AssignWargaRole(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error
}

type Service struct {
	db     *gorm.DB
	repo   *Repository
	access Access
	now    func() time.Time
}

func NewService(db *gorm.DB, access Access) *Service {
	return &Service{db: db, repo: NewRepository(db), access: access, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Template(jenis string) ([]byte, string, error) {
	return renderTemplate(strings.ToLower(strings.TrimSpace(jenis)))
}

type wargaImportRow struct {
	Baris         int
	Nama          string
	Email         string
	NoHP          string
	JenisKelamin  string
	AsalDaerah    string
	StatusPelajar string
	KamarKode     string
	KamarID       *uuid.UUID
}

type inventarisImportRow struct {
	Baris     int
	Nama      string
	Kategori  string
	Jumlah    int
	Kondisi   string
	KamarKode string
	Catatan   string
	KamarID   *uuid.UUID
}

func (s *Service) ImportWarga(ctx context.Context, ac middleware.AsramaContext, filename string, data []byte) (ImportResult, error) {
	asramaID, ok := selectedAsrama(ac)
	if !ok {
		return ImportResult{}, ErrAsramaRequired
	}
	if int64(len(data)) > MaxFileBytes {
		return ImportResult{}, ErrFileTooLarge
	}
	rawRows, err := parseFile(filename, data, wargaColumns)
	if err != nil {
		return ImportResult{}, err
	}

	rows := make([]wargaImportRow, 0, len(rawRows))
	for _, raw := range rawRows {
		rows = append(rows, wargaImportRow{
			Baris:         raw.Baris,
			Nama:          raw.Values["nama"],
			Email:         strings.ToLower(strings.TrimSpace(raw.Values["email"])),
			NoHP:          raw.Values["no_hp"],
			JenisKelamin:  strings.ToUpper(strings.TrimSpace(raw.Values["jenis_kelamin"])),
			AsalDaerah:    raw.Values["asal_daerah"],
			StatusPelajar: strings.ToLower(strings.TrimSpace(raw.Values["status_pelajar"])),
			KamarKode:     raw.Values["kamar_kode"],
		})
	}

	var result ImportResult
	var importErr *ImportError
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		asramaItem, err := s.repo.FindAsrama(ctx, tx, asramaID)
		if err != nil {
			return err
		}
		if asramaItem == nil {
			return ErrNotFound
		}
		if !asramaItem.IsActive {
			return &ValidationError{Field: "asrama", Message: "Asrama tidak aktif."}
		}

		kodeSet := make(map[string]struct{})
		emails := make([]string, 0, len(rows))
		for i := range rows {
			if rows[i].KamarKode != "" {
				kodeSet[rows[i].KamarKode] = struct{}{}
			}
			if rows[i].Email != "" {
				emails = append(emails, rows[i].Email)
			}
		}
		kodes := make([]string, 0, len(kodeSet))
		for kode := range kodeSet {
			kodes = append(kodes, kode)
		}
		sort.Strings(kodes)

		rooms, err := s.repo.LockKamarsByKode(ctx, tx, asramaID, kodes)
		if err != nil {
			return err
		}
		roomByKode := make(map[string]kamar.Kamar, len(rooms))
		roomIDs := make([]uuid.UUID, 0, len(rooms))
		for i := range rooms {
			roomByKode[rooms[i].Kode] = rooms[i]
			roomIDs = append(roomIDs, rooms[i].ID)
		}
		occupancy, err := s.repo.CountActiveByKamar(ctx, tx, roomIDs)
		if err != nil {
			return err
		}
		remaining := make(map[string]int, len(rooms))
		for i := range rooms {
			available := rooms[i].Kapasitas - int(occupancy[rooms[i].ID])
			if available < 0 {
				available = 0
			}
			remaining[rooms[i].Kode] = available
		}
		existingEmails, err := s.repo.FindExistingEmails(ctx, tx, emails)
		if err != nil {
			return err
		}

		expectedJK := expectedJenisKelamin(asramaItem.Jenis)
		seenEmails := make(map[string]struct{}, len(rows))
		rowErrors := make([]RowError, 0)
		addError := func(baris int, field, message string) {
			rowErrors = append(rowErrors, RowError{Baris: baris, Field: field, Message: message})
		}
		for i := range rows {
			row := &rows[i]
			rowInvalid := false

			if row.Nama == "" {
				addError(row.Baris, "nama", "Nama wajib diisi.")
				rowInvalid = true
			} else if utf8.RuneCountInString(row.Nama) > maxNamaLength {
				addError(row.Baris, "nama", fmt.Sprintf("Nama maksimal %d karakter.", maxNamaLength))
				rowInvalid = true
			}
			if row.Email == "" {
				addError(row.Baris, "email", "Email wajib diisi.")
				rowInvalid = true
			} else if !validEmail(row.Email) {
				addError(row.Baris, "email", "Format email tidak valid.")
				rowInvalid = true
			} else if _, duplicate := seenEmails[row.Email]; duplicate {
				addError(row.Baris, "email", "Email duplikat di dalam file.")
				rowInvalid = true
			} else {
				seenEmails[row.Email] = struct{}{}
				if _, exists := existingEmails[row.Email]; exists {
					addError(row.Baris, "email", "Email sudah terdaftar.")
					rowInvalid = true
				}
			}
			if row.NoHP == "" {
				addError(row.Baris, "no_hp", "No HP wajib diisi.")
				rowInvalid = true
			} else if utf8.RuneCountInString(row.NoHP) > maxNoHPLength {
				addError(row.Baris, "no_hp", fmt.Sprintf("No HP maksimal %d karakter.", maxNoHPLength))
				rowInvalid = true
			}
			if row.JenisKelamin == "" {
				addError(row.Baris, "jenis_kelamin", "Jenis kelamin wajib diisi.")
				rowInvalid = true
			} else if row.JenisKelamin != jenisKelaminLaki && row.JenisKelamin != jenisKelaminPeremp {
				addError(row.Baris, "jenis_kelamin", "Jenis kelamin harus L atau P.")
				rowInvalid = true
			} else if expectedJK != "" && row.JenisKelamin != expectedJK {
				addError(row.Baris, "jenis_kelamin", fmt.Sprintf("Jenis kelamin harus %s untuk asrama %s.", expectedJK, asramaItem.Jenis))
				rowInvalid = true
			}
			if row.AsalDaerah == "" {
				addError(row.Baris, "asal_daerah", "Asal daerah wajib diisi.")
				rowInvalid = true
			} else if utf8.RuneCountInString(row.AsalDaerah) > maxAsalLength {
				addError(row.Baris, "asal_daerah", fmt.Sprintf("Asal daerah maksimal %d karakter.", maxAsalLength))
				rowInvalid = true
			}
			if row.StatusPelajar == "" {
				addError(row.Baris, "status_pelajar", "Status pelajar wajib diisi.")
				rowInvalid = true
			} else if row.StatusPelajar != "pelajar" && row.StatusPelajar != "mahasiswa" && row.StatusPelajar != statusPelajarLain {
				addError(row.Baris, "status_pelajar", "Status pelajar harus pelajar, mahasiswa, atau lainnya.")
				rowInvalid = true
			}

			if row.KamarKode != "" {
				room, exists := roomByKode[row.KamarKode]
				switch {
				case !exists || room.AsramaID != asramaID:
					addError(row.Baris, "kamar_kode", fmt.Sprintf("Kamar dengan kode %s tidak ditemukan di asrama ini.", row.KamarKode))
					rowInvalid = true
				case !room.IsActive:
					addError(row.Baris, "kamar_kode", fmt.Sprintf("Kamar %s tidak aktif.", row.KamarKode))
					rowInvalid = true
				case remaining[row.KamarKode] < 1:
					addError(row.Baris, "kamar_kode", fmt.Sprintf("Kamar %s penuh.", row.KamarKode))
					rowInvalid = true
				case !rowInvalid:
					remaining[row.KamarKode]--
					roomID := room.ID
					row.KamarID = &roomID
				}
			}
		}

		if len(rowErrors) > 0 {
			importErr = &ImportError{JumlahBaris: len(rows), Errors: rowErrors}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "warga.import",
				Entitas: auditEntityWarga,
				Detail:  map[string]any{"jenis": JenisWarga, "jumlah_baris": len(rows), "sukses": 0, "gagal": importErr.countFailedRows()},
			})
		}

		passwordHash, err := randomPasswordHash()
		if err != nil {
			return err
		}
		now := s.now()
		for i := range rows {
			row := &rows[i]
			user := auth.User{
				ID: uuid.New(), Nama: row.Nama, Email: row.Email, PasswordHash: passwordHash,
				NoHP: row.NoHP, JenisKelamin: row.JenisKelamin, AsalDaerah: row.AsalDaerah,
				StatusPelajar: row.StatusPelajar, IsActive: true, CreatedAt: now, UpdatedAt: now,
			}
			if err := s.repo.CreateUser(ctx, tx, &user); err != nil {
				return err
			}
			penghuni := warga.Penghuni{
				ID: uuid.New(), AsramaID: asramaID, UserID: user.ID, KamarID: row.KamarID,
				Status: warga.StatusPenghuniAktif, CheckInAt: now, CreatedBy: ac.UserID,
				CreatedAt: now, UpdatedAt: now,
			}
			if err := s.repo.CreatePenghuni(ctx, tx, &penghuni); err != nil {
				return err
			}
			if s.access != nil {
				if err := s.access.AssignWargaRole(ctx, tx, asramaID, user.ID); err != nil {
					return err
				}
			}
		}
		if err := audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "warga.import",
			Entitas: auditEntityWarga,
			Detail:  map[string]any{"jenis": JenisWarga, "jumlah_baris": len(rows), "sukses": len(rows), "gagal": 0},
		}); err != nil {
			return err
		}
		result = ImportResult{Jenis: JenisWarga, JumlahBaris: len(rows), Sukses: len(rows), Gagal: 0, Errors: []RowError{}}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	if importErr != nil {
		return ImportResult{}, importErr
	}
	return result, nil
}

func (s *Service) ImportInventaris(ctx context.Context, ac middleware.AsramaContext, filename string, data []byte) (ImportResult, error) {
	asramaID, ok := selectedAsrama(ac)
	if !ok {
		return ImportResult{}, ErrAsramaRequired
	}
	if int64(len(data)) > MaxFileBytes {
		return ImportResult{}, ErrFileTooLarge
	}
	rawRows, err := parseFile(filename, data, inventarisColumns)
	if err != nil {
		return ImportResult{}, err
	}

	rows := make([]inventarisImportRow, 0, len(rawRows))
	for _, raw := range rawRows {
		jumlah, parseErr := strconv.Atoi(strings.TrimSpace(raw.Values["jumlah"]))
		if parseErr != nil {
			jumlah = 0
		}
		rows = append(rows, inventarisImportRow{
			Baris:     raw.Baris,
			Nama:      raw.Values["nama"],
			Kategori:  raw.Values["kategori"],
			Jumlah:    jumlah,
			Kondisi:   strings.ToLower(strings.TrimSpace(raw.Values["kondisi"])),
			KamarKode: raw.Values["kamar_kode"],
			Catatan:   raw.Values["catatan"],
		})
	}

	var result ImportResult
	var importErr *ImportError
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		asramaItem, err := s.repo.FindAsrama(ctx, tx, asramaID)
		if err != nil {
			return err
		}
		if asramaItem == nil {
			return ErrNotFound
		}
		if !asramaItem.IsActive {
			return &ValidationError{Field: "asrama", Message: "Asrama tidak aktif."}
		}

		roomCache := make(map[string]*kamar.Kamar)
		rowErrors := make([]RowError, 0)
		addError := func(baris int, field, message string) {
			rowErrors = append(rowErrors, RowError{Baris: baris, Field: field, Message: message})
		}
		for i := range rows {
			row := &rows[i]
			if row.Nama == "" {
				addError(row.Baris, "nama", "Nama wajib diisi.")
			} else if utf8.RuneCountInString(row.Nama) > maxNamaLength {
				addError(row.Baris, "nama", fmt.Sprintf("Nama maksimal %d karakter.", maxNamaLength))
			}
			if row.Kategori == "" {
				addError(row.Baris, "kategori", "Kategori wajib diisi.")
			} else if utf8.RuneCountInString(row.Kategori) > maxKategoriLength {
				addError(row.Baris, "kategori", fmt.Sprintf("Kategori maksimal %d karakter.", maxKategoriLength))
			}
			if row.Jumlah < 1 {
				addError(row.Baris, "jumlah", "Jumlah harus bilangan bulat lebih dari 0.")
			}
			if row.Kondisi == "" {
				addError(row.Baris, "kondisi", "Kondisi wajib diisi.")
			} else if !inventaris.IsValidKondisi(row.Kondisi) {
				addError(row.Baris, "kondisi", "Kondisi harus baik, rusak_ringan, atau rusak_berat.")
			}
			if utf8.RuneCountInString(row.Catatan) > maxCatatanLength {
				addError(row.Baris, "catatan", fmt.Sprintf("Catatan maksimal %d karakter.", maxCatatanLength))
			}
			if row.KamarKode != "" {
				room, cached := roomCache[row.KamarKode]
				if !cached {
					found, findErr := s.repo.FindKamarByKode(ctx, tx, asramaID, row.KamarKode)
					if findErr != nil {
						return findErr
					}
					room = found
					roomCache[row.KamarKode] = room
				}
				if room == nil || room.AsramaID != asramaID {
					addError(row.Baris, "kamar_kode", fmt.Sprintf("Kamar dengan kode %s tidak ditemukan di asrama ini.", row.KamarKode))
				} else {
					roomID := room.ID
					row.KamarID = &roomID
				}
			}
		}

		if len(rowErrors) > 0 {
			importErr = &ImportError{JumlahBaris: len(rows), Errors: rowErrors}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "inventaris.import",
				Entitas: auditEntityInventaris,
				Detail:  map[string]any{"jenis": JenisInventaris, "jumlah_baris": len(rows), "sukses": 0, "gagal": importErr.countFailedRows()},
			})
		}

		now := s.now()
		for i := range rows {
			row := &rows[i]
			item := inventaris.Inventaris{
				ID: uuid.New(), AsramaID: asramaID, KamarID: row.KamarID,
				Nama: row.Nama, Kategori: row.Kategori, Jumlah: row.Jumlah,
				Kondisi: row.Kondisi, Catatan: row.Catatan, CreatedAt: now, UpdatedAt: now,
			}
			if err := s.repo.CreateInventaris(ctx, tx, &item); err != nil {
				return err
			}
		}
		if err := audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "inventaris.import",
			Entitas: auditEntityInventaris,
			Detail:  map[string]any{"jenis": JenisInventaris, "jumlah_baris": len(rows), "sukses": len(rows), "gagal": 0},
		}); err != nil {
			return err
		}
		result = ImportResult{Jenis: JenisInventaris, JumlahBaris: len(rows), Sukses: len(rows), Gagal: 0, Errors: []RowError{}}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	if importErr != nil {
		return ImportResult{}, importErr
	}
	return result, nil
}

func (s *Service) ExportWarga(ctx context.Context, ac middleware.AsramaContext, filter ExportWargaFilter) (ExportFile, error) {
	asramaID, ok := selectedAsrama(ac)
	if !ok {
		return ExportFile{}, ErrAsramaRequired
	}
	format := validFormat(filter.Format)
	if format == "" {
		return ExportFile{}, ErrInvalidFormat
	}
	asramaItem, err := s.repo.FindAsrama(ctx, nil, asramaID)
	if err != nil {
		return ExportFile{}, err
	}
	if asramaItem == nil {
		return ExportFile{}, ErrNotFound
	}
	filter.Status = strings.TrimSpace(filter.Status)
	filter.Q = strings.TrimSpace(filter.Q)
	list, err := s.repo.ListExportWarga(ctx, asramaID, filter)
	if err != nil {
		return ExportFile{}, err
	}
	rows := make([][]any, 0, len(list))
	for i := range list {
		item := &list[i]
		user := item.User
		if user == nil {
			user = &auth.User{}
		}
		kamarKode := ""
		if item.Kamar != nil {
			kamarKode = item.Kamar.Kode
		}
		rows = append(rows, []any{
			user.Nama, user.Email, user.NoHP, user.JenisKelamin, user.AsalDaerah, user.StatusPelajar,
			kamarKode, item.Status, formatTimestamp(item.CheckInAt), formatTimestampPtr(item.CheckOutAt),
		})
	}
	subjudul := []string{"Asrama: " + asramaItem.Nama}
	if summary := wargaFilterSummary(filter); summary != "" {
		subjudul = append(subjudul, "Filter: "+summary)
	}
	doc := export.Document{
		Judul:     "Data Warga",
		Subjudul:  subjudul,
		Ringkasan: []export.Ringkasan{{Label: "Jumlah baris", Nilai: strconv.Itoa(len(rows))}},
		Tabel: []export.Tabel{{
			Nama:  "Data Warga",
			Kolom: []string{"Nama", "Email", "No HP", "Jenis Kelamin", "Asal Daerah", "Status Pelajar", "Kamar", "Status", "Check-in", "Check-out"},
			Baris: rows,
		}},
	}
	data, err := export.Render(format, doc)
	if err != nil {
		return ExportFile{}, err
	}
	if err := audit.Record(ctx, s.db, audit.Event{
		AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "warga.export",
		Entitas: auditEntityWarga,
		Detail:  map[string]any{"format": format, "jumlah_baris": len(rows), "sukses": len(rows), "gagal": 0},
	}); err != nil {
		return ExportFile{}, err
	}
	return ExportFile{
		Data:        data,
		Filename:    fmt.Sprintf("data-warga-%s.%s", s.now().Format("20060102"), format),
		ContentType: contentType(format),
		JumlahBaris: len(rows),
	}, nil
}

func (s *Service) ExportInventaris(ctx context.Context, ac middleware.AsramaContext, filter ExportInventarisFilter) (ExportFile, error) {
	asramaID, ok := selectedAsrama(ac)
	if !ok {
		return ExportFile{}, ErrAsramaRequired
	}
	format := validFormat(filter.Format)
	if format == "" {
		return ExportFile{}, ErrInvalidFormat
	}
	asramaItem, err := s.repo.FindAsrama(ctx, nil, asramaID)
	if err != nil {
		return ExportFile{}, err
	}
	if asramaItem == nil {
		return ExportFile{}, ErrNotFound
	}
	filter.Lokasi = strings.ToLower(strings.TrimSpace(filter.Lokasi))
	filter.Kategori = strings.TrimSpace(filter.Kategori)
	filter.Kondisi = strings.TrimSpace(filter.Kondisi)
	filter.Q = strings.TrimSpace(filter.Q)
	filter.Sort = strings.TrimSpace(filter.Sort)
	list, err := s.repo.ListExportInventaris(ctx, asramaID, filter)
	if err != nil {
		return ExportFile{}, err
	}
	rows := make([][]any, 0, len(list))
	for i := range list {
		item := &list[i]
		lokasi := "Fasilitas Umum"
		if item.Kamar != nil {
			lokasi = item.Kamar.Kode
		}
		rows = append(rows, []any{item.Nama, item.Kategori, item.Jumlah, item.Kondisi, lokasi, item.Catatan})
	}
	subjudul := []string{"Asrama: " + asramaItem.Nama}
	if summary := inventarisFilterSummary(filter); summary != "" {
		subjudul = append(subjudul, "Filter: "+summary)
	}
	doc := export.Document{
		Judul:     "Data Inventaris & Fasilitas",
		Subjudul:  subjudul,
		Ringkasan: []export.Ringkasan{{Label: "Jumlah baris", Nilai: strconv.Itoa(len(rows))}},
		Tabel: []export.Tabel{{
			Nama:  "Data Inventaris",
			Kolom: []string{"Nama", "Kategori", "Jumlah", "Kondisi", "Kamar/Fasilitas", "Catatan"},
			Baris: rows,
		}},
	}
	data, err := export.Render(format, doc)
	if err != nil {
		return ExportFile{}, err
	}
	if err := audit.Record(ctx, s.db, audit.Event{
		AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "inventaris.export",
		Entitas: auditEntityInventaris,
		Detail:  map[string]any{"format": format, "jumlah_baris": len(rows), "sukses": len(rows), "gagal": 0},
	}); err != nil {
		return ExportFile{}, err
	}
	return ExportFile{
		Data:        data,
		Filename:    fmt.Sprintf("data-inventaris-%s.%s", s.now().Format("20060102"), format),
		ContentType: contentType(format),
		JumlahBaris: len(rows),
	}, nil
}

func selectedAsrama(ac middleware.AsramaContext) (uuid.UUID, bool) {
	if ac.AllAsrama || ac.AsramaID == nil || ac.UserID == uuid.Nil {
		return uuid.Nil, false
	}
	return *ac.AsramaID, true
}

func expectedJenisKelamin(jenisAsrama string) string {
	switch jenisAsrama {
	case asrama.JenisPutra:
		return jenisKelaminLaki
	case asrama.JenisPutri:
		return jenisKelaminPeremp
	default:
		return ""
	}
}

func validEmail(email string) bool {
	if email == "" || len(email) > maxEmailLength || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	address, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return strings.EqualFold(address.Address, email)
}

func randomPasswordHash() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("membuat password acak: %w", err)
	}
	hash, err := auth.HashPassword(base64.RawURLEncoding.EncodeToString(buffer))
	if err != nil {
		return "", fmt.Errorf("hash password acak: %w", err)
	}
	return hash, nil
}

func formatTimestamp(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.In(time.FixedZone("WIB", 7*60*60)).Format(formatTanggalExport)
}

func formatTimestampPtr(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return formatTimestamp(*value)
}

func wargaFilterSummary(filter ExportWargaFilter) string {
	parts := make([]string, 0, 2)
	if filter.Status != "" {
		parts = append(parts, "status="+filter.Status)
	}
	if filter.KamarID != nil {
		parts = append(parts, "kamar_id="+filter.KamarID.String())
	}
	if filter.Q != "" {
		parts = append(parts, "pencarian diterapkan")
	}
	return strings.Join(parts, "; ")
}

func inventarisFilterSummary(filter ExportInventarisFilter) string {
	parts := make([]string, 0, 6)
	if filter.Lokasi != "" {
		parts = append(parts, "lokasi="+filter.Lokasi)
	}
	if filter.KamarID != nil {
		parts = append(parts, "kamar_id="+filter.KamarID.String())
	}
	if filter.Kategori != "" {
		parts = append(parts, "kategori="+filter.Kategori)
	}
	if filter.Kondisi != "" {
		parts = append(parts, "kondisi="+filter.Kondisi)
	}
	if filter.Q != "" {
		parts = append(parts, "pencarian diterapkan")
	}
	if filter.Sort != "" {
		parts = append(parts, "urutan="+filter.Sort)
	}
	return strings.Join(parts, "; ")
}

func contentType(format string) string {
	if format == FormatCSV {
		return contentTypeCSV
	}
	return contentTypeXLSX
}
