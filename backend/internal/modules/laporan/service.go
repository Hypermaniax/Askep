package laporan

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/export"
	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	repo *Repository
	now  func() time.Time
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db:   db,
		repo: NewRepository(db),
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func resolveScope(ac middleware.AsramaContext) (*uuid.UUID, string, error) {
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return nil, "", ErrForbidden
		}
		return nil, LingkupSemuaAsrama, nil
	}
	if ac.AsramaID == nil {
		return nil, "", ErrForbidden
	}
	id := *ac.AsramaID
	return &id, LingkupAsrama, nil
}

func (s *Service) asramaInfo(ctx context.Context, asramaID *uuid.UUID) (*AsramaInfo, error) {
	if asramaID == nil {
		return nil, nil
	}
	item, err := s.repo.FindAsrama(ctx, *asramaID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fmt.Errorf("asrama laporan tidak ditemukan")
	}
	return &AsramaInfo{ID: item.ID, Nama: item.Nama}, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, jenis string, filter Filter) (any, error) {
	jenis = normalizeJenis(jenis)
	if !IsValidJenis(jenis) {
		return nil, ErrNotFound
	}
	report, _, _, err := s.prepare(ctx, ac, jenis, filter)
	return report, err
}

func (s *Service) Export(ctx context.Context, ac middleware.AsramaContext, jenis, format string, filter Filter) (ExportFile, error) {
	jenis = normalizeJenis(jenis)
	if !IsValidJenis(jenis) {
		return ExportFile{}, ErrNotFound
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		return ExportFile{}, &ValidationError{Field: "format", Message: "Format ekspor wajib dipilih."}
	}
	if format != export.FormatXLSX && format != export.FormatCSV && format != export.FormatPDF {
		return ExportFile{}, &ValidationError{Field: "format", Message: "Format harus xlsx, csv, atau pdf."}
	}
	_, document, lingkup, err := s.prepare(ctx, ac, jenis, filter)
	if err != nil {
		return ExportFile{}, err
	}
	data, err := export.Render(format, document)
	if err != nil {
		return ExportFile{}, fmt.Errorf("membuat berkas laporan: %w", err)
	}
	detail := map[string]any{
		"jenis":   jenis,
		"format":  format,
		"lingkup": lingkup,
	}
	event := audit.Event{
		UserID:  &ac.UserID,
		Aksi:    auditAksiExport,
		Entitas: auditEntitasLapor,
		Detail:  detail,
	}
	if ac.AsramaID != nil && !ac.AllAsrama {
		event.AsramaID = ac.AsramaID
		detail["asrama_id"] = ac.AsramaID.String()
	}
	if err := audit.Record(ctx, s.db, event); err != nil {
		return ExportFile{}, fmt.Errorf("mencatat audit ekspor laporan: %w", err)
	}
	contentType := "application/octet-stream"
	switch format {
	case export.FormatXLSX:
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case export.FormatCSV:
		contentType = "text/csv; charset=utf-8"
	case export.FormatPDF:
		contentType = "application/pdf"
	}
	filename := fmt.Sprintf("laporan-%s-%s.%s", jenis, strings.ReplaceAll(lingkup, "_", "-"), format)
	return ExportFile{Nama: filename, ContentType: contentType, Data: data}, nil
}

func (s *Service) prepare(ctx context.Context, ac middleware.AsramaContext, jenis string, filter Filter) (any, export.Document, string, error) {
	switch jenis {
	case JenisPenghuni:
		report, document, err := s.penghuniReport(ctx, ac, filter)
		if err != nil {
			return nil, export.Document{}, "", err
		}
		return report, document, report.Lingkup, nil
	case JenisKeuangan:
		report, document, err := s.keuanganReport(ctx, ac, filter)
		if err != nil {
			return nil, export.Document{}, "", err
		}
		return report, document, report.Lingkup, nil
	case JenisInventaris:
		report, document, err := s.inventarisReport(ctx, ac, filter)
		if err != nil {
			return nil, export.Document{}, "", err
		}
		return report, document, report.Lingkup, nil
	case JenisAbsensi:
		report, document, err := s.absensiReport(ctx, ac, filter)
		if err != nil {
			return nil, export.Document{}, "", err
		}
		return report, document, report.Lingkup, nil
	case JenisTamu:
		report, document, err := s.tamuReport(ctx, ac, filter)
		if err != nil {
			return nil, export.Document{}, "", err
		}
		return report, document, report.Lingkup, nil
	default:
		return nil, export.Document{}, "", ErrNotFound
	}
}

func (s *Service) penghuniReport(ctx context.Context, ac middleware.AsramaContext, filter Filter) (*PenghuniReport, export.Document, error) {
	asramaID, lingkup, err := resolveScope(ac)
	if err != nil {
		return nil, export.Document{}, err
	}
	normalized, periodRange, _, validationErr := normalizeFilter(JenisPenghuni, filter)
	if validationErr != nil {
		return nil, export.Document{}, validationErr
	}
	rangeValue := dateRange{}
	if periodRange != nil {
		rangeValue = *periodRange
	}
	list, err := s.repo.ListPenghuni(ctx, asramaID, normalized.Status, rangeValue)
	if err != nil {
		return nil, export.Document{}, err
	}
	info, err := s.asramaInfo(ctx, asramaID)
	if err != nil {
		return nil, export.Document{}, err
	}
	report := &PenghuniReport{
		Jenis:      JenisPenghuni,
		Lingkup:    lingkup,
		Asrama:     info,
		Filter:     normalized,
		DibuatPada: s.now().UTC(),
		Daftar:     make([]PenghuniRow, 0, len(list)),
	}
	for i := range list {
		item := &list[i]
		row := PenghuniRow{
			UserID:     item.UserID,
			AsramaID:   item.AsramaID,
			KamarID:    item.KamarID,
			Status:     item.Status,
			CheckInAt:  item.CheckInAt,
			CheckOutAt: item.CheckOutAt,
		}
		if item.User != nil {
			row.Nama = item.User.Nama
			row.Email = item.User.Email
			row.NoHP = item.User.NoHP
			row.AsalDaerah = item.User.AsalDaerah
			row.JenisKelamin = item.User.JenisKelamin
			row.StatusPelajar = item.User.StatusPelajar
		}
		if item.Kamar != nil {
			row.KamarKode = item.Kamar.Kode
		}
		if item.Asrama != nil {
			row.AsramaNama = item.Asrama.Nama
		}
		report.Daftar = append(report.Daftar, row)
		report.Ringkasan.Total++
		switch item.Status {
		case warga.StatusPenghuniAktif:
			report.Ringkasan.Aktif++
		case warga.StatusPenghuniMovedOut:
			report.Ringkasan.MovedOut++
		}
	}
	return report, buildPenghuniDocument(report), nil
}

func (s *Service) keuanganReport(ctx context.Context, ac middleware.AsramaContext, filter Filter) (*KeuanganReport, export.Document, error) {
	asramaID, lingkup, err := resolveScope(ac)
	if err != nil {
		return nil, export.Document{}, err
	}
	normalized, _, _, validationErr := normalizeFilter(JenisKeuangan, filter)
	if validationErr != nil {
		return nil, export.Document{}, validationErr
	}
	tagihans, err := s.repo.ListTagihan(ctx, asramaID, normalized.Periode)
	if err != nil {
		return nil, export.Document{}, err
	}
	pembayarans, err := s.repo.ListPembayaran(ctx, asramaID, normalized.Periode)
	if err != nil {
		return nil, export.Document{}, err
	}
	info, err := s.asramaInfo(ctx, asramaID)
	if err != nil {
		return nil, export.Document{}, err
	}
	statusSummary := map[string]*StatusVerifikasi{}
	statusOrder := []string{keuangan.StatusPembayaranPending, keuangan.StatusPembayaranVerified, keuangan.StatusPembayaranRejected}
	ringkasanPayment := make([]StatusVerifikasi, 0, len(statusOrder))
	for _, status := range statusOrder {
		ringkasanPayment = append(ringkasanPayment, StatusVerifikasi{Status: status})
	}
	statusSummary[keuangan.StatusPembayaranPending] = &ringkasanPayment[0]
	statusSummary[keuangan.StatusPembayaranVerified] = &ringkasanPayment[1]
	statusSummary[keuangan.StatusPembayaranRejected] = &ringkasanPayment[2]

	report := &KeuanganReport{
		Jenis:            JenisKeuangan,
		Lingkup:          lingkup,
		Asrama:           info,
		Filter:           normalized,
		DibuatPada:       s.now().UTC(),
		DaftarTagihan:    make([]KeuanganTagihanRow, 0, len(tagihans)),
		DaftarPembayaran: make([]KeuanganPembayaranRow, 0, len(pembayarans)),
	}
	for i := range tagihans {
		item := &tagihans[i]
		row := KeuanganTagihanRow{
			TagihanID:  item.ID,
			AsramaID:   item.AsramaID,
			PenghuniID: item.PenghuniID,
			Periode:    item.Periode,
			Nominal:    item.Nominal,
			JatuhTempo: item.JatuhTempo.Format("2006-01-02"),
			Status:     item.Status,
		}
		if item.Asrama != nil {
			row.AsramaNama = item.Asrama.Nama
		}
		if item.Penghuni != nil {
			if item.Penghuni.User != nil {
				row.NamaPenghuni = item.Penghuni.User.Nama
			}
			if item.Penghuni.Kamar != nil {
				row.KamarKode = item.Penghuni.Kamar.Kode
			}
		}
		report.DaftarTagihan = append(report.DaftarTagihan, row)
		report.Ringkasan.TotalTagihan += item.Nominal
		report.Ringkasan.JumlahTagihan++
		if item.Status == keuangan.StatusTagihanPaid {
			report.Ringkasan.TotalTerbayar += item.Nominal
			report.Ringkasan.JumlahTagihanLunas++
		} else {
			report.Ringkasan.JumlahTagihanBelumLunas++
		}
	}
	report.Ringkasan.TotalBelumLunas = report.Ringkasan.TotalTagihan - report.Ringkasan.TotalTerbayar
	for i := range pembayarans {
		item := &pembayarans[i]
		row := KeuanganPembayaranRow{
			PembayaranID:     item.ID,
			TagihanID:        item.TagihanID,
			Nominal:          item.Nominal,
			Status:           item.Status,
			DibuatPada:       item.CreatedAt,
			DiverifikasiPada: item.VerifiedAt,
		}
		if item.CatatanVerifikasi != nil {
			row.CatatanVerifikasi = *item.CatatanVerifikasi
		}
		if item.Tagihan != nil {
			row.Periode = item.Tagihan.Periode
			row.AsramaID = item.Tagihan.AsramaID
			if item.Tagihan.Asrama != nil {
				row.AsramaNama = item.Tagihan.Asrama.Nama
			}
			if item.Tagihan.Penghuni != nil && item.Tagihan.Penghuni.User != nil {
				row.NamaPenghuni = item.Tagihan.Penghuni.User.Nama
			}
		}
		report.DaftarPembayaran = append(report.DaftarPembayaran, row)
		if entry, ok := statusSummary[item.Status]; ok {
			entry.Jumlah++
			entry.Nominal += item.Nominal
		}
	}
	report.Ringkasan.StatusVerifikasi = ringkasanPayment
	return report, buildKeuanganDocument(report), nil
}

func (s *Service) inventarisReport(ctx context.Context, ac middleware.AsramaContext, filter Filter) (*InventarisReport, export.Document, error) {
	asramaID, lingkup, err := resolveScope(ac)
	if err != nil {
		return nil, export.Document{}, err
	}
	normalized, _, _, validationErr := normalizeFilter(JenisInventaris, filter)
	if validationErr != nil {
		return nil, export.Document{}, validationErr
	}
	list, err := s.repo.ListInventaris(ctx, asramaID, normalized.Kondisi)
	if err != nil {
		return nil, export.Document{}, err
	}
	info, err := s.asramaInfo(ctx, asramaID)
	if err != nil {
		return nil, export.Document{}, err
	}
	report := &InventarisReport{
		Jenis:      JenisInventaris,
		Lingkup:    lingkup,
		Asrama:     info,
		Filter:     normalized,
		DibuatPada: s.now().UTC(),
		Daftar:     make([]InventarisRow, 0, len(list)),
	}
	for i := range list {
		item := &list[i]
		row := InventarisRow{
			ID:       item.ID,
			AsramaID: item.AsramaID,
			KamarID:  item.KamarID,
			Nama:     item.Nama,
			Kategori: item.Kategori,
			Jumlah:   item.Jumlah,
			Kondisi:  item.Kondisi,
			Catatan:  item.Catatan,
			Lokasi:   "Fasilitas Umum",
		}
		if item.Asrama != nil {
			row.AsramaNama = item.Asrama.Nama
		}
		if item.Kamar != nil && item.Kamar.Kode != "" {
			row.KamarKode = item.Kamar.Kode
			row.Lokasi = "Kamar " + item.Kamar.Kode
		}
		report.Daftar = append(report.Daftar, row)
		report.Ringkasan.JumlahBaris++
		report.Ringkasan.TotalItem += int64(item.Jumlah)
		switch item.Kondisi {
		case inventaris.KondisiBaik:
			report.Ringkasan.Baik += int64(item.Jumlah)
		case inventaris.KondisiRusakRingan:
			report.Ringkasan.RusakRingan += int64(item.Jumlah)
		case inventaris.KondisiRusakBerat:
			report.Ringkasan.RusakBerat += int64(item.Jumlah)
		}
	}
	return report, buildInventarisDocument(report), nil
}

func (s *Service) absensiReport(ctx context.Context, ac middleware.AsramaContext, filter Filter) (*AbsensiReport, export.Document, error) {
	asramaID, lingkup, err := resolveScope(ac)
	if err != nil {
		return nil, export.Document{}, err
	}
	normalized, _, kegiatanFilterID, validationErr := normalizeFilter(JenisAbsensi, filter)
	if validationErr != nil {
		return nil, export.Document{}, validationErr
	}
	activities, err := s.repo.ListKegiatan(ctx, asramaID, normalized.TanggalDari, normalized.TanggalSampai, kegiatanFilterID)
	if err != nil {
		return nil, export.Document{}, err
	}
	activityIDs := make([]uuid.UUID, 0, len(activities))
	for i := range activities {
		activityIDs = append(activityIDs, activities[i].ID)
	}
	absensi, err := s.repo.ListAbsensi(ctx, activityIDs)
	if err != nil {
		return nil, export.Document{}, err
	}
	info, err := s.asramaInfo(ctx, asramaID)
	if err != nil {
		return nil, export.Document{}, err
	}
	grouped := make(map[uuid.UUID][]kegiatan.AbsensiKegiatan, len(activities))
	for i := range absensi {
		row := absensi[i]
		grouped[row.KegiatanID] = append(grouped[row.KegiatanID], row)
	}
	report := &AbsensiReport{
		Jenis:       JenisAbsensi,
		Lingkup:     lingkup,
		Asrama:      info,
		Filter:      normalized,
		DibuatPada:  s.now().UTC(),
		Rekap:       make([]AbsensiRekapRow, 0, len(activities)),
		DaftarHadir: make([]AbsensiHadirRow, 0, len(absensi)),
	}
	for i := range activities {
		activity := &activities[i]
		rekap := AbsensiRekapRow{
			KegiatanID:   activity.ID,
			KegiatanNama: activity.Nama,
			AsramaID:     activity.AsramaID,
			Tanggal:      activity.Tanggal.Format("2006-01-02"),
			WaktuMulai:   activity.WaktuMulai,
		}
		if activity.Asrama != nil {
			rekap.AsramaNama = activity.Asrama.Nama
		}
		rows := grouped[activity.ID]
		sort.SliceStable(rows, func(a, b int) bool {
			nameA, nameB := "", ""
			if rows[a].User != nil {
				nameA = strings.ToLower(rows[a].User.Nama)
			}
			if rows[b].User != nil {
				nameB = strings.ToLower(rows[b].User.Nama)
			}
			if nameA == nameB {
				return rows[a].UserID.String() < rows[b].UserID.String()
			}
			return nameA < nameB
		})
		for j := range rows {
			row := &rows[j]
			switch row.Status {
			case kegiatan.StatusHadir:
				rekap.Hadir++
			case kegiatan.StatusIzin:
				rekap.Izin++
			case kegiatan.StatusSakit:
				rekap.Sakit++
			case kegiatan.StatusAlpa:
				rekap.Alpa++
			}
			rekap.Total++
			attendance := AbsensiHadirRow{
				KegiatanID:   activity.ID,
				KegiatanNama: activity.Nama,
				AsramaID:     activity.AsramaID,
				AsramaNama:   rekap.AsramaNama,
				Tanggal:      rekap.Tanggal,
				UserID:       row.UserID,
				Status:       row.Status,
				DicatatAt:    row.DicatatAt,
			}
			if row.User != nil {
				attendance.Nama = row.User.Nama
			}
			report.DaftarHadir = append(report.DaftarHadir, attendance)
		}
		report.Rekap = append(report.Rekap, rekap)
		report.Ringkasan.JumlahKegiatan++
		report.Ringkasan.TotalHadir += rekap.Hadir
		report.Ringkasan.TotalIzin += rekap.Izin
		report.Ringkasan.TotalSakit += rekap.Sakit
		report.Ringkasan.TotalAlpa += rekap.Alpa
		report.Ringkasan.TotalAbsensi += rekap.Total
	}
	return report, buildAbsensiDocument(report), nil
}

func (s *Service) tamuReport(ctx context.Context, ac middleware.AsramaContext, filter Filter) (*TamuReport, export.Document, error) {
	asramaID, lingkup, err := resolveScope(ac)
	if err != nil {
		return nil, export.Document{}, err
	}
	normalized, timestampRange, _, validationErr := normalizeFilter(JenisTamu, filter)
	if validationErr != nil {
		return nil, export.Document{}, validationErr
	}
	rangeValue := dateRange{}
	if timestampRange != nil {
		rangeValue = *timestampRange
	}
	list, err := s.repo.ListTamu(ctx, asramaID, rangeValue)
	if err != nil {
		return nil, export.Document{}, err
	}
	info, err := s.asramaInfo(ctx, asramaID)
	if err != nil {
		return nil, export.Document{}, err
	}
	report := &TamuReport{
		Jenis:      JenisTamu,
		Lingkup:    lingkup,
		Asrama:     info,
		Filter:     normalized,
		DibuatPada: s.now().UTC(),
		Daftar:     make([]TamuRow, 0, len(list)),
	}
	for i := range list {
		item := &list[i]
		row := TamuRow{
			ID:          item.ID,
			AsramaID:    item.AsramaID,
			Nama:        item.Nama,
			NoHP:        item.NoHP,
			Asal:        item.Asal,
			Tujuan:      item.Tujuan,
			WaktuMasuk:  item.WaktuMasuk,
			WaktuKeluar: item.WaktuKeluar,
			Catatan:     item.Catatan,
		}
		if item.Asrama != nil {
			row.AsramaNama = item.Asrama.Nama
		}
		if item.Warga != nil {
			row.WargaDituju = item.Warga.Nama
		}
		report.Daftar = append(report.Daftar, row)
		report.Ringkasan.TotalTamu++
		if item.WaktuKeluar == nil {
			report.Ringkasan.MasihDiDalam++
		} else {
			report.Ringkasan.SudahKeluar++
		}
	}
	return report, buildTamuDocument(report), nil
}
