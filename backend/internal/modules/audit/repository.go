package audit

import (
	"context"
	"fmt"
	"time"

	auditlog "askep/backend/internal/audit"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type listQuery struct {
	AsramaID *uuid.UUID
	UserID   *uuid.UUID
	Aksi     string
	Entitas  string
	From     *time.Time
	To       *time.Time
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) scope(ctx context.Context, query listQuery) *gorm.DB {
	db := r.db.WithContext(ctx).Model(&auditlog.Log{})
	if query.AsramaID != nil {
		db = db.Where("asrama_id = ?", *query.AsramaID)
	}
	if query.UserID != nil {
		db = db.Where("user_id = ?", *query.UserID)
	}
	if query.Aksi != "" {
		db = db.Where("aksi = ?", query.Aksi)
	}
	if query.Entitas != "" {
		db = db.Where("entitas = ?", query.Entitas)
	}
	if query.From != nil {
		db = db.Where("created_at >= ?", query.From.UTC())
	}
	if query.To != nil {
		db = db.Where("created_at < ?", query.To.UTC())
	}
	return db
}

func (r *Repository) List(ctx context.Context, query listQuery, page, pageSize int) ([]auditlog.Log, int64, error) {
	var total int64
	if err := r.scope(ctx, query).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung audit log: %w", err)
	}
	list := make([]auditlog.Log, 0)
	err := r.scope(ctx, query).
		Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("membaca audit log: %w", err)
	}
	return list, total, nil
}

type actorRow struct {
	ID   uuid.UUID
	Nama string
}

type asramaNameRow struct {
	ID   uuid.UUID
	Nama string
}

func (r *Repository) FindActorNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	result := make(map[uuid.UUID]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []actorRow
	if err := r.db.WithContext(ctx).Table("users").Select("id, nama").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("membaca nama aktor audit: %w", err)
	}
	for _, row := range rows {
		result[row.ID] = row.Nama
	}
	return result, nil
}

func (r *Repository) FindAsramaNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	result := make(map[uuid.UUID]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []asramaNameRow
	if err := r.db.WithContext(ctx).Table("asramas").Select("id, nama").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("membaca nama asrama audit: %w", err)
	}
	for _, row := range rows {
		result[row.ID] = row.Nama
	}
	return result, nil
}
