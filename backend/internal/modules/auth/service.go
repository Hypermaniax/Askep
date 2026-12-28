package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/config"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	statusPelajarDefault = "lainnya"
	authEntity           = "auth"
)

var (
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrNotFound           = errors.New("data tidak ditemukan")
	ErrRateLimited        = errors.New("terlalu banyak percobaan masuk")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type SuperAdminChecker interface {
	IsSuperAdmin(ctx context.Context, userID uuid.UUID) (bool, error)
}

type Service struct {
	cfg     config.Config
	db      *gorm.DB
	repo    *Repository
	tokens  *TokenManager
	access  SuperAdminChecker
	limiter *loginLimiter
	now     func() time.Time
}

type LoginResult struct {
	User      UserResponse
	Token     string
	ExpiresAt time.Time
}

func NewService(cfg config.Config, db *gorm.DB, access SuperAdminChecker) *Service {
	service := &Service{
		cfg:    cfg,
		db:     db,
		repo:   NewRepository(db),
		tokens: NewTokenManager(cfg.JWTSecret, cfg.JWTTTL),
		access: access,
		now:    func() time.Time { return time.Now().UTC() },
	}
	service.limiter = newLoginLimiter(defaultLoginAttempts, defaultLoginWindow, func() time.Time {
		return service.now()
	})
	return service
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*UserResponse, error) {
	email := normalizeEmail(req.Email)
	nama := strings.TrimSpace(req.Nama)
	if email == "" {
		return nil, &ValidationError{Field: "email", Message: "Email wajib diisi."}
	}
	if nama == "" {
		return nil, &ValidationError{Field: "nama", Message: "Nama wajib diisi."}
	}
	if len(req.Password) < 8 {
		return nil, &ValidationError{Field: "password", Message: "Password minimal 8 karakter."}
	}

	existing, err := s.repo.FindUserByEmail(ctx, s.db, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	statusPelajar := strings.TrimSpace(req.StatusPelajar)
	if statusPelajar == "" {
		statusPelajar = statusPelajarDefault
	}
	jenisKelamin := strings.ToUpper(strings.TrimSpace(req.JenisKelamin))
	if jenisKelamin != "" && jenisKelamin != "L" && jenisKelamin != "P" {
		return nil, &ValidationError{Field: "jenis_kelamin", Message: "Jenis kelamin harus L atau P."}
	}
	if !validStatusPelajar(statusPelajar) {
		return nil, &ValidationError{Field: "status_pelajar", Message: "Status pelajar tidak valid."}
	}

	user := User{
		ID:            uuid.New(),
		Nama:          nama,
		Email:         email,
		PasswordHash:  passwordHash,
		NoHP:          strings.TrimSpace(req.NoHP),
		JenisKelamin:  jenisKelamin,
		AsalDaerah:    strings.TrimSpace(req.AsalDaerah),
		StatusPelajar: statusPelajar,
		IsActive:      true,
	}
	if err := s.repo.CreateUser(ctx, s.db, &user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	response := toUserResponse(&user, false)
	return &response, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest, clientIP string) (*LoginResult, error) {
	email := normalizeEmail(req.Email)
	key := clientIP + "|" + email
	if allowed, _ := s.limiter.allow(key); !allowed {
		return nil, ErrRateLimited
	}

	user, err := s.repo.FindUserByEmail(ctx, s.db, email)
	if err != nil {
		return nil, err
	}

	valid := false
	if user != nil {
		passwordValid, verifyErr := VerifyPassword(req.Password, user.PasswordHash)
		if verifyErr != nil {
			return nil, fmt.Errorf("memverifikasi password: %w", verifyErr)
		}
		valid = passwordValid && user.IsActive
	}
	if !valid {
		var userID *uuid.UUID
		if user != nil {
			userID = &user.ID
		}
		if auditErr := audit.Record(ctx, s.db, audit.Event{
			UserID:  userID,
			Aksi:    audit.ActionLogin,
			Entitas: authEntity,
			Detail:  map[string]any{"success": false},
		}); auditErr != nil {
			return nil, fmt.Errorf("mencatat audit login gagal: %w", auditErr)
		}
		return nil, ErrInvalidCredentials
	}

	isSuperAdmin, err := s.isSuperAdmin(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var result LoginResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		session := Session{
			ID:        uuid.New(),
			UserID:    user.ID,
			CreatedAt: now,
		}
		token, expiresAt, issueErr := s.tokens.Issue(user.ID, session.ID, now)
		if issueErr != nil {
			return issueErr
		}
		session.ExpiresAt = expiresAt
		if createErr := s.repo.CreateSession(ctx, tx, &session); createErr != nil {
			return createErr
		}
		if auditErr := audit.Record(ctx, tx, audit.Event{
			UserID:  &user.ID,
			Aksi:    audit.ActionLogin,
			Entitas: authEntity,
			Detail:  map[string]any{"success": true},
		}); auditErr != nil {
			return auditErr
		}
		result = LoginResult{
			User:      toUserResponse(user, isSuperAdmin),
			Token:     token,
			ExpiresAt: expiresAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) Authenticate(ctx context.Context, tokenString string) (middleware.Principal, error) {
	claims, err := s.tokens.Parse(tokenString, s.now())
	if err != nil {
		return middleware.Principal{}, middleware.ErrUnauthenticated
	}

	session, err := s.repo.FindSessionByID(ctx, s.db, claims.SessionID)
	if err != nil {
		return middleware.Principal{}, err
	}
	now := s.now()
	if session == nil || session.UserID != claims.UserID || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return middleware.Principal{}, middleware.ErrUnauthenticated
	}

	user, err := s.repo.FindUserByID(ctx, s.db, claims.UserID)
	if err != nil {
		return middleware.Principal{}, err
	}
	if user == nil || !user.IsActive {
		return middleware.Principal{}, middleware.ErrUnauthenticated
	}

	isSuperAdmin, err := s.isSuperAdmin(ctx, claims.UserID)
	if err != nil {
		return middleware.Principal{}, err
	}
	return middleware.Principal{
		UserID:       claims.UserID,
		SessionID:    claims.SessionID,
		IsSuperAdmin: isSuperAdmin,
	}, nil
}

func (s *Service) Logout(ctx context.Context, userID, sessionID uuid.UUID) error {
	now := s.now()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.RevokeSession(ctx, tx, sessionID, userID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			UserID:  &userID,
			Aksi:    audit.ActionLogout,
			Entitas: authEntity,
			Detail:  map[string]any{"success": true},
		})
	})
}

func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.FindUserByID(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}
	isSuperAdmin, err := s.isSuperAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	response := toUserResponse(user, isSuperAdmin)
	return &response, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateProfileRequest) (*UserResponse, error) {
	user, err := s.repo.FindUserByID(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}

	updates := make(map[string]any)
	if req.Nama != nil {
		nama := strings.TrimSpace(*req.Nama)
		if nama == "" {
			return nil, &ValidationError{Field: "nama", Message: "Nama wajib diisi."}
		}
		updates["nama"] = nama
	}
	if req.NoHP != nil {
		updates["no_hp"] = strings.TrimSpace(*req.NoHP)
	}
	if req.JenisKelamin != nil {
		jenisKelamin := strings.ToUpper(strings.TrimSpace(*req.JenisKelamin))
		if jenisKelamin != "" && jenisKelamin != "L" && jenisKelamin != "P" {
			return nil, &ValidationError{Field: "jenis_kelamin", Message: "Jenis kelamin harus L atau P."}
		}
		updates["jenis_kelamin"] = jenisKelamin
	}
	if req.AsalDaerah != nil {
		updates["asal_daerah"] = strings.TrimSpace(*req.AsalDaerah)
	}
	if req.StatusPelajar != nil {
		statusPelajar := strings.TrimSpace(*req.StatusPelajar)
		if statusPelajar != "" && !validStatusPelajar(statusPelajar) {
			return nil, &ValidationError{Field: "status_pelajar", Message: "Status pelajar tidak valid."}
		}
		if statusPelajar == "" {
			statusPelajar = statusPelajarDefault
		}
		updates["status_pelajar"] = statusPelajar
	}

	if len(updates) > 0 {
		now := s.now()
		updates["updated_at"] = now
		if err := s.repo.UpdateUserFields(ctx, s.db, userID, updates); err != nil {
			return nil, err
		}
		user, err = s.repo.FindUserByID(ctx, s.db, userID)
		if err != nil {
			return nil, err
		}
		if user == nil {
			return nil, ErrNotFound
		}
	}

	isSuperAdmin, err := s.isSuperAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	response := toUserResponse(user, isSuperAdmin)
	return &response, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, req ChangePasswordRequest) error {
	user, err := s.repo.FindUserByID(ctx, s.db, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrNotFound
	}

	valid, err := VerifyPassword(req.CurrentPassword, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("memverifikasi password saat ini: %w", err)
	}
	if !valid {
		return &ValidationError{Field: "current_password", Message: "Password saat ini salah."}
	}
	if req.NewPassword == req.CurrentPassword {
		return &ValidationError{Field: "new_password", Message: "Password baru harus berbeda dari password saat ini."}
	}
	if len(req.NewPassword) < 8 {
		return &ValidationError{Field: "new_password", Message: "Password baru minimal 8 karakter."}
	}

	passwordHash, err := HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	now := s.now()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdatePassword(ctx, tx, userID, passwordHash, now); err != nil {
			return err
		}
		if err := s.repo.RevokeAllSessions(ctx, tx, userID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			UserID:  &userID,
			Aksi:    audit.ActionPasswordChange,
			Entitas: authEntity,
			Detail:  map[string]any{"success": true},
		})
	})
}

func (s *Service) isSuperAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.access == nil {
		return false, nil
	}
	isSuperAdmin, err := s.access.IsSuperAdmin(ctx, userID)
	if err != nil {
		slog.Error("gagal memeriksa peran super admin")
		return false, err
	}
	return isSuperAdmin, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validStatusPelajar(status string) bool {
	return status == "pelajar" || status == "mahasiswa" || status == statusPelajarDefault
}
