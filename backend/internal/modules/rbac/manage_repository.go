package rbac

import (
	"context"
	"fmt"
	"time"

	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ManagementRepository struct {
	db *gorm.DB
}

func NewManagementRepository(db *gorm.DB) *ManagementRepository {
	return &ManagementRepository{db: db}
}

func (r *ManagementRepository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *ManagementRepository) ListMenus(ctx context.Context) ([]Menu, error) {
	var list []Menu
	if err := r.db.WithContext(ctx).Order("urutan ASC, kode ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca menu: %w", err)
	}
	return list, nil
}

func (r *ManagementRepository) FindMenuByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*Menu, error) {
	var menu Menu
	result := r.conn(tx).WithContext(ctx).Where(&Menu{ID: id}).Limit(1).Find(&menu)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca menu: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &menu, nil
}

func (r *ManagementRepository) UpdateMenuActive(ctx context.Context, tx *gorm.DB, id uuid.UUID, active bool) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Menu{}).Where(&Menu{ID: id}).Updates(map[string]any{"is_active": active, "updated_at": time.Now().UTC()}).Error; err != nil {
		return fmt.Errorf("memperbarui menu: %w", err)
	}
	return nil
}

func (r *ManagementRepository) ListRoleMenus(ctx context.Context, roleID uuid.UUID) ([]RoleMenu, error) {
	var list []RoleMenu
	if err := r.db.WithContext(ctx).Where(&RoleMenu{RoleID: roleID}).Preload("Menu").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca izin role: %w", err)
	}
	return list, nil
}

func (r *ManagementRepository) ReplaceRoleMenus(ctx context.Context, tx *gorm.DB, roleID uuid.UUID, grants []RoleMenu) error {
	if err := tx.WithContext(ctx).Where(&RoleMenu{RoleID: roleID}).Delete(&RoleMenu{}).Error; err != nil {
		return fmt.Errorf("menghapus izin lama: %w", err)
	}
	if len(grants) == 0 {
		return nil
	}
	if err := tx.WithContext(ctx).Create(&grants).Error; err != nil {
		return fmt.Errorf("menyimpan izin role: %w", err)
	}
	return nil
}

func (r *ManagementRepository) ListRoles(ctx context.Context, asramaID uuid.UUID) ([]Role, error) {
	var list []Role
	if err := r.db.WithContext(ctx).Where(&Role{AsramaID: &asramaID}).Order("nama ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca role asrama: %w", err)
	}
	return list, nil
}

func (r *ManagementRepository) FindRoleByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*Role, error) {
	var role Role
	result := r.conn(tx).WithContext(ctx).Where(&Role{ID: id}).Limit(1).Find(&role)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &role, nil
}

func (r *ManagementRepository) FindRoleBySlug(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID, slug string) (*Role, error) {
	var role Role
	result := r.conn(tx).WithContext(ctx).Where(&Role{AsramaID: &asramaID, Slug: slug}).Limit(1).Find(&role)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca slug role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &role, nil
}

func (r *ManagementRepository) FindRoleByName(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID, nama string) (*Role, error) {
	var role Role
	result := r.conn(tx).WithContext(ctx).Where(&Role{AsramaID: &asramaID, Nama: nama}).Limit(1).Find(&role)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca nama role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &role, nil
}

func (r *ManagementRepository) CreateRole(ctx context.Context, tx *gorm.DB, role *Role) error {
	if err := r.conn(tx).WithContext(ctx).Create(role).Error; err != nil {
		return fmt.Errorf("membuat role: %w", err)
	}
	return nil
}

func (r *ManagementRepository) UpdateRole(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Role{}).Where(&Role{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui role: %w", err)
	}
	return nil
}

func (r *ManagementRepository) CountAssignmentsByRole(ctx context.Context, tx *gorm.DB, roleID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Model(&UserRole{}).Where(&UserRole{RoleID: roleID}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung anggota role: %w", err)
	}
	return total, nil
}

func (r *ManagementRepository) DeleteRole(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where(&Role{ID: id}).Delete(&Role{}).Error; err != nil {
		return fmt.Errorf("menghapus role: %w", err)
	}
	return nil
}

func (r *ManagementRepository) DeleteRolesForAsrama(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID) (bool, error) {
	var roles []Role
	if err := tx.WithContext(ctx).Where(&Role{AsramaID: &asramaID}).Find(&roles).Error; err != nil {
		return false, fmt.Errorf("membaca role asrama: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(roles))
	for i := range roles {
		ids = append(ids, roles[i].ID)
	}
	if len(ids) == 0 {
		return false, nil
	}
	var members int64
	if err := tx.WithContext(ctx).Model(&UserRole{}).Where("role_id IN ?", ids).Count(&members).Error; err != nil {
		return false, fmt.Errorf("menghitung anggota asrama: %w", err)
	}
	if members > 0 {
		return true, nil
	}
	if err := tx.WithContext(ctx).Where("role_id IN ?", ids).Delete(&RoleMenu{}).Error; err != nil {
		return false, fmt.Errorf("menghapus izin role asrama: %w", err)
	}
	if err := tx.WithContext(ctx).Where(&Role{AsramaID: &asramaID}).Delete(&Role{}).Error; err != nil {
		return false, fmt.Errorf("menghapus role asrama: %w", err)
	}
	return false, nil
}

func (r *ManagementRepository) ListMembersByRole(ctx context.Context, roleID uuid.UUID) ([]UserRole, error) {
	var list []UserRole
	if err := r.db.WithContext(ctx).Where(&UserRole{RoleID: roleID}).Preload("User").Preload("Role").Order("created_at ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca anggota role: %w", err)
	}
	return list, nil
}

func (r *ManagementRepository) FindUserByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*auth.User, error) {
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

func (r *ManagementRepository) FindMembershipByUserAsrama(ctx context.Context, tx *gorm.DB, userID, asramaID uuid.UUID) (*UserRole, error) {
	var assignment UserRole
	result := r.conn(tx).WithContext(ctx).Where(&UserRole{UserID: userID, AsramaID: &asramaID}).Limit(1).Find(&assignment)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca keanggotaan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &assignment, nil
}

func (r *ManagementRepository) CreateAssignment(ctx context.Context, tx *gorm.DB, assignment *UserRole) error {
	if err := r.conn(tx).WithContext(ctx).Create(assignment).Error; err != nil {
		return fmt.Errorf("membuat keanggotaan: %w", err)
	}
	return nil
}

func (r *ManagementRepository) UpdateAssignmentRole(ctx context.Context, tx *gorm.DB, id, roleID uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Model(&UserRole{}).Where(&UserRole{ID: id}).Update("role_id", roleID).Error; err != nil {
		return fmt.Errorf("memperbarui role anggota: %w", err)
	}
	return nil
}

func (r *ManagementRepository) FindAssignmentByUserRole(ctx context.Context, tx *gorm.DB, userID, asramaID, roleID uuid.UUID) (*UserRole, error) {
	var assignment UserRole
	result := r.conn(tx).WithContext(ctx).Where(&UserRole{UserID: userID, AsramaID: &asramaID, RoleID: roleID}).Limit(1).Find(&assignment)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca anggota role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &assignment, nil
}

func (r *ManagementRepository) DeleteAssignment(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where(&UserRole{ID: id}).Delete(&UserRole{}).Error; err != nil {
		return fmt.Errorf("menghapus keanggotaan: %w", err)
	}
	return nil
}
