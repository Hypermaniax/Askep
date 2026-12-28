package rbac

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *AccessService) AssignWargaRole(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error {
	role, err := s.admin.FindRoleBySlug(ctx, tx, asramaID, defaultWargaSlug)
	if err != nil {
		return err
	}
	if role == nil || role.IsLocked || role.AsramaID == nil || *role.AsramaID != asramaID {
		return ErrRoleNotFound
	}
	existing, err := s.admin.FindMembershipByUserAsrama(ctx, tx, userID, asramaID)
	if err != nil {
		return err
	}
	if existing != nil {
		return s.admin.UpdateAssignmentRole(ctx, tx, existing.ID, role.ID)
	}
	assignment := UserRole{ID: uuid.New(), UserID: userID, AsramaID: &asramaID, RoleID: role.ID}
	return s.admin.CreateAssignment(ctx, tx, &assignment)
}
