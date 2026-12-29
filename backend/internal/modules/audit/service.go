package audit

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	auditlog "askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var jakartaLocation = loadJakartaLocation()

func loadJakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}

type Service struct {
	repo *Repository
}

func NewService(db *gorm.DB) *Service {
	return &Service{repo: NewRepository(db)}
}

type normalizedFilter struct {
	query    listQuery
	page     int
	pageSize int
}

func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = defaultPage
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize
}

func normalizeFilter(ac middleware.AsramaContext, filter Filter) (normalizedFilter, error) {
	page, pageSize := normalizePage(filter.Page, filter.PageSize)
	aksi := strings.TrimSpace(filter.Aksi)
	entitas := strings.TrimSpace(filter.Entitas)
	if utf8.RuneCountInString(aksi) > maxAksiLength {
		return normalizedFilter{}, &ValidationError{Field: "aksi", Message: "Filter aksi maksimal 80 karakter."}
	}
	if utf8.RuneCountInString(entitas) > maxEntitasLength {
		return normalizedFilter{}, &ValidationError{Field: "entitas", Message: "Filter entitas maksimal 60 karakter."}
	}

	var from, to *time.Time
	fromRaw := strings.TrimSpace(filter.From)
	toRaw := strings.TrimSpace(filter.To)
	if fromRaw != "" {
		parsed, err := time.ParseInLocation(dateLayout, fromRaw, jakartaLocation)
		if err != nil {
			return normalizedFilter{}, &ValidationError{Field: "from", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.UTC()
		from = &utc
	}
	if toRaw != "" {
		parsed, err := time.ParseInLocation(dateLayout, toRaw, jakartaLocation)
		if err != nil {
			return normalizedFilter{}, &ValidationError{Field: "to", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.AddDate(0, 0, 1).UTC()
		to = &utc
	}
	if from != nil && to != nil && !from.Before(*to) {
		return normalizedFilter{}, &ValidationError{Field: "to", Message: "Tanggal akhir tidak boleh sebelum tanggal awal."}
	}

	var userID *uuid.UUID
	userRaw := strings.TrimSpace(filter.UserID)
	if userRaw != "" {
		parsed, err := uuid.Parse(userRaw)
		if err != nil {
			return normalizedFilter{}, &ValidationError{Field: "user_id", Message: "User ID harus berupa UUID yang valid."}
		}
		userID = &parsed
	}

	var requestedAsrama *uuid.UUID
	asramaRaw := strings.TrimSpace(filter.AsramaID)
	if asramaRaw != "" {
		parsed, err := uuid.Parse(asramaRaw)
		if err != nil {
			return normalizedFilter{}, &ValidationError{Field: "asrama_id", Message: "Asrama ID harus berupa UUID yang valid."}
		}
		requestedAsrama = &parsed
	}

	var asramaFilter *uuid.UUID
	if ac.IsSuperAdmin {
		if requestedAsrama != nil {
			asramaFilter = requestedAsrama
		} else if !ac.AllAsrama && ac.AsramaID != nil {
			asramaFilter = ac.AsramaID
		}
	} else {
		if ac.AsramaID == nil {
			return normalizedFilter{}, ErrForbidden
		}
		asramaFilter = ac.AsramaID
	}

	return normalizedFilter{
		query: listQuery{
			AsramaID: asramaFilter,
			UserID:   userID,
			Aksi:     aksi,
			Entitas:  entitas,
			From:     from,
			To:       to,
		},
		page:     page,
		pageSize: pageSize,
	}, nil
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	normalized, err := normalizeFilter(ac, filter)
	if err != nil {
		return ListResponse{}, err
	}
	logs, total, err := s.repo.List(ctx, normalized.query, normalized.page, normalized.pageSize)
	if err != nil {
		return ListResponse{}, fmt.Errorf("membaca audit log: %w", err)
	}

	userIDs := make([]uuid.UUID, 0)
	asramaIDs := make([]uuid.UUID, 0)
	seenUsers := make(map[uuid.UUID]struct{})
	seenAsramas := make(map[uuid.UUID]struct{})
	for i := range logs {
		if logs[i].UserID != nil {
			if _, seen := seenUsers[*logs[i].UserID]; !seen {
				seenUsers[*logs[i].UserID] = struct{}{}
				userIDs = append(userIDs, *logs[i].UserID)
			}
		}
		if logs[i].AsramaID != nil {
			if _, seen := seenAsramas[*logs[i].AsramaID]; !seen {
				seenAsramas[*logs[i].AsramaID] = struct{}{}
				asramaIDs = append(asramaIDs, *logs[i].AsramaID)
			}
		}
	}
	userNames, err := s.repo.FindActorNames(ctx, userIDs)
	if err != nil {
		return ListResponse{}, fmt.Errorf("membaca nama aktor audit: %w", err)
	}
	asramaNames, err := s.repo.FindAsramaNames(ctx, asramaIDs)
	if err != nil {
		return ListResponse{}, fmt.Errorf("membaca nama asrama audit: %w", err)
	}

	items := make([]Response, 0, len(logs))
	for i := range logs {
		entry := logs[i]
		response := Response{
			ID:         entry.ID,
			AsramaID:   entry.AsramaID,
			AsramaNama: lookupName(asramaNames, entry.AsramaID),
			UserID:     entry.UserID,
			UserNama:   lookupName(userNames, entry.UserID),
			Aksi:       entry.Aksi,
			Entitas:    entry.Entitas,
			EntitasID:  entry.EntitasID,
			Detail:     auditlog.SanitizeDetail(entry.Detail),
			CreatedAt:  entry.CreatedAt,
		}
		items = append(items, response)
	}
	return ListResponse{
		Items: items,
		Meta: ListMeta{
			Page:     normalized.page,
			PageSize: normalized.pageSize,
			Total:    total,
		},
	}, nil
}

func lookupName(names map[uuid.UUID]string, id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return names[*id]
}
