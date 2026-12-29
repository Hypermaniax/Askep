package rbac

import (
	"context"
	"sort"

	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccessService struct {
	db    *gorm.DB
	repo  *AccessRepository
	admin *ManagementRepository
}

func NewAccessService(db *gorm.DB) *AccessService {
	return &AccessService{db: db, repo: NewAccessRepository(db), admin: NewManagementRepository(db)}
}

func (s *AccessService) IsSuperAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	assignment, err := s.repo.FindGlobalSuperAdmin(ctx, userID)
	if err != nil {
		return false, err
	}
	return isGlobalSuperAdminAssignment(assignment), nil
}

func (s *AccessService) ResolveAsrama(ctx context.Context, userID uuid.UUID, isSuperAdmin bool, asramaID uuid.UUID) (middleware.AsramaContext, bool, error) {
	if isSuperAdmin {
		found, err := s.repo.FindActiveAsrama(ctx, asramaID)
		if err != nil {
			return middleware.AsramaContext{}, false, err
		}
		if found == nil {
			return middleware.AsramaContext{}, false, nil
		}
		return middleware.AsramaContext{
			UserID:       userID,
			AsramaID:     &found.ID,
			IsSuperAdmin: true,
		}, true, nil
	}

	assignment, err := s.repo.FindMembership(ctx, userID, asramaID)
	if err != nil {
		return middleware.AsramaContext{}, false, err
	}
	if assignment == nil || assignment.Asrama == nil || assignment.Role == nil || !assignment.Asrama.IsActive {
		return middleware.AsramaContext{}, false, nil
	}
	if assignment.Role.AsramaID == nil || *assignment.Role.AsramaID != asramaID || assignment.Role.IsLocked {
		return middleware.AsramaContext{}, false, nil
	}

	return middleware.AsramaContext{
		UserID:       userID,
		AsramaID:     &asramaID,
		IsSuperAdmin: false,
		RoleID:       &assignment.Role.ID,
	}, true, nil
}

func (s *AccessService) CheckPermission(ctx context.Context, ac middleware.AsramaContext, menuKode, aksi string) (bool, error) {
	if !validAksi(aksi) {
		return false, nil
	}

	menu, err := s.repo.FindMenuByKode(ctx, menuKode)
	if err != nil {
		return false, err
	}
	if menu == nil || !menu.IsActive || menu.Path == nil {
		return false, nil
	}
	if menuKode == "audit" && aksi != middleware.AksiView {
		return false, nil
	}

	if ac.AllAsrama {
		if !ac.IsSuperAdmin || aksi == middleware.AksiManage || aksi == middleware.AksiImport {
			return false, nil
		}
		return true, nil
	}

	if ac.IsSuperAdmin {
		return true, nil
	}

	if ac.AsramaID == nil || ac.RoleID == nil || ac.UserID == uuid.Nil {
		return false, nil
	}
	if menuKode == "pengaturan.pengguna" {
		return false, nil
	}

	roleMenu, err := s.repo.FindRoleMenu(ctx, *ac.RoleID, menu.ID)
	if err != nil {
		return false, err
	}
	if roleMenu == nil || roleMenu.Role == nil || roleMenu.Role.AsramaID == nil || *roleMenu.Role.AsramaID != *ac.AsramaID || roleMenu.Role.IsLocked {
		return false, nil
	}

	switch aksi {
	case middleware.AksiView:
		return roleMenu.CanView, nil
	case middleware.AksiManage:
		return roleMenu.CanManage, nil
	case middleware.AksiImport:
		return roleMenu.CanImport, nil
	case middleware.AksiExport:
		return roleMenu.CanExport, nil
	default:
		return false, nil
	}
}

func (s *AccessService) ListMeAsramas(ctx context.Context, userID uuid.UUID, isSuperAdmin bool) (MeAsramasResponse, error) {
	response := MeAsramasResponse{
		IsSuperAdmin: isSuperAdmin,
		Asramas:      make([]MeAsramaItem, 0),
	}

	if isSuperAdmin {
		all, err := s.repo.ListActiveAsrama(ctx)
		if err != nil {
			return MeAsramasResponse{}, err
		}
		for _, item := range all {
			response.Asramas = append(response.Asramas, MeAsramaItem{
				ID:    item.ID,
				Nama:  item.Nama,
				Jenis: item.Jenis,
			})
		}
		sortMeAsramas(response.Asramas)
		return response, nil
	}

	memberships, err := s.repo.ListMemberships(ctx, userID)
	if err != nil {
		return MeAsramasResponse{}, err
	}
	for i := range memberships {
		assignment := memberships[i]
		if assignment.AsramaID == nil || assignment.Asrama == nil || assignment.Role == nil || !assignment.Asrama.IsActive {
			continue
		}
		if assignment.Role.AsramaID == nil || *assignment.Role.AsramaID != *assignment.AsramaID || assignment.Role.IsLocked {
			continue
		}
		roleID := assignment.Role.ID
		roleNama := assignment.Role.Nama
		roleSlug := assignment.Role.Slug
		response.Asramas = append(response.Asramas, MeAsramaItem{
			ID:       assignment.Asrama.ID,
			Nama:     assignment.Asrama.Nama,
			Jenis:    assignment.Asrama.Jenis,
			RoleID:   &roleID,
			RoleNama: &roleNama,
			RoleSlug: &roleSlug,
		})
	}
	sortMeAsramas(response.Asramas)
	return response, nil
}

func isGlobalSuperAdminAssignment(assignment *UserRole) bool {
	return assignment != nil &&
		assignment.AsramaID == nil &&
		assignment.Role != nil &&
		assignment.Role.AsramaID == nil &&
		assignment.Role.Slug == SuperAdminRoleSlug &&
		assignment.Role.IsLocked
}

func validAksi(aksi string) bool {
	switch aksi {
	case middleware.AksiView, middleware.AksiManage, middleware.AksiImport, middleware.AksiExport:
		return true
	default:
		return false
	}
}

func sortMeAsramas(items []MeAsramaItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Nama == items[j].Nama {
			return items[i].ID.String() < items[j].ID.String()
		}
		return items[i].Nama < items[j].Nama
	})
}
