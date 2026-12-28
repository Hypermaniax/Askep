package pendaftaran

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *Repository) ListOpenAsrama(ctx context.Context) ([]asrama.Asrama, error) {
	var list []asrama.Asrama
	if err := r.db.WithContext(ctx).Where(&asrama.Asrama{IsActive: true, PendaftaranDibuka: true}).Order("nama ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca asrama terbuka: %w", err)
	}
	return list, nil
}

func (r *Repository) FindAsramaByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*asrama.Asrama, error) {
	var item asrama.Asrama
	result := r.conn(tx).WithContext(ctx).Where(&asrama.Asrama{ID: id}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindUserByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*auth.User, error) {
	var user auth.User
	result := r.conn(tx).WithContext(ctx).Where(&auth.User{ID: id}).Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) preloads(query *gorm.DB) *gorm.DB {
	return query.Preload("Asrama").Preload("User").Preload("Dokumen")
}

func (r *Repository) FindLatestByUser(ctx context.Context, tx *gorm.DB, userID uuid.UUID) (*Pendaftaran, error) {
	var item Pendaftaran
	result := r.preloads(r.conn(tx).WithContext(ctx).Where(&Pendaftaran{UserID: userID})).Order("created_at DESC, id DESC").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pendaftaran terbaru: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID uuid.UUID) ([]Pendaftaran, error) {
	var list []Pendaftaran
	if err := r.preloads(r.db.WithContext(ctx).Where(&Pendaftaran{UserID: userID})).Order("created_at DESC, id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca riwayat pendaftaran: %w", err)
	}
	return list, nil
}

func (r *Repository) FindPendingByUser(ctx context.Context, tx *gorm.DB, userID uuid.UUID) (*Pendaftaran, error) {
	var item Pendaftaran
	result := r.preloads(r.conn(tx).WithContext(ctx).Where(&Pendaftaran{UserID: userID, Status: StatusPending})).Order("created_at DESC, id DESC").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pendaftaran pending: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindActiveByAsramaUser(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) (*Pendaftaran, error) {
	var item Pendaftaran
	result := r.conn(tx).WithContext(ctx).Where(&Pendaftaran{AsramaID: asramaID, UserID: userID}).Where("status IN ?", []string{StatusPending, StatusApproved}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pendaftaran aktif: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Pendaftaran, error) {
	query := r.conn(tx).WithContext(ctx).Where(&Pendaftaran{ID: id})
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Pendaftaran
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pendaftaran: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Pendaftaran) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pendaftaran: %w", err)
	}
	return nil
}

func (r *Repository) CreateDokumen(ctx context.Context, tx *gorm.DB, doc *DokumenPendaftaran) error {
	if err := r.conn(tx).WithContext(ctx).Create(doc).Error; err != nil {
		return fmt.Errorf("membuat dokumen pendaftaran: %w", err)
	}
	return nil
}

func (r *Repository) UpdateFields(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Pendaftaran{}).Where(&Pendaftaran{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui pendaftaran: %w", err)
	}
	return nil
}

func (r *Repository) FindDokumenByJenis(ctx context.Context, tx *gorm.DB, pendaftaranID uuid.UUID, jenis string) (*DokumenPendaftaran, error) {
	var doc DokumenPendaftaran
	result := r.conn(tx).WithContext(ctx).Where(&DokumenPendaftaran{PendaftaranID: pendaftaranID, Jenis: jenis}).Limit(1).Find(&doc)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca dokumen pendaftaran: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &doc, nil
}

func (r *Repository) FindDokumenByID(ctx context.Context, id uuid.UUID) (*DokumenPendaftaran, error) {
	var doc DokumenPendaftaran
	result := r.db.WithContext(ctx).Where(&DokumenPendaftaran{ID: id}).Preload("Pendaftaran").Limit(1).Find(&doc)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca dokumen: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &doc, nil
}

func (r *Repository) UpdateDokumen(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&DokumenPendaftaran{}).Where(&DokumenPendaftaran{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui dokumen: %w", err)
	}
	return nil
}

func (r *Repository) CountPenghuniAktif(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Model(&warga.Penghuni{}).Where(&warga.Penghuni{AsramaID: asramaID, UserID: userID, Status: warga.StatusPenghuniAktif}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung penghuni aktif: %w", err)
	}
	return total, nil
}

func (r *Repository) CreatePenghuni(ctx context.Context, tx *gorm.DB, item *warga.Penghuni) error {
	if err := r.conn(tx).WithContext(ctx).Select("*").Create(item).Error; err != nil {
		return fmt.Errorf("membuat penghuni: %w", err)
	}
	return nil
}

func (r *Repository) ListManager(ctx context.Context, asramaID *uuid.UUID, filter ListFilter) ([]Pendaftaran, int64, error) {
	base := r.db.WithContext(ctx).Model(&Pendaftaran{})
	if asramaID != nil {
		base = base.Where(&Pendaftaran{AsramaID: *asramaID})
	}
	if filter.Status != "" {
		base = base.Where(&Pendaftaran{Status: filter.Status})
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pendaftaran: %w", err)
	}
	var list []Pendaftaran
	offset := (filter.Page - 1) * filter.PerPage
	query := r.preloads(r.db.WithContext(ctx).Where(&Pendaftaran{}))
	if asramaID != nil {
		query = query.Where(&Pendaftaran{AsramaID: *asramaID})
	}
	if filter.Status != "" {
		query = query.Where(&Pendaftaran{Status: filter.Status})
	}
	if err := query.Order("created_at DESC, id DESC").Offset(offset).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca daftar pendaftaran: %w", err)
	}
	return list, total, nil
}
