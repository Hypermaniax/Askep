package rbac

import "github.com/google/uuid"

type MeAsramaItem struct {
	ID       uuid.UUID  `json:"id"`
	Nama     string     `json:"nama"`
	Jenis    string     `json:"jenis"`
	RoleID   *uuid.UUID `json:"role_id"`
	RoleNama *string    `json:"role_nama"`
	RoleSlug *string    `json:"role_slug"`
}

type MeAsramasResponse struct {
	IsSuperAdmin bool           `json:"is_super_admin"`
	Asramas      []MeAsramaItem `json:"asramas"`
}

type MenuActions struct {
	CanView   bool `json:"can_view"`
	CanManage bool `json:"can_manage"`
	CanImport bool `json:"can_import"`
	CanExport bool `json:"can_export"`
}

type MeMenuItem struct {
	ID       uuid.UUID    `json:"id"`
	Kode     string       `json:"kode"`
	Label    string       `json:"label"`
	Path     *string      `json:"path"`
	Ikon     *string      `json:"ikon"`
	Urutan   int          `json:"urutan"`
	Aksi     *MenuActions `json:"aksi,omitempty"`
	Children []MeMenuItem `json:"children,omitempty"`
}

type MeMenusResponse struct {
	AsramaID  *uuid.UUID   `json:"asrama_id"`
	AllAsrama bool         `json:"all_asrama"`
	Menus     []MeMenuItem `json:"menus"`
}

type MenuResponse struct {
	ID       uuid.UUID  `json:"id"`
	ParentID *uuid.UUID `json:"parent_id"`
	Kode     string     `json:"kode"`
	Label    string     `json:"label"`
	Path     *string    `json:"path"`
	Ikon     *string    `json:"ikon"`
	Urutan   int        `json:"urutan"`
	IsActive bool       `json:"is_active"`
}

type UpdateMenuRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type CreateRoleRequest struct {
	Nama      string `json:"nama" binding:"required,min=1,max=80"`
	Slug      string `json:"slug" binding:"required,min=2,max=80"`
	Deskripsi string `json:"deskripsi" binding:"max=1000"`
}

type UpdateRoleRequest struct {
	Nama      *string `json:"nama" binding:"omitempty,min=1,max=80"`
	Slug      *string `json:"slug" binding:"omitempty,min=2,max=80"`
	Deskripsi *string `json:"deskripsi" binding:"omitempty,max=1000"`
}

type RoleResponse struct {
	ID        uuid.UUID  `json:"id"`
	AsramaID  *uuid.UUID `json:"asrama_id"`
	Nama      string     `json:"nama"`
	Slug      string     `json:"slug"`
	Deskripsi string     `json:"deskripsi"`
	IsLocked  bool       `json:"is_locked"`
}

type RoleMenuGrant struct {
	MenuID    uuid.UUID `json:"menu_id" binding:"required,uuid"`
	CanView   bool      `json:"can_view"`
	CanManage bool      `json:"can_manage"`
	CanImport bool      `json:"can_import"`
	CanExport bool      `json:"can_export"`
}

type ReplaceRoleMenusRequest struct {
	Menus []RoleMenuGrant `json:"menus" binding:"dive"`
}

type RoleMenuAccessResponse struct {
	MenuID    uuid.UUID `json:"menu_id"`
	Kode      string    `json:"kode"`
	Label     string    `json:"label"`
	Path      *string   `json:"path"`
	Ikon      *string   `json:"ikon"`
	Urutan    int       `json:"urutan"`
	IsActive  bool      `json:"is_active"`
	CanView   bool      `json:"can_view"`
	CanManage bool      `json:"can_manage"`
	CanImport bool      `json:"can_import"`
	CanExport bool      `json:"can_export"`
}

type RoleMenusResponse struct {
	Role  RoleResponse             `json:"role"`
	Menus []RoleMenuAccessResponse `json:"menus"`
}

type AssignMemberRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required,uuid"`
}

type RoleMemberResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	RoleID    uuid.UUID `json:"role_id"`
	RoleNama  string    `json:"role_nama"`
	RoleSlug  string    `json:"role_slug"`
	CreatedAt string    `json:"created_at"`
}

func toRoleResponse(role *Role) RoleResponse {
	return RoleResponse{
		ID:        role.ID,
		AsramaID:  role.AsramaID,
		Nama:      role.Nama,
		Slug:      role.Slug,
		Deskripsi: role.Deskripsi,
		IsLocked:  role.IsLocked,
	}
}

func toMenuResponse(menu *Menu) MenuResponse {
	return MenuResponse{
		ID:       menu.ID,
		ParentID: menu.ParentID,
		Kode:     menu.Kode,
		Label:    menu.Label,
		Path:     menu.Path,
		Ikon:     menu.Ikon,
		Urutan:   menu.Urutan,
		IsActive: menu.IsActive,
	}
}
