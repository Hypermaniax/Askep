package berita

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"askep/backend/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const auditEntityBerita = "berita"

var (
	ErrNotFound           = errors.New("berita tidak ditemukan")
	ErrForbidden          = errors.New("aksi berita tidak diizinkan")
	ErrCoverNotFound      = errors.New("cover berita tidak ditemukan")
	ErrStorage            = errors.New("penyimpanan cover tidak tersedia")
	ErrSlugTaken          = errors.New("slug berita sudah digunakan")
	ErrAlreadyPublished   = errors.New("berita sudah terbit")
	ErrNotPublished       = errors.New("berita belum terbit")
	ErrInvalidCoverFormat = errors.New("format cover tidak didukung")
)

type Access interface {
	CheckPermission(ctx context.Context, ac middleware.AsramaContext, menuKode, aksi string) (bool, error)
}

type Service struct {
	db     *gorm.DB
	repo   *Repository
	store  *storage.Store
	access Access
	now    func() time.Time
}

func NewService(db *gorm.DB, store *storage.Store, access Access) *Service {
	return &Service{db: db, repo: NewRepository(db), store: store, access: access, now: time.Now}
}

func (s *Service) MaxUploadBytes() int64 {
	if s.store == nil {
		return 0
	}
	return s.store.MaxBytes()
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

func normalizeOptionalText(value *string, field, label string, maxLength int) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxLength {
		return nil, &ValidationError{Field: field, Message: fmt.Sprintf("%s maksimal %d karakter.", label, maxLength)}
	}
	return &trimmed, nil
}

func requiredText(value, field, label string, maxLength int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: label + " wajib diisi."}
	}
	if utf8.RuneCountInString(trimmed) > maxLength {
		return "", &ValidationError{Field: field, Message: fmt.Sprintf("%s maksimal %d karakter.", label, maxLength)}
	}
	return trimmed, nil
}

func slugify(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	pendingDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if pendingDash && builder.Len() > 0 {
				builder.WriteByte('-')
			}
			pendingDash = false
			builder.WriteRune(r)
			continue
		}
		if builder.Len() > 0 {
			pendingDash = true
		}
	}
	return builder.String()
}

func truncateSlug(value string, maxLength int) string {
	if maxLength < 1 {
		return ""
	}
	if len(value) <= maxLength {
		return value
	}
	trimmed := strings.TrimRight(value[:maxLength], "-")
	if trimmed == "" {
		return value[:maxLength]
	}
	return trimmed
}

func slugBaseFromJudul(judul string) string {
	base := slugify(judul)
	if base == "" {
		base = "berita"
	}
	return truncateSlug(base, maxSlugBaseLength)
}

func slugCandidate(base string, sequence int) string {
	if sequence <= 1 {
		return base
	}
	suffix := fmt.Sprintf("-%d", sequence)
	return truncateSlug(base, maxSlugLength-len(suffix)) + suffix
}

func normalizeSlugInput(raw string) (string, error) {
	slug := slugify(raw)
	if slug == "" {
		return "", &ValidationError{Field: "slug", Message: "Slug wajib diisi."}
	}
	if utf8.RuneCountInString(slug) > maxSlugLength {
		return "", &ValidationError{Field: "slug", Message: fmt.Sprintf("Slug maksimal %d karakter.", maxSlugLength)}
	}
	return slug, nil
}

func resolvePublishedFilter(isPublished *bool, status string) (*bool, error) {
	normalized := strings.ToLower(strings.TrimSpace(status))
	if normalized == "" {
		return isPublished, nil
	}
	var statusValue bool
	switch normalized {
	case "draft":
		statusValue = false
	case "terbit", "published":
		statusValue = true
	default:
		return nil, &ValidationError{Field: "status", Message: "Status harus draft atau terbit."}
	}
	if isPublished != nil && *isPublished != statusValue {
		return nil, &ValidationError{Field: "is_published", Message: "Filter status dan is_published bertentangan."}
	}
	return &statusValue, nil
}

func isAllowedCoverMIME(mime string) bool {
	return mime == "image/jpeg" || mime == "image/png"
}

func (s *Service) canManage(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if ac.AllAsrama || ac.AsramaID == nil {
		return false, nil
	}
	if s.access == nil {
		return false, nil
	}
	return s.access.CheckPermission(ctx, ac, "berita", middleware.AksiManage)
}

func canRead(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}

func isActivePublished(item *Berita, now time.Time) bool {
	return item.IsPublished && item.PublishedAt != nil && !item.PublishedAt.After(now)
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	if ac.AllAsrama && !ac.IsSuperAdmin {
		return ListResponse{}, ErrForbidden
	}
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	filter.Kategori = strings.ToLower(strings.TrimSpace(filter.Kategori))
	if utf8.RuneCountInString(filter.Kategori) > maxKategoriLength {
		return ListResponse{}, &ValidationError{Field: "kategori", Message: fmt.Sprintf("Kategori maksimal %d karakter.", maxKategoriLength)}
	}
	publishedFilter, err := resolvePublishedFilter(filter.IsPublished, filter.Status)
	if err != nil {
		return ListResponse{}, err
	}
	filter.IsPublished = publishedFilter
	var asramaID *uuid.UUID
	includeDrafts := false
	if ac.AllAsrama {
		includeDrafts = true
	} else {
		if ac.AsramaID == nil {
			return ListResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
		includeDrafts, err = s.canManage(ctx, ac)
		if err != nil {
			return ListResponse{}, err
		}
	}
	now := s.now().UTC()
	list, total, err := s.repo.List(ctx, asramaID, includeDrafts, now, filter)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return nil, ErrForbidden
	}
	manager, err := s.canManage(ctx, ac)
	if err != nil {
		return nil, err
	}
	if !manager && !isActivePublished(item, s.now().UTC()) {
		return nil, ErrNotFound
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) uniqueSlug(ctx context.Context, tx *gorm.DB, judul string, excludeID *uuid.UUID) (string, error) {
	base := slugBaseFromJudul(judul)
	for sequence := 1; sequence <= 1000; sequence++ {
		candidate := slugCandidate(base, sequence)
		exists, err := s.repo.SlugExists(ctx, tx, candidate, excludeID)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", ErrSlugTaken
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	judul, err := requiredText(req.Judul, "judul", "Judul berita", maxJudulLength)
	if err != nil {
		return nil, err
	}
	isi, err := requiredText(req.Isi, "isi", "Isi berita", maxIsiLength)
	if err != nil {
		return nil, err
	}
	ringkasan, err := normalizeOptionalText(req.Ringkasan, "ringkasan", "Ringkasan", maxRingkasanLength)
	if err != nil {
		return nil, err
	}
	kategori, err := normalizeOptionalText(req.Kategori, "kategori", "Kategori", maxKategoriLength)
	if err != nil {
		return nil, err
	}
	asramaID := *ac.AsramaID
	var createdID uuid.UUID
	for attempt := 0; attempt < 5; attempt++ {
		now := s.now().UTC()
		item := Berita{
			ID: uuid.New(), AsramaID: asramaID, Judul: judul, Ringkasan: ringkasan,
			Isi: isi, Kategori: kategori, IsPublished: false, CreatedBy: ac.UserID,
			CreatedAt: now, UpdatedAt: now,
		}
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			slug, slugErr := s.uniqueSlug(ctx, tx, judul, nil)
			if slugErr != nil {
				return slugErr
			}
			item.Slug = slug
			if createErr := s.repo.Create(ctx, tx, &item); createErr != nil {
				return createErr
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "berita.create",
				Entitas: auditEntityBerita, EntitasID: &item.ID,
				Detail: map[string]any{"judul": judul, "slug": slug, "is_published": false},
			})
		})
		if err == nil {
			createdID = item.ID
			break
		}
		if !errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, err
		}
	}
	if createdID == uuid.Nil {
		return nil, ErrSlugTaken
	}
	return s.responseByID(ctx, createdID)
}

func (s *Service) Update(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateRequest) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	updates := make(map[string]any)
	changed := make([]string, 0, 5)
	if req.Judul != nil {
		judul, requiredErr := requiredText(*req.Judul, "judul", "Judul berita", maxJudulLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["judul"] = judul
		changed = append(changed, "judul")
	}
	slugChanged := false
	if req.Slug != nil {
		slug, slugErr := normalizeSlugInput(*req.Slug)
		if slugErr != nil {
			return nil, slugErr
		}
		if slug != item.Slug {
			updates["slug"] = slug
			changed = append(changed, "slug")
			slugChanged = true
		}
	}
	if req.Ringkasan.Set {
		ringkasan, optionalErr := normalizeOptionalText(req.Ringkasan.Value, "ringkasan", "Ringkasan", maxRingkasanLength)
		if optionalErr != nil {
			return nil, optionalErr
		}
		updates["ringkasan"] = ringkasan
		changed = append(changed, "ringkasan")
	}
	if req.Isi != nil {
		isi, requiredErr := requiredText(*req.Isi, "isi", "Isi berita", maxIsiLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["isi"] = isi
		changed = append(changed, "isi")
	}
	if req.Kategori.Set {
		kategori, optionalErr := normalizeOptionalText(req.Kategori.Value, "kategori", "Kategori", maxKategoriLength)
		if optionalErr != nil {
			return nil, optionalErr
		}
		updates["kategori"] = kategori
		changed = append(changed, "kategori")
	}
	if len(updates) == 0 {
		return s.responseByID(ctx, id)
	}
	sort.Strings(changed)
	updates["updated_at"] = s.now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if slugChanged {
			exists, existsErr := s.repo.SlugExists(ctx, tx, updates["slug"].(string), &id)
			if existsErr != nil {
				return existsErr
			}
			if exists {
				return ErrSlugTaken
			}
		}
		if updateErr := s.repo.Update(ctx, tx, id, updates); updateErr != nil {
			if errors.Is(updateErr, gorm.ErrDuplicatedKey) {
				return ErrSlugTaken
			}
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.update",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"fields": changed},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Publish(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.IsPublished {
		return nil, ErrAlreadyPublished
	}
	now := s.now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{
			"is_published": true, "published_at": now, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.publish",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul, "slug": item.Slug, "is_published": true},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Unpublish(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if !item.IsPublished {
		return nil, ErrNotPublished
	}
	now := s.now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{
			"is_published": false, "published_at": nil, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.unpublish",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul, "slug": item.Slug, "is_published": false},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*DeleteResponse, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if deleteErr := s.repo.Delete(ctx, tx, id); deleteErr != nil {
			return deleteErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.delete",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul, "slug": item.Slug},
		})
	})
	if err != nil {
		return nil, err
	}
	if item.CoverPath != nil && s.store != nil {
		_ = s.store.Remove(*item.CoverPath)
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) UploadCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, data []byte) (*Response, error) {
	if s.store == nil {
		return nil, ErrStorage
	}
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || !isAllowedCoverMIME(http.DetectContentType(data)) {
		return nil, ErrInvalidCoverFormat
	}
	prefix := "berita/" + item.AsramaID.String() + "/" + item.ID.String()
	relPath, _, _, err := s.store.Save(prefix, data)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	var oldPath *string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, findErr := s.repo.FindByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if locked == nil {
			return ErrNotFound
		}
		oldPath = locked.CoverPath
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"cover_path": relPath, "updated_at": now}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.update",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"cover"}, "cover_changed": true, "is_published": locked.IsPublished},
		})
	})
	if err != nil {
		_ = s.store.Remove(relPath)
		return nil, err
	}
	if oldPath != nil && *oldPath != relPath {
		_ = s.store.Remove(*oldPath)
	}
	return s.responseByID(ctx, id)
}

func (s *Service) DeleteCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.CoverPath == nil {
		return nil, ErrCoverNotFound
	}
	oldPath := *item.CoverPath
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"cover_path": nil, "updated_at": s.now().UTC()}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "berita.update",
			Entitas: auditEntityBerita, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"cover"}, "cover_changed": true, "is_published": item.IsPublished},
		})
	})
	if err != nil {
		return nil, err
	}
	if s.store != nil {
		_ = s.store.Remove(oldPath)
	}
	return s.responseByID(ctx, id)
}

func (s *Service) DownloadCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (string, string, error) {
	if s.store == nil {
		return "", "", ErrStorage
	}
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return "", "", err
	}
	if item == nil {
		return "", "", ErrNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return "", "", ErrForbidden
	}
	manager, err := s.canManage(ctx, ac)
	if err != nil {
		return "", "", err
	}
	if !manager && !isActivePublished(item, s.now().UTC()) {
		return "", "", ErrNotFound
	}
	if item.CoverPath == nil {
		return "", "", ErrCoverNotFound
	}
	return s.coverFilePath(*item.CoverPath)
}

func (s *Service) ListPublic(ctx context.Context, filter PublicFilter) (PublicListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Kategori = strings.ToLower(strings.TrimSpace(filter.Kategori))
	if utf8.RuneCountInString(filter.Kategori) > maxKategoriLength {
		return PublicListResponse{}, &ValidationError{Field: "kategori", Message: fmt.Sprintf("Kategori maksimal %d karakter.", maxKategoriLength)}
	}
	now := s.now().UTC()
	list, total, err := s.repo.ListPublic(ctx, now, filter)
	if err != nil {
		return PublicListResponse{}, err
	}
	response := PublicListResponse{
		Items: make([]PublicResponse, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toPublicResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) PublicFilterOptions(ctx context.Context) (PublicFilterOptions, error) {
	kategori, asramaList, err := s.repo.PublicFilterOptions(ctx, s.now().UTC())
	if err != nil {
		return PublicFilterOptions{}, err
	}
	options := PublicFilterOptions{
		Kategori: make([]string, 0, len(kategori)),
		Asrama:   make([]PublicAsramaOption, 0, len(asramaList)),
	}
	options.Kategori = append(options.Kategori, kategori...)
	for i := range asramaList {
		options.Asrama = append(options.Asrama, PublicAsramaOption{
			ID: asramaList[i].ID, Nama: asramaList[i].Nama, Jenis: asramaList[i].Jenis,
		})
	}
	return options, nil
}

func (s *Service) GetPublicBySlug(ctx context.Context, slug string) (*PublicResponse, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, ErrNotFound
	}
	item, err := s.repo.FindPublicBySlug(ctx, slug, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	response := toPublicResponse(item)
	return &response, nil
}

func (s *Service) PublicCover(ctx context.Context, slug string) (string, string, error) {
	if s.store == nil {
		return "", "", ErrStorage
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return "", "", ErrNotFound
	}
	item, err := s.repo.FindPublicBySlug(ctx, slug, s.now().UTC())
	if err != nil {
		return "", "", err
	}
	if item == nil || item.CoverPath == nil {
		return "", "", ErrNotFound
	}
	return s.coverFilePath(*item.CoverPath)
}

func (s *Service) coverFilePath(relPath string) (string, string, error) {
	absPath, err := s.store.Path(relPath)
	if err != nil {
		return "", "", err
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return "", "", ErrCoverNotFound
		}
		return "", "", fmt.Errorf("memeriksa cover berita: %w", statErr)
	}
	parts := strings.Split(relPath, "/")
	name := parts[len(parts)-1]
	return absPath, name, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Berita, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if item.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	return item, nil
}

func (s *Service) responseByID(ctx context.Context, id uuid.UUID) (*Response, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	response := toResponse(item)
	return &response, nil
}
