package rbac

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultPengelolaSlug = "pengelola"
	defaultWargaSlug     = "warga"
	auditEntityRole      = "role"
	auditEntityMenu      = "menu"
	auditEntityMember    = "user_role"
)

var (
	ErrRoleNotFound     = errors.New("role tidak ditemukan")
	ErrRoleLocked       = errors.New("role terkunci")
	ErrRoleInUse        = errors.New("role masih digunakan")
	ErrAsramaRequired   = errors.New("asrama aktif wajib dipilih")
	ErrManageForbidden  = errors.New("aksi tidak diizinkan")
	ErrInvalidRoleInput = errors.New("data role tidak valid")
	ErrInvalidMenuGrant = errors.New("hibah menu tidak valid")
	ErrMemberNotFound   = errors.New("anggota tidak ditemukan")
	ErrUserNotFound     = errors.New("pengguna tidak ditemukan")
	ErrMenuNotFound     = errors.New("menu tidak ditemukan")
	slugPattern         = regexp.MustCompile(`^[a-z0-9_]+$`)
)

var (
	defaultWargaMenuKode = map[string]struct{}{
		"dashboard": {}, "keuangan.tagihan": {}, "pengumuman": {}, "absensi_kegiatan": {},
		"pelanggaran": {}, "struktur_organisasi": {}, "peminjaman_area": {}, "profil": {},
	}
	defaultCalonMenuKode = map[string]struct{}{"dashboard": {}, "pendaftaran": {}, "profil": {}}
)

func (s *AccessService) ListMenus(ctx context.Context) ([]MenuResponse, error) {
	menus, err := s.admin.ListMenus(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]MenuResponse, 0, len(menus))
	for i := range menus {
		result = append(result, toMenuResponse(&menus[i]))
	}
	return result, nil
}

func (s *AccessService) SetMenuActive(ctx context.Context, ac middleware.AsramaContext, menuID uuid.UUID, active bool) (*MenuResponse, error) {
	if err := requireActiveAsrama(ac); err != nil {
		return nil, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		menu, err := s.admin.FindMenuByID(ctx, tx, menuID)
		if err != nil {
			return err
		}
		if menu == nil {
			return ErrMenuNotFound
		}
		if err := s.admin.UpdateMenuActive(ctx, tx, menuID, active); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			AsramaID: ac.AsramaID, UserID: &ac.UserID, Aksi: "menu.update_active",
			Entitas: auditEntityMenu, EntitasID: &menuID, Detail: map[string]any{"kode": menu.Kode, "is_active": active},
		}); err != nil {
			return err
		}
		menu.IsActive = active
		return nil
	})
	if err != nil {
		return nil, err
	}
	menu, err := s.admin.FindMenuByID(ctx, nil, menuID)
	if err != nil || menu == nil {
		return nil, err
	}
	response := toMenuResponse(menu)
	return &response, nil
}

func (s *AccessService) ListRoles(ctx context.Context, ac middleware.AsramaContext, asramaID uuid.UUID) ([]RoleResponse, error) {
	if !ac.IsSuperAdmin && (ac.AsramaID == nil || *ac.AsramaID != asramaID) {
		return nil, ErrManageForbidden
	}
	roles, err := s.admin.ListRoles(ctx, asramaID)
	if err != nil {
		return nil, err
	}
	result := make([]RoleResponse, 0, len(roles))
	for i := range roles {
		result = append(result, toRoleResponse(&roles[i]))
	}
	return result, nil
}

func (s *AccessService) CreateRole(ctx context.Context, ac middleware.AsramaContext, asramaID uuid.UUID, req CreateRoleRequest) (*RoleResponse, error) {
	target, err := requireTargetAsrama(ac, asramaID)
	if err != nil {
		return nil, err
	}
	req.Nama = strings.TrimSpace(req.Nama)
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	if req.Nama == "" || !slugPattern.MatchString(req.Slug) {
		return nil, ErrInvalidRoleInput
	}

	var created Role
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := s.admin.FindRoleBySlug(ctx, tx, target, req.Slug)
		if err != nil {
			return err
		}
		if existing != nil {
			return ErrRoleInUse
		}
		existingName, err := s.admin.FindRoleByName(ctx, tx, target, req.Nama)
		if err != nil {
			return err
		}
		if existingName != nil {
			return ErrRoleInUse
		}
		now := time.Now().UTC()
		created = Role{
			ID: uuid.New(), AsramaID: &target, Nama: req.Nama, Slug: req.Slug,
			Deskripsi: strings.TrimSpace(req.Deskripsi), CreatedAt: now, UpdatedAt: now,
		}
		if err := s.admin.CreateRole(ctx, tx, &created); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &target, UserID: &ac.UserID, Aksi: "role.create",
			Entitas: auditEntityRole, EntitasID: &created.ID, Detail: map[string]any{"slug": created.Slug},
		})
	})
	if err != nil {
		return nil, err
	}
	response := toRoleResponse(&created)
	return &response, nil
}

func (s *AccessService) UpdateRole(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID, req UpdateRoleRequest) (*RoleResponse, error) {
	role, err := s.requireRole(ctx, ac, roleID, true)
	if err != nil {
		return nil, err
	}
	updates := make(map[string]any)
	if req.Nama != nil {
		nama := strings.TrimSpace(*req.Nama)
		if nama == "" {
			return nil, ErrInvalidRoleInput
		}
		updates["nama"] = nama
	}
	if req.Slug != nil {
		slug := strings.ToLower(strings.TrimSpace(*req.Slug))
		if !slugPattern.MatchString(slug) {
			return nil, ErrInvalidRoleInput
		}
		updates["slug"] = slug
	}
	if req.Deskripsi != nil {
		updates["deskripsi"] = strings.TrimSpace(*req.Deskripsi)
	}
	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if slug, ok := updates["slug"].(string); ok {
				existing, findErr := s.admin.FindRoleBySlug(ctx, tx, *role.AsramaID, slug)
				if findErr != nil {
					return findErr
				}
				if existing != nil && existing.ID != roleID {
					return ErrRoleInUse
				}
			}
			if name, ok := updates["nama"].(string); ok {
				existing, findErr := s.admin.FindRoleByName(ctx, tx, *role.AsramaID, name)
				if findErr != nil {
					return findErr
				}
				if existing != nil && existing.ID != roleID {
					return ErrRoleInUse
				}
			}
			if err := s.admin.UpdateRole(ctx, tx, roleID, updates); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: role.AsramaID, UserID: &ac.UserID, Aksi: "role.update",
				Entitas: auditEntityRole, EntitasID: &roleID,
			})
		})
		if err != nil {
			return nil, err
		}
		role, err = s.requireRole(ctx, ac, roleID, false)
		if err != nil {
			return nil, err
		}
	}
	response := toRoleResponse(role)
	return &response, nil
}

func (s *AccessService) DeleteRole(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID) error {
	role, err := s.requireRole(ctx, ac, roleID, true)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		total, err := s.admin.CountAssignmentsByRole(ctx, tx, roleID)
		if err != nil {
			return err
		}
		if total > 0 {
			return ErrRoleInUse
		}
		if err := tx.WithContext(ctx).Where(&RoleMenu{RoleID: roleID}).Delete(&RoleMenu{}).Error; err != nil {
			return err
		}
		if err := s.admin.DeleteRole(ctx, tx, roleID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: role.AsramaID, UserID: &ac.UserID, Aksi: "role.delete",
			Entitas: auditEntityRole, EntitasID: &roleID,
		})
	})
}

func (s *AccessService) GetRoleMenus(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID) (RoleMenusResponse, error) {
	role, err := s.requireRole(ctx, ac, roleID, false)
	if err != nil {
		return RoleMenusResponse{}, err
	}
	menus, err := s.admin.ListMenus(ctx)
	if err != nil {
		return RoleMenusResponse{}, err
	}
	grants, err := s.admin.ListRoleMenus(ctx, roleID)
	if err != nil {
		return RoleMenusResponse{}, err
	}
	byMenu := make(map[uuid.UUID]RoleMenu, len(grants))
	for i := range grants {
		byMenu[grants[i].MenuID] = grants[i]
	}
	items := make([]RoleMenuAccessResponse, 0)
	for i := range menus {
		menu := menus[i]
		if menu.Path == nil || menu.Kode == "pengaturan.pengguna" {
			continue
		}
		grant := byMenu[menu.ID]
		if menu.Kode == "audit" {
			grant.CanManage = false
			grant.CanImport = false
			grant.CanExport = false
		}
		items = append(items, RoleMenuAccessResponse{
			MenuID: menu.ID, Kode: menu.Kode, Label: menu.Label, Path: menu.Path, Ikon: menu.Ikon,
			Urutan: menu.Urutan, IsActive: menu.IsActive,
			CanView: grant.CanView, CanManage: grant.CanManage, CanImport: grant.CanImport, CanExport: grant.CanExport,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Urutan == items[j].Urutan {
			return items[i].Kode < items[j].Kode
		}
		return items[i].Urutan < items[j].Urutan
	})
	return RoleMenusResponse{Role: toRoleResponse(role), Menus: items}, nil
}

func (s *AccessService) ReplaceRoleMenus(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID, req ReplaceRoleMenusRequest) error {
	role, err := s.requireRole(ctx, ac, roleID, true)
	if err != nil {
		return err
	}
	menus, err := s.admin.ListMenus(ctx)
	if err != nil {
		return err
	}
	menuByID := make(map[uuid.UUID]Menu, len(menus))
	for i := range menus {
		menuByID[menus[i].ID] = menus[i]
	}
	seen := make(map[uuid.UUID]struct{}, len(req.Menus))
	grants := make([]RoleMenu, 0, len(req.Menus))
	for _, grant := range req.Menus {
		if _, duplicate := seen[grant.MenuID]; duplicate {
			return ErrInvalidMenuGrant
		}
		seen[grant.MenuID] = struct{}{}
		menu, ok := menuByID[grant.MenuID]
		if !ok || menu.Path == nil || menu.Kode == "pengaturan.pengguna" {
			return ErrInvalidMenuGrant
		}
		if menu.Kode == "audit" && (grant.CanManage || grant.CanImport || grant.CanExport) {
			return ErrInvalidMenuGrant
		}
		grants = append(grants, RoleMenu{
			RoleID: roleID, MenuID: grant.MenuID, CanView: grant.CanView,
			CanManage: grant.CanManage, CanImport: grant.CanImport, CanExport: grant.CanExport,
		})
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.admin.ReplaceRoleMenus(ctx, tx, roleID, grants); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: role.AsramaID, UserID: &ac.UserID, Aksi: "role.update_menus",
			Entitas: auditEntityRole, EntitasID: &roleID, Detail: map[string]any{"jumlah": len(grants)},
		})
	})
}

func (s *AccessService) ListMembers(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID) ([]RoleMemberResponse, error) {
	role, err := s.requireRole(ctx, ac, roleID, false)
	if err != nil {
		return nil, err
	}
	List, err := s.admin.ListMembersByRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	result := make([]RoleMemberResponse, 0, len(List))
	for i := range List {
		assignment := List[i]
		if assignment.User == nil {
			continue
		}
		result = append(result, RoleMemberResponse{
			ID: assignment.ID, UserID: assignment.UserID, Nama: assignment.User.Nama, Email: assignment.User.Email,
			RoleID: assignment.RoleID, RoleNama: role.Nama, RoleSlug: role.Slug,
			CreatedAt: assignment.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return result, nil
}

func (s *AccessService) AssignMember(ctx context.Context, ac middleware.AsramaContext, roleID, userID uuid.UUID) error {
	role, err := s.requireRole(ctx, ac, roleID, true)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := s.admin.FindUserByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		if user == nil || !user.IsActive {
			return ErrUserNotFound
		}
		existing, err := s.admin.FindMembershipByUserAsrama(ctx, tx, userID, *role.AsramaID)
		if err != nil {
			return err
		}
		if existing != nil {
			if err := s.admin.UpdateAssignmentRole(ctx, tx, existing.ID, roleID); err != nil {
				return err
			}
		} else {
			assignment := UserRole{ID: uuid.New(), UserID: userID, AsramaID: role.AsramaID, RoleID: roleID}
			if err := s.admin.CreateAssignment(ctx, tx, &assignment); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: role.AsramaID, UserID: &ac.UserID, Aksi: "user_role.assign",
			Entitas: auditEntityMember, EntitasID: &roleID, Detail: map[string]any{"target_user_id": userID.String()},
		})
	})
}

func (s *AccessService) RemoveMember(ctx context.Context, ac middleware.AsramaContext, roleID, userID uuid.UUID) error {
	role, err := s.requireRole(ctx, ac, roleID, true)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		assignment, err := s.admin.FindAssignmentByUserRole(ctx, tx, userID, *role.AsramaID, roleID)
		if err != nil {
			return err
		}
		if assignment == nil {
			return ErrMemberNotFound
		}
		if err := s.admin.DeleteAssignment(ctx, tx, assignment.ID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: role.AsramaID, UserID: &ac.UserID, Aksi: "user_role.remove",
			Entitas: auditEntityMember, EntitasID: &roleID, Detail: map[string]any{"target_user_id": userID.String()},
		})
	})
}

func (s *AccessService) ListMeMenus(ctx context.Context, userID uuid.UUID, isSuperAdmin bool, asramaID *uuid.UUID) (MeMenusResponse, error) {
	menus, err := s.admin.ListMenus(ctx)
	if err != nil {
		return MeMenusResponse{}, err
	}
	activeMenu := make(map[uuid.UUID]Menu, len(menus))
	for i := range menus {
		if menus[i].IsActive {
			activeMenu[menus[i].ID] = menus[i]
		}
	}

	if asramaID == nil {
		if isSuperAdmin {
			return buildMeMenus(menus, activeMenu, nil, true, nil), nil
		}
		memberships, err := s.repo.ListMemberships(ctx, userID)
		if err != nil {
			return MeMenusResponse{}, err
		}
		for i := range memberships {
			if memberships[i].AsramaID != nil && memberships[i].Asrama != nil && memberships[i].Asrama.IsActive {
				return MeMenusResponse{}, ErrAsramaRequired
			}
		}
		return buildMeMenus(menus, activeMenu, nil, false, defaultCalonMenuKode), nil
	}

	asramaContext, allowed, err := s.ResolveAsrama(ctx, userID, isSuperAdmin, *asramaID)
	if err != nil {
		return MeMenusResponse{}, err
	}
	if !allowed {
		return MeMenusResponse{}, ErrManageForbidden
	}
	if isSuperAdmin {
		response := buildMeMenus(menus, activeMenu, nil, true, nil)
		response.AsramaID = asramaID
		response.AllAsrama = false
		return response, nil
	}
	if asramaContext.RoleID == nil {
		return MeMenusResponse{}, ErrManageForbidden
	}
	grants, err := s.admin.ListRoleMenus(ctx, *asramaContext.RoleID)
	if err != nil {
		return MeMenusResponse{}, err
	}
	allowedMenus := make(map[uuid.UUID]MenuActions, len(grants))
	for i := range grants {
		grant := grants[i]
		if grant.CanView || grant.CanManage || grant.CanImport || grant.CanExport {
			allowedMenus[grant.MenuID] = MenuActions{
				CanView: grant.CanView, CanManage: grant.CanManage, CanImport: grant.CanImport, CanExport: grant.CanExport,
			}
		}
	}
	response := buildMeMenus(menus, activeMenu, allowedMenus, false, nil)
	response.AsramaID = asramaID
	return response, nil
}

func (s *AccessService) ProvisionDefaultRoles(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID) error {
	menus, err := s.admin.ListMenus(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	defaults := []struct {
		nama, slug, deskripsi string
		warga                 bool
	}{
		{nama: "Pengelola", slug: defaultPengelolaSlug, deskripsi: "Pengelola operasional asrama."},
		{nama: "Warga", slug: defaultWargaSlug, deskripsi: "Warga asrama dengan akses baca terbatas.", warga: true},
	}
	for _, def := range defaults {
		existing, findErr := s.admin.FindRoleBySlug(ctx, tx, asramaID, def.slug)
		if findErr != nil {
			return findErr
		}
		if existing != nil {
			continue
		}
		role := Role{
			ID: uuid.New(), AsramaID: &asramaID, Nama: def.nama, Slug: def.slug,
			Deskripsi: def.deskripsi, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.admin.CreateRole(ctx, tx, &role); err != nil {
			return err
		}
		grants := make([]RoleMenu, 0)
		for i := range menus {
			menu := menus[i]
			if menu.Path == nil || menu.Kode == "pengaturan.pengguna" {
				continue
			}
			grant := RoleMenu{RoleID: role.ID, MenuID: menu.ID}
			if def.warga {
				if _, ok := defaultWargaMenuKode[menu.Kode]; ok {
					grant.CanView = true
				} else {
					continue
				}
			} else {
				grant.CanView = true
				if menu.Kode != "audit" {
					grant.CanManage = true
				}
			}
			grants = append(grants, grant)
		}
		if err := s.admin.ReplaceRoleMenus(ctx, tx, role.ID, grants); err != nil {
			return err
		}
	}
	return nil
}

func (s *AccessService) DeleteRolesForAsrama(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID) (bool, error) {
	return s.admin.DeleteRolesForAsrama(ctx, tx, asramaID)
}

func (s *AccessService) requireRole(ctx context.Context, ac middleware.AsramaContext, roleID uuid.UUID, write bool) (*Role, error) {
	role, err := s.admin.FindRoleByID(ctx, nil, roleID)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}
	if role.IsLocked {
		return nil, ErrRoleLocked
	}
	if role.AsramaID == nil {
		return nil, ErrManageForbidden
	}
	if ac.IsSuperAdmin {
		if write {
			if err := requireActiveAsrama(ac); err != nil {
				return nil, err
			}
			if *ac.AsramaID != *role.AsramaID {
				return nil, ErrManageForbidden
			}
		}
		return role, nil
	}
	if ac.AsramaID == nil || *ac.AsramaID != *role.AsramaID {
		return nil, ErrManageForbidden
	}
	return role, nil
}

func requireActiveAsrama(ac middleware.AsramaContext) error {
	if ac.AsramaID == nil || ac.AllAsrama {
		return ErrAsramaRequired
	}
	return nil
}

func requireTargetAsrama(ac middleware.AsramaContext, asramaID uuid.UUID) (uuid.UUID, error) {
	if err := requireActiveAsrama(ac); err != nil {
		return uuid.Nil, err
	}
	if !ac.IsSuperAdmin && *ac.AsramaID != asramaID {
		return uuid.Nil, ErrManageForbidden
	}
	if asramaID == uuid.Nil {
		return uuid.Nil, ErrInvalidRoleInput
	}
	return asramaID, nil
}

func buildMeMenus(all []Menu, active map[uuid.UUID]Menu, grants map[uuid.UUID]MenuActions, super bool, allowedKode map[string]struct{}) MeMenusResponse {
	roots := make([]MeMenuItem, 0)
	groupChildren := make(map[uuid.UUID][]MeMenuItem)

	for i := range all {
		menu := all[i]
		if !menu.IsActive || menu.Path == nil {
			continue
		}
		if allowedKode != nil {
			if _, ok := allowedKode[menu.Kode]; !ok {
				continue
			}
		}
		var actions MenuActions
		if super {
			actions = MenuActions{CanView: true, CanManage: true, CanImport: true, CanExport: true}
		} else if grants != nil {
			found, ok := grants[menu.ID]
			if !ok {
				continue
			}
			actions = found
		} else {
			actions = MenuActions{CanView: true}
		}
		if menu.Kode == "audit" {
			actions = MenuActions{CanView: actions.CanView}
		}
		item := MeMenuItem{
			ID: menu.ID, Kode: menu.Kode, Label: menu.Label, Path: menu.Path, Ikon: menu.Ikon,
			Urutan: menu.Urutan, Aksi: &actions,
		}
		if menu.ParentID == nil {
			roots = append(roots, item)
			continue
		}
		parent, ok := active[*menu.ParentID]
		if !ok || parent.Path != nil {
			continue
		}
		groupChildren[parent.ID] = append(groupChildren[parent.ID], item)
	}

	items := make([]MeMenuItem, 0, len(roots)+len(groupChildren))
	items = append(items, roots...)
	for i := range all {
		menu := all[i]
		if !menu.IsActive || menu.Path != nil {
			continue
		}
		itemsChildren := groupChildren[menu.ID]
		if len(itemsChildren) == 0 {
			continue
		}
		sortMeMenuItems(itemsChildren)
		items = append(items, MeMenuItem{
			ID: menu.ID, Kode: menu.Kode, Label: menu.Label, Ikon: menu.Ikon, Urutan: menu.Urutan, Children: itemsChildren,
		})
	}
	sortMeMenuItems(items)
	return MeMenusResponse{AllAsrama: super && len(roots) >= 0, Menus: items}
}

func sortMeMenuItems(items []MeMenuItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Urutan == items[j].Urutan {
			return items[i].Kode < items[j].Kode
		}
		return items[i].Urutan < items[j].Urutan
	})
}
