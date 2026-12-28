package middleware

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const SessionCookieName = "askep_session"

const (
	AksiView            = "view"
	AksiManage          = "manage"
	AksiImport          = "import"
	AksiExport          = "export"
	contextKeyPrincipal = "auth.principal"
	contextKeyAsrama    = "auth.asrama"
)

var ErrUnauthenticated = errors.New("sesi tidak valid atau telah berakhir")

type Principal struct {
	UserID       uuid.UUID
	SessionID    uuid.UUID
	IsSuperAdmin bool
}

type AsramaContext struct {
	UserID       uuid.UUID
	AsramaID     *uuid.UUID
	IsSuperAdmin bool
	RoleID       *uuid.UUID
	AllAsrama    bool
}

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (Principal, error)
}

type AsramaResolver interface {
	ResolveAsrama(ctx context.Context, userID uuid.UUID, isSuperAdmin bool, asramaID uuid.UUID) (AsramaContext, bool, error)
}

type PermissionChecker interface {
	CheckPermission(ctx context.Context, asramaContext AsramaContext, menuKode, aksi string) (bool, error)
}

func SetPrincipal(c *gin.Context, principal Principal) {
	c.Set(contextKeyPrincipal, principal)
}

func PrincipalFromContext(c *gin.Context) (Principal, bool) {
	value, ok := c.Get(contextKeyPrincipal)
	if !ok {
		return Principal{}, false
	}
	principal, ok := value.(Principal)
	return principal, ok
}

func SetAsramaContext(c *gin.Context, asramaContext AsramaContext) {
	c.Set(contextKeyAsrama, asramaContext)
}

func AsramaContextFromContext(c *gin.Context) (AsramaContext, bool) {
	value, ok := c.Get(contextKeyAsrama)
	if !ok {
		return AsramaContext{}, false
	}
	asramaContext, ok := value.(AsramaContext)
	return asramaContext, ok
}
