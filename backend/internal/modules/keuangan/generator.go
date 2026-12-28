package keuangan

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func periodFor(localNow time.Time, periodeTagihan string) string {
	switch periodeTagihan {
	case "bulanan":
		return fmt.Sprintf("%04d-%02d", localNow.Year(), int(localNow.Month()))
	case "triwulanan":
		quarter := (int(localNow.Month())-1)/3 + 1
		return fmt.Sprintf("%04d-Q%d", localNow.Year(), quarter)
	case "semesteran":
		semester := 1
		if localNow.Month() > 6 {
			semester = 2
		}
		return fmt.Sprintf("%04d-S%d", localNow.Year(), semester)
	case "tahunan":
		return fmt.Sprintf("%04d", localNow.Year())
	default:
		return fmt.Sprintf("%04d-%02d", localNow.Year(), int(localNow.Month()))
	}
}

func dueDate(localNow time.Time, day int, loc *time.Location) time.Time {
	if day < 1 {
		day = 1
	}
	if day > 28 {
		day = 28
	}
	return time.Date(localNow.Year(), localNow.Month(), day, 0, 0, 0, 0, loc)
}

func resolveLocation(loc *time.Location) *time.Location {
	if loc != nil {
		return loc
	}
	loaded, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loaded
}

func GenerateTagihan(ctx context.Context, db *gorm.DB, now time.Time, loc *time.Location) (int64, error) {
	if db == nil {
		return 0, errors.New("keuangan: koneksi database nil")
	}
	location := resolveLocation(loc)
	localNow := now.In(location)
	repo := NewRepository(db)
	asramas, err := repo.ListAsramaAktifBerbayar(ctx)
	if err != nil {
		return 0, err
	}
	var total int64
	for i := range asramas {
		asramaItem := asramas[i]
		penghuniList, err := repo.ListPenghuniAktifByAsrama(ctx, asramaItem.ID)
		if err != nil {
			return 0, err
		}
		if len(penghuniList) == 0 {
			continue
		}
		periode := periodFor(localNow, asramaItem.PeriodeTagihan)
		tempo := dueDate(localNow, asramaItem.TanggalJatuhTempo, location)
		createdAt := now.UTC()
		items := make([]Tagihan, 0, len(penghuniList))
		for j := range penghuniList {
			items = append(items, Tagihan{
				ID: uuid.New(), AsramaID: asramaItem.ID, PenghuniID: penghuniList[j].ID,
				Periode: periode, Nominal: asramaItem.IuranNominal, JatuhTempo: tempo,
				Status: StatusTagihanUnpaid, CreatedAt: createdAt, UpdatedAt: createdAt,
			})
		}
		created, err := repo.CreateTagihanBatch(ctx, nil, items)
		if err != nil {
			return 0, err
		}
		total += created
	}
	return total, nil
}
