package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *Repository) FindUserByEmail(ctx context.Context, tx *gorm.DB, email string) (*User, error) {
	var user User
	result := r.conn(tx).WithContext(ctx).Where(&User{Email: email}).Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna berdasarkan email: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) FindUserByID(ctx context.Context, tx *gorm.DB, userID uuid.UUID) (*User, error) {
	var user User
	result := r.conn(tx).WithContext(ctx).Where(&User{ID: userID}).Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) CreateUser(ctx context.Context, tx *gorm.DB, user *User) error {
	if err := r.conn(tx).WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("membuat pengguna: %w", err)
	}
	return nil
}

func (r *Repository) UpdateUserFields(ctx context.Context, tx *gorm.DB, userID uuid.UUID, fields map[string]any) error {
	result := r.conn(tx).WithContext(ctx).Model(&User{}).Where(&User{ID: userID}).Updates(fields)
	if result.Error != nil {
		return fmt.Errorf("memperbarui profil pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) UpdatePassword(ctx context.Context, tx *gorm.DB, userID uuid.UUID, passwordHash string, updatedAt time.Time) error {
	result := r.conn(tx).WithContext(ctx).Model(&User{}).Where(&User{ID: userID}).Updates(map[string]any{
		"password_hash": passwordHash,
		"updated_at":    updatedAt,
	})
	if result.Error != nil {
		return fmt.Errorf("memperbarui password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) CreateSession(ctx context.Context, tx *gorm.DB, session *Session) error {
	if err := r.conn(tx).WithContext(ctx).Create(session).Error; err != nil {
		return fmt.Errorf("membuat sesi: %w", err)
	}
	return nil
}

func (r *Repository) FindSessionByID(ctx context.Context, tx *gorm.DB, sessionID uuid.UUID) (*Session, error) {
	var session Session
	result := r.conn(tx).WithContext(ctx).Where(&Session{ID: sessionID}).Limit(1).Find(&session)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca sesi: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &session, nil
}

func (r *Repository) RevokeSession(ctx context.Context, tx *gorm.DB, sessionID, userID uuid.UUID, revokedAt time.Time) error {
	result := r.conn(tx).WithContext(ctx).Model(&Session{}).
		Where(&Session{ID: sessionID, UserID: userID}).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return fmt.Errorf("mencabut sesi: %w", result.Error)
	}
	return nil
}

func (r *Repository) RevokeAllSessions(ctx context.Context, tx *gorm.DB, userID uuid.UUID, revokedAt time.Time) error {
	result := r.conn(tx).WithContext(ctx).Model(&Session{}).
		Where(&Session{UserID: userID}).
		Where(map[string]any{"revoked_at": nil}).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return fmt.Errorf("mencabut semua sesi: %w", result.Error)
	}
	return nil
}
