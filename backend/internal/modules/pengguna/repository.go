package pengguna

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const userSafeColumns = "id, nama, email, no_hp, jenis_kelamin, asal_daerah, status_pelajar, is_active, created_at, updated_at"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

type repoFilter struct {
	Q        string
	IsActive *bool
	AsramaID *uuid.UUID
	RoleID   *uuid.UUID
	Page     int
	PerPage  int
}

func (r *Repository) List(ctx context.Context, filter repoFilter) ([]auth.User, int64, error) {
	scope := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&auth.User{})
		if filter.Q != "" {
			pattern := "%" + strings.ToLower(filter.Q) + "%"
			query = query.Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.AsramaID != nil {
			sub := r.db.WithContext(ctx).Model(&rbac.UserRole{}).Select("user_id").Where("asrama_id = ?", *filter.AsramaID)
			query = query.Where("id IN (?)", sub)
		}
		if filter.RoleID != nil {
			sub := r.db.WithContext(ctx).Model(&rbac.UserRole{}).Select("user_id").Where("role_id = ?", *filter.RoleID)
			query = query.Where("id IN (?)", sub)
		}
		return query
	}
	var total int64
	if err := scope().Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pengguna: %w", err)
	}
	list := make([]auth.User, 0)
	err := scope().
		Select(userSafeColumns).
		Order("created_at DESC, id DESC").
		Offset((filter.Page - 1) * filter.PerPage).
		Limit(filter.PerPage).
		Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("membaca pengguna: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindUserByEmail(ctx context.Context, tx *gorm.DB, email string) (*auth.User, error) {
	var user auth.User
	result := r.conn(tx).WithContext(ctx).
		Model(&auth.User{}).
		Select(userSafeColumns).
		Where("LOWER(email) = ?", strings.ToLower(email)).
		Limit(1).
		Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna berdasarkan email: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) FindUserByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*auth.User, error) {
	query := r.conn(tx).WithContext(ctx).
		Model(&auth.User{}).
		Select(userSafeColumns).
		Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var user auth.User
	result := query.Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) CreateUser(ctx context.Context, tx *gorm.DB, user *auth.User) error {
	if err := r.conn(tx).WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("membuat pengguna: %w", err)
	}
	return nil
}

func (r *Repository) UpdateFields(ctx context.Context, tx *gorm.DB, id uuid.UUID, fields map[string]any) error {
	result := r.conn(tx).WithContext(ctx).Model(&auth.User{}).Where("id = ?", id).Updates(fields)
	if result.Error != nil {
		return fmt.Errorf("memperbarui pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) UpdatePassword(ctx context.Context, tx *gorm.DB, id uuid.UUID, passwordHash string, updatedAt time.Time) error {
	result := r.conn(tx).WithContext(ctx).Model(&auth.User{}).Where("id = ?", id).Updates(map[string]any{
		"password_hash": passwordHash,
		"updated_at":    updatedAt,
	})
	if result.Error != nil {
		return fmt.Errorf("memperbarui password pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeAllSessions(ctx context.Context, tx *gorm.DB, userID uuid.UUID, revokedAt time.Time) (int64, error) {
	result := r.conn(tx).WithContext(ctx).Model(&auth.Session{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return 0, fmt.Errorf("mencabut semua sesi pengguna: %w", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *Repository) ListMemberships(ctx context.Context, userIDs []uuid.UUID) ([]rbac.UserRole, error) {
	if len(userIDs) == 0 {
		return []rbac.UserRole{}, nil
	}
	var list []rbac.UserRole
	err := r.db.WithContext(ctx).
		Where("user_id IN ?", userIDs).
		Preload("Role").
		Preload("Asrama").
		Order("created_at ASC, id ASC").
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("membaca keanggotaan pengguna: %w", err)
	}
	return list, nil
}

func (r *Repository) IsSuperAdminRole(ctx context.Context, tx *gorm.DB, userID uuid.UUID) (bool, error) {
	var total int64
	err := r.conn(tx).WithContext(ctx).
		Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.asrama_id IS NULL", userID).
		Where("roles.asrama_id IS NULL AND roles.slug = ? AND roles.is_locked = ?", rbac.SuperAdminRoleSlug, true).
		Count(&total).Error
	if err != nil {
		return false, fmt.Errorf("memeriksa role super admin: %w", err)
	}
	return total > 0, nil
}

func (r *Repository) LockSuperAdminRole(ctx context.Context, tx *gorm.DB) (*rbac.Role, error) {
	var role rbac.Role
	result := r.conn(tx).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("asrama_id IS NULL AND slug = ?", rbac.SuperAdminRoleSlug).
		Limit(1).
		Find(&role)
	if result.Error != nil {
		return nil, fmt.Errorf("mengunci role super admin: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("role super admin tidak ditemukan")
	}
	return &role, nil
}

func (r *Repository) CountActiveSuperAdmins(ctx context.Context, tx *gorm.DB) (int64, error) {
	var total int64
	err := r.conn(tx).WithContext(ctx).
		Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Joins("JOIN users ON users.id = user_roles.user_id").
		Where("user_roles.asrama_id IS NULL AND roles.asrama_id IS NULL").
		Where("roles.slug = ? AND roles.is_locked = ? AND users.is_active = ?", rbac.SuperAdminRoleSlug, true, true).
		Count(&total).Error
	if err != nil {
		return 0, fmt.Errorf("menghitung super admin aktif: %w", err)
	}
	return total, nil
}
