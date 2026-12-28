package rbac

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

const SuperAdminRoleSlug = "super_admin"

type Menu struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	ParentID  *uuid.UUID `gorm:"type:uuid;index"`
	Parent    *Menu      `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Kode      string     `gorm:"size:80;uniqueIndex;not null"`
	Label     string     `gorm:"size:120;not null"`
	Path      *string    `gorm:"size:200"`
	Ikon      *string    `gorm:"size:60"`
	Urutan    int        `gorm:"not null;default:0"`
	IsActive  bool       `gorm:"not null;default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Menu) TableName() string {
	return "menus"
}

type Role struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID  *uuid.UUID     `gorm:"type:uuid;index;uniqueIndex:idx_roles_asrama_nama,where:asrama_id IS NOT NULL;uniqueIndex:idx_roles_asrama_slug,where:asrama_id IS NOT NULL"`
	Asrama    *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nama      string         `gorm:"size:80;not null;uniqueIndex:idx_roles_asrama_nama,where:asrama_id IS NOT NULL;uniqueIndex:idx_roles_global_nama,where:asrama_id IS NULL"`
	Slug      string         `gorm:"size:80;not null;uniqueIndex:idx_roles_asrama_slug,where:asrama_id IS NOT NULL;uniqueIndex:idx_roles_global_slug,where:asrama_id IS NULL"`
	Deskripsi string         `gorm:"type:text"`
	IsLocked  bool           `gorm:"not null;default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Role) TableName() string {
	return "roles"
}

type RoleMenu struct {
	RoleID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role      *Role     `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	MenuID    uuid.UUID `gorm:"type:uuid;primaryKey;index"`
	Menu      *Menu     `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CanView   bool      `gorm:"not null;default:false"`
	CanManage bool      `gorm:"not null;default:false"`
	CanImport bool      `gorm:"not null;default:false"`
	CanExport bool      `gorm:"not null;default:false"`
}

func (RoleMenu) TableName() string {
	return "role_menus"
}

type UserRole struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_user_roles_user_asrama,where:asrama_id IS NOT NULL;uniqueIndex:idx_user_roles_global_user,where:asrama_id IS NULL"`
	User      *auth.User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	AsramaID  *uuid.UUID     `gorm:"type:uuid;index;uniqueIndex:idx_user_roles_user_asrama,where:asrama_id IS NOT NULL"`
	Asrama    *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	RoleID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Role      *Role          `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt time.Time
}

func (UserRole) TableName() string {
	return "user_roles"
}
