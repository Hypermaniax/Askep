package rbac

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/asrama"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccessRepository struct {
	db *gorm.DB
}

func NewAccessRepository(db *gorm.DB) *AccessRepository {
	return &AccessRepository{db: db}
}

func (r *AccessRepository) FindGlobalSuperAdmin(ctx context.Context, userID uuid.UUID) (*UserRole, error) {
	var assignment UserRole
	result := r.db.WithContext(ctx).
		Where(&UserRole{UserID: userID}).
		Where(map[string]any{"asrama_id": nil}).
		Preload("Role").
		Limit(1).
		Find(&assignment)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca role global pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &assignment, nil
}

func (r *AccessRepository) FindMembership(ctx context.Context, userID, asramaID uuid.UUID) (*UserRole, error) {
	var assignment UserRole
	result := r.db.WithContext(ctx).
		Where(&UserRole{UserID: userID, AsramaID: &asramaID}).
		Preload("Role").
		Preload("Asrama").
		Limit(1).
		Find(&assignment)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca keanggotaan asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &assignment, nil
}

func (r *AccessRepository) FindActiveAsrama(ctx context.Context, asramaID uuid.UUID) (*asrama.Asrama, error) {
	var found asrama.Asrama
	result := r.db.WithContext(ctx).
		Where(&asrama.Asrama{ID: asramaID, IsActive: true}).
		Limit(1).
		Find(&found)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &found, nil
}

func (r *AccessRepository) ListActiveAsrama(ctx context.Context) ([]asrama.Asrama, error) {
	var list []asrama.Asrama
	if err := r.db.WithContext(ctx).
		Where(&asrama.Asrama{IsActive: true}).
		Order("nama ASC").
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca daftar asrama: %w", err)
	}
	return list, nil
}

func (r *AccessRepository) ListMemberships(ctx context.Context, userID uuid.UUID) ([]UserRole, error) {
	var list []UserRole
	if err := r.db.WithContext(ctx).
		Where(&UserRole{UserID: userID}).
		Preload("Role").
		Preload("Asrama").
		Order("created_at ASC").
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca daftar keanggotaan: %w", err)
	}
	return list, nil
}

func (r *AccessRepository) FindMenuByKode(ctx context.Context, kode string) (*Menu, error) {
	var menu Menu
	result := r.db.WithContext(ctx).Where(&Menu{Kode: kode}).Limit(1).Find(&menu)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca menu: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &menu, nil
}

func (r *AccessRepository) FindRoleMenu(ctx context.Context, roleID, menuID uuid.UUID) (*RoleMenu, error) {
	var roleMenu RoleMenu
	result := r.db.WithContext(ctx).
		Where(&RoleMenu{RoleID: roleID, MenuID: menuID}).
		Preload("Role").
		Limit(1).
		Find(&roleMenu)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca izin role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &roleMenu, nil
}
