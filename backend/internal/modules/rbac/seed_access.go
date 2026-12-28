package rbac

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	superAdminRoleName        = "Super Admin"
	superAdminRoleDescription = "Role global terkunci dengan akses penuh semua menu dan asrama."
	superAdminUserName        = "Super Admin"
	minSeedPasswordLength     = 8
)

func SeedAccess(ctx context.Context, db *gorm.DB, seedEmail, seedPassword string) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		role, err := seedSuperAdminRole(ctx, tx)
		if err != nil {
			return err
		}

		email := strings.ToLower(strings.TrimSpace(seedEmail))
		if email == "" && seedPassword == "" {
			return nil
		}
		if email == "" || seedPassword == "" {
			return errors.New("SEED_SUPERADMIN_EMAIL dan SEED_SUPERADMIN_PASSWORD harus diisi bersamaan")
		}
		if len(seedPassword) < minSeedPasswordLength {
			return fmt.Errorf("SEED_SUPERADMIN_PASSWORD minimal %d karakter", minSeedPasswordLength)
		}

		user, err := seedSuperAdminUser(ctx, tx, email, seedPassword)
		if err != nil {
			return err
		}
		return ensureSuperAdminAssignment(ctx, tx, user.ID, role.ID)
	})
}

func seedSuperAdminRole(ctx context.Context, tx *gorm.DB) (*Role, error) {
	var role Role
	result := tx.WithContext(ctx).
		Where(&Role{Slug: SuperAdminRoleSlug}).
		Where(map[string]any{"asrama_id": nil}).
		Limit(1).
		Find(&role)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca role super_admin: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		role = Role{
			ID:        uuid.New(),
			Nama:      superAdminRoleName,
			Slug:      SuperAdminRoleSlug,
			Deskripsi: superAdminRoleDescription,
			IsLocked:  true,
		}
		if err := tx.WithContext(ctx).Create(&role).Error; err != nil {
			return nil, fmt.Errorf("membuat role super_admin: %w", err)
		}
		return &role, nil
	}

	if !role.IsLocked {
		if err := tx.WithContext(ctx).Model(&role).Update("is_locked", true).Error; err != nil {
			return nil, fmt.Errorf("mengunci role super_admin: %w", err)
		}
		role.IsLocked = true
	}
	return &role, nil
}

func seedSuperAdminUser(ctx context.Context, tx *gorm.DB, email, password string) (*auth.User, error) {
	var user auth.User
	result := tx.WithContext(ctx).Where(&auth.User{Email: email}).Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca super admin: %w", result.Error)
	}
	if result.RowsAffected > 0 {
		return &user, nil
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user = auth.User{
		ID:            uuid.New(),
		Nama:          superAdminUserName,
		Email:         email,
		PasswordHash:  passwordHash,
		StatusPelajar: "lainnya",
		IsActive:      true,
	}
	if err := tx.WithContext(ctx).Create(&user).Error; err != nil {
		return nil, fmt.Errorf("membuat super admin: %w", err)
	}
	return &user, nil
}

func ensureSuperAdminAssignment(ctx context.Context, tx *gorm.DB, userID, roleID uuid.UUID) error {
	var assignment UserRole
	result := tx.WithContext(ctx).
		Where(&UserRole{UserID: userID}).
		Where(map[string]any{"asrama_id": nil}).
		Limit(1).
		Find(&assignment)
	if result.Error != nil {
		return fmt.Errorf("membaca keanggotaan super admin: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		assignment = UserRole{
			ID:     uuid.New(),
			UserID: userID,
			RoleID: roleID,
		}
		if err := tx.WithContext(ctx).Create(&assignment).Error; err != nil {
			return fmt.Errorf("menugaskan role super_admin: %w", err)
		}
		return nil
	}
	if assignment.RoleID != roleID {
		if err := tx.WithContext(ctx).Model(&assignment).Update("role_id", roleID).Error; err != nil {
			return fmt.Errorf("memperbarui role super_admin: %w", err)
		}
	}
	return nil
}
