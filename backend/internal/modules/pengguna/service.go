package pengguna

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	repo *Repository
	now  func() time.Time
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db:   db,
		repo: NewRepository(db),
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = defaultPage
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}
	return page, perPage
}

func normalizeFilter(filter Filter) (Filter, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.TrimSpace(filter.Q)
	if utf8.RuneCountInString(filter.Q) > 100 {
		return Filter{}, &ValidationError{Field: "q", Message: "Pencarian maksimal 100 karakter."}
	}
	asramaRaw := strings.TrimSpace(filter.AsramaID)
	if asramaRaw != "" {
		parsed, err := uuid.Parse(asramaRaw)
		if err != nil {
			return Filter{}, &ValidationError{Field: "asrama_id", Message: "Asrama ID harus berupa UUID yang valid."}
		}
		filter.AsramaID = parsed.String()
	}
	roleRaw := strings.TrimSpace(filter.RoleID)
	if roleRaw != "" {
		parsed, err := uuid.Parse(roleRaw)
		if err != nil {
			return Filter{}, &ValidationError{Field: "role_id", Message: "Role ID harus berupa UUID yang valid."}
		}
		filter.RoleID = parsed.String()
	}
	return filter, nil
}

type userInput struct {
	Nama          string
	Email         string
	NoHP          string
	JenisKelamin  string
	AsalDaerah    string
	StatusPelajar string
}

func validateCreate(req CreateRequest) (userInput, error) {
	input := userInput{
		Nama:          strings.TrimSpace(req.Nama),
		Email:         strings.ToLower(strings.TrimSpace(req.Email)),
		NoHP:          strings.TrimSpace(req.NoHP),
		JenisKelamin:  strings.ToUpper(strings.TrimSpace(req.JenisKelamin)),
		AsalDaerah:    strings.TrimSpace(req.AsalDaerah),
		StatusPelajar: strings.TrimSpace(req.StatusPelajar),
	}
	if input.Nama == "" {
		return userInput{}, &ValidationError{Field: "nama", Message: "Nama wajib diisi."}
	}
	if utf8.RuneCountInString(input.Nama) > maxNamaLength {
		return userInput{}, &ValidationError{Field: "nama", Message: "Nama maksimal 120 karakter."}
	}
	if input.Email == "" {
		return userInput{}, &ValidationError{Field: "email", Message: "Email wajib diisi."}
	}
	if utf8.RuneCountInString(input.Email) > maxEmailLength || !validEmail(input.Email) {
		return userInput{}, &ValidationError{Field: "email", Message: "Format email tidak valid."}
	}
	if utf8.RuneCountInString(input.NoHP) > maxNoHPLength {
		return userInput{}, &ValidationError{Field: "no_hp", Message: "No HP maksimal 30 karakter."}
	}
	if input.JenisKelamin != "" && input.JenisKelamin != "L" && input.JenisKelamin != "P" {
		return userInput{}, &ValidationError{Field: "jenis_kelamin", Message: "Jenis kelamin harus L atau P."}
	}
	if utf8.RuneCountInString(input.AsalDaerah) > maxAsalLength {
		return userInput{}, &ValidationError{Field: "asal_daerah", Message: "Asal daerah maksimal 100 karakter."}
	}
	if input.StatusPelajar == "" {
		input.StatusPelajar = statusPelajarDefault
	}
	if !validStatusPelajar(input.StatusPelajar) {
		return userInput{}, &ValidationError{Field: "status_pelajar", Message: "Status pelajar tidak valid."}
	}
	return input, nil
}

func validEmail(email string) bool {
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return false
	}
	return strings.Contains(email, "@")
}

func validStatusPelajar(status string) bool {
	return status == "pelajar" || status == "mahasiswa" || status == statusPelajarDefault
}

func toMembershipResponse(assignment rbac.UserRole) MembershipResponse {
	response := MembershipResponse{RoleID: assignment.RoleID}
	if assignment.AsramaID != nil {
		response.AsramaID = assignment.AsramaID
		if assignment.Asrama != nil {
			response.AsramaNama = assignment.Asrama.Nama
		}
	}
	if assignment.Role != nil {
		response.RoleNama = assignment.Role.Nama
		response.RoleSlug = assignment.Role.Slug
	}
	return response
}

func toResponse(user *auth.User, memberships []rbac.UserRole) Response {
	response := Response{
		ID: user.ID, Nama: user.Nama, Email: user.Email, NoHP: user.NoHP,
		JenisKelamin: user.JenisKelamin, AsalDaerah: user.AsalDaerah,
		StatusPelajar: user.StatusPelajar, IsActive: user.IsActive,
		Keanggotaan: make([]MembershipResponse, 0, len(memberships)),
		CreatedAt:   user.CreatedAt, UpdatedAt: user.UpdatedAt,
	}
	for i := range memberships {
		assignment := memberships[i]
		response.Keanggotaan = append(response.Keanggotaan, toMembershipResponse(assignment))
		if assignment.AsramaID == nil && assignment.Role != nil &&
			assignment.Role.AsramaID == nil && assignment.Role.Slug == rbac.SuperAdminRoleSlug && assignment.Role.IsLocked {
			response.IsSuperAdmin = true
		}
	}
	return response
}

func (s *Service) List(ctx context.Context, filter Filter) (ListResponse, error) {
	normalized, err := normalizeFilter(filter)
	if err != nil {
		return ListResponse{}, err
	}
	repoFilter := repoFilter{
		Q:        normalized.Q,
		IsActive: normalized.IsActive,
		Page:     normalized.Page,
		PerPage:  normalized.PerPage,
	}
	if normalized.AsramaID != "" {
		parsed, _ := uuid.Parse(normalized.AsramaID)
		repoFilter.AsramaID = &parsed
	}
	if normalized.RoleID != "" {
		parsed, _ := uuid.Parse(normalized.RoleID)
		repoFilter.RoleID = &parsed
	}
	list, total, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		return ListResponse{}, err
	}
	ids := make([]uuid.UUID, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].ID)
	}
	assignments, err := s.repo.ListMemberships(ctx, ids)
	if err != nil {
		return ListResponse{}, err
	}
	byUser := make(map[uuid.UUID][]rbac.UserRole, len(ids))
	for i := range assignments {
		byUser[assignments[i].UserID] = append(byUser[assignments[i].UserID], assignments[i])
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: normalized.Page, PerPage: normalized.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toResponse(&list[i], byUser[list[i].ID]))
	}
	return response, nil
}

func (s *Service) Create(ctx context.Context, actorID uuid.UUID, req CreateRequest) (CreateResponse, error) {
	input, err := validateCreate(req)
	if err != nil {
		return CreateResponse{}, err
	}
	temporaryPassword, err := generateTemporaryPassword()
	if err != nil {
		return CreateResponse{}, err
	}
	passwordHash, err := auth.HashPassword(temporaryPassword)
	if err != nil {
		return CreateResponse{}, err
	}
	now := s.now().UTC()
	var created auth.User
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, findErr := s.repo.FindUserByEmail(ctx, tx, input.Email)
		if findErr != nil {
			return findErr
		}
		if existing != nil {
			return ErrEmailTaken
		}
		created = auth.User{
			ID: uuid.New(), Nama: input.Nama, Email: input.Email, PasswordHash: passwordHash,
			NoHP: input.NoHP, JenisKelamin: input.JenisKelamin, AsalDaerah: input.AsalDaerah,
			StatusPelajar: input.StatusPelajar, IsActive: true, CreatedAt: now, UpdatedAt: now,
		}
		if createErr := s.repo.CreateUser(ctx, tx, &created); createErr != nil {
			if errors.Is(createErr, gorm.ErrDuplicatedKey) {
				return ErrEmailTaken
			}
			return createErr
		}
		return audit.Record(ctx, tx, audit.Event{
			UserID: &actorID, Aksi: "pengguna.create", Entitas: auditEntityPengguna, EntitasID: &created.ID,
			Detail: map[string]any{"is_active": true},
		})
	})
	if err != nil {
		return CreateResponse{}, err
	}
	return CreateResponse{
		Response:          toResponse(&created, nil),
		PasswordSementara: temporaryPassword,
	}, nil
}

func (s *Service) ResetPassword(ctx context.Context, actorID, id uuid.UUID) (ResetPasswordResponse, error) {
	var temporaryPassword string
	var revoked int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, findErr := s.repo.FindUserByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if user == nil {
			return ErrNotFound
		}
		generated, genErr := generateTemporaryPassword()
		if genErr != nil {
			return genErr
		}
		passwordHash, hashErr := auth.HashPassword(generated)
		if hashErr != nil {
			return hashErr
		}
		temporaryPassword = generated
		now := s.now().UTC()
		if updateErr := s.repo.UpdatePassword(ctx, tx, id, passwordHash, now); updateErr != nil {
			return updateErr
		}
		revokedCount, revokeErr := s.repo.RevokeAllSessions(ctx, tx, id, now)
		if revokeErr != nil {
			return revokeErr
		}
		revoked = revokedCount
		return audit.Record(ctx, tx, audit.Event{
			UserID: &actorID, Aksi: "pengguna.reset_password", Entitas: auditEntityPengguna, EntitasID: &id,
			Detail: map[string]any{"revoked_sessions": revoked},
		})
	})
	if err != nil {
		return ResetPasswordResponse{}, err
	}
	return ResetPasswordResponse{ID: id, PasswordSementara: temporaryPassword, RevokedSessions: revoked}, nil
}

func (s *Service) SetActive(ctx context.Context, actorID, id uuid.UUID, active bool) (*Response, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, findErr := s.repo.FindUserByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if user == nil {
			return ErrNotFound
		}
		if !active && user.IsActive {
			isSuper, roleErr := s.repo.IsSuperAdminRole(ctx, tx, id)
			if roleErr != nil {
				return roleErr
			}
			if isSuper {
				if _, lockErr := s.repo.LockSuperAdminRole(ctx, tx); lockErr != nil {
					return lockErr
				}
				activeSupers, countErr := s.repo.CountActiveSuperAdmins(ctx, tx)
				if countErr != nil {
					return countErr
				}
				if activeSupers <= 1 {
					return ErrLastSuperAdmin
				}
			}
		}
		now := s.now().UTC()
		if updateErr := s.repo.UpdateFields(ctx, tx, id, map[string]any{
			"is_active": active, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		revoked := int64(0)
		if !active {
			revokedCount, revokeErr := s.repo.RevokeAllSessions(ctx, tx, id, now)
			if revokeErr != nil {
				return revokeErr
			}
			revoked = revokedCount
		}
		aksi := "pengguna.aktif"
		detail := map[string]any{"is_active": true}
		if !active {
			aksi = "pengguna.nonaktif"
			detail = map[string]any{"revoked_sessions": revoked}
		}
		return audit.Record(ctx, tx, audit.Event{
			UserID: &actorID, Aksi: aksi, Entitas: auditEntityPengguna, EntitasID: &id, Detail: detail,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.getResponse(ctx, id)
}

func (s *Service) RevokeSessions(ctx context.Context, actorID, id uuid.UUID) (RevokeSessionsResponse, error) {
	var revoked int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, findErr := s.repo.FindUserByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if user == nil {
			return ErrNotFound
		}
		revokedCount, revokeErr := s.repo.RevokeAllSessions(ctx, tx, id, s.now().UTC())
		if revokeErr != nil {
			return revokeErr
		}
		revoked = revokedCount
		return audit.Record(ctx, tx, audit.Event{
			UserID: &actorID, Aksi: "pengguna.revoke_sessions", Entitas: auditEntityPengguna, EntitasID: &id,
			Detail: map[string]any{"revoked_sessions": revoked},
		})
	})
	if err != nil {
		return RevokeSessionsResponse{}, err
	}
	return RevokeSessionsResponse{ID: id, RevokedSessions: revoked}, nil
}

func (s *Service) getResponse(ctx context.Context, id uuid.UUID) (*Response, error) {
	user, err := s.repo.FindUserByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}
	assignments, err := s.repo.ListMemberships(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}
	response := toResponse(user, assignments)
	return &response, nil
}
