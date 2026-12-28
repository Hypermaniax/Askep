package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeAuthenticator struct {
	principal Principal
	err       error
}

func (f fakeAuthenticator) Authenticate(context.Context, string) (Principal, error) {
	return f.principal, f.err
}

type fakeResolver struct {
	result       AsramaContext
	allowed      bool
	err          error
	called       bool
	gotUserID    uuid.UUID
	gotAsramaID  uuid.UUID
	gotSuperUser bool
}

func (f *fakeResolver) ResolveAsrama(_ context.Context, userID uuid.UUID, isSuperAdmin bool, asramaID uuid.UUID) (AsramaContext, bool, error) {
	f.called = true
	f.gotUserID = userID
	f.gotSuperUser = isSuperAdmin
	f.gotAsramaID = asramaID
	return f.result, f.allowed, f.err
}

type fakePermissionChecker struct {
	allowed bool
	err     error
	called  bool
	got     AsramaContext
	gotKode string
	gotAksi string
}

func (f *fakePermissionChecker) CheckPermission(_ context.Context, ac AsramaContext, menuKode, aksi string) (bool, error) {
	f.called = true
	f.got = ac
	f.gotKode = menuKode
	f.gotAksi = aksi
	return f.allowed, f.err
}

func testEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func errorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) ErrorEnvelopeForTest {
	t.Helper()
	var envelope ErrorEnvelopeForTest
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("body bukan JSON error: %v (%s)", err, recorder.Body.String())
	}
	return envelope
}

type ErrorEnvelopeForTest struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func TestAuthRejectsMissingCookie(t *testing.T) {
	router := testEngine()
	router.GET("/protected", Auth(fakeAuthenticator{}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := errorEnvelope(t, recorder).Error.Code; got != "UNAUTHORIZED" {
		t.Fatalf("code = %q", got)
	}
}

func TestAuthRejectsInvalidSession(t *testing.T) {
	router := testEngine()
	router.GET("/protected", Auth(fakeAuthenticator{err: ErrUnauthenticated}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "token"})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestAuthInternalError(t *testing.T) {
	router := testEngine()
	router.GET("/protected", Auth(fakeAuthenticator{err: errors.New("db down")}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "token"})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestAuthSetsPrincipal(t *testing.T) {
	userID := uuid.New()
	sessionID := uuid.New()
	router := testEngine()
	router.GET("/protected", Auth(fakeAuthenticator{principal: Principal{
		UserID:       userID,
		SessionID:    sessionID,
		IsSuperAdmin: true,
	}}), func(c *gin.Context) {
		principal, ok := PrincipalFromContext(c)
		if !ok {
			t.Fatal("principal tidak tersimpan di konteks")
		}
		c.JSON(http.StatusOK, gin.H{
			"user_id":        principal.UserID,
			"session_id":     principal.SessionID,
			"is_super_admin": principal.IsSuperAdmin,
		})
	})

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "token"})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
}

func TestCSRFAcceptsAllowedAndNonBrowserOrigins(t *testing.T) {
	allowed := "http://localhost:5173"
	cases := []struct {
		name   string
		origin string
		ref    string
		want   int
	}{
		{name: "tanpa header", want: http.StatusOK},
		{name: "origin diizinkan", origin: allowed, want: http.StatusOK},
		{name: "referer diizinkan", ref: allowed + "/login", want: http.StatusOK},
		{name: "origin asing", origin: "http://evil.example", want: http.StatusForbidden},
		{name: "referer asing", ref: "http://evil.example/form", want: http.StatusForbidden},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			router := testEngine()
			router.POST("/mutate", CSRF(allowed), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			request := httptest.NewRequest(http.MethodPost, "/mutate", nil)
			if testCase.origin != "" {
				request.Header.Set("Origin", testCase.origin)
			}
			if testCase.ref != "" {
				request.Header.Set("Referer", testCase.ref)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.want {
				t.Fatalf("status = %d, want %d (%s)", recorder.Code, testCase.want, recorder.Body.String())
			}
		})
	}
}

func TestCSRFSkipsSafeMethods(t *testing.T) {
	router := testEngine()
	router.GET("/safe", CSRF("http://localhost:5173"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/safe", nil)
	request.Header.Set("Origin", "http://evil.example")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func asramaTestRouter(principal Principal, resolver *fakeResolver, handler gin.HandlerFunc) *gin.Engine {
	router := testEngine()
	router.GET("/scoped", func(c *gin.Context) {
		SetPrincipal(c, principal)
		c.Next()
	}, Asrama(resolver), handler)
	return router
}

func TestAsramaRequiresHeaderForNonSuperAdmin(t *testing.T) {
	resolver := &fakeResolver{}
	router := asramaTestRouter(Principal{UserID: uuid.New()}, resolver, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/scoped", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if resolver.called {
		t.Fatal("resolver tidak boleh dipanggil tanpa header")
	}
}

func TestAsramaRejectsInvalidUUID(t *testing.T) {
	resolver := &fakeResolver{}
	router := asramaTestRouter(Principal{UserID: uuid.New()}, resolver, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/scoped", nil)
	request.Header.Set("X-Asrama-Id", "bukan-uuid")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestAsramaRejectsNonMember(t *testing.T) {
	resolver := &fakeResolver{allowed: false}
	router := asramaTestRouter(Principal{UserID: uuid.New()}, resolver, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/scoped", nil)
	request.Header.Set("X-Asrama-Id", uuid.NewString())
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
	if !resolver.called {
		t.Fatal("resolver harus dipanggil")
	}
}

func TestAsramaSuperAdminWithoutHeaderUsesAllAsrama(t *testing.T) {
	resolver := &fakeResolver{}
	router := asramaTestRouter(Principal{UserID: uuid.New(), IsSuperAdmin: true}, resolver, func(c *gin.Context) {
		ac, ok := AsramaContextFromContext(c)
		if !ok {
			t.Fatal("konteks asrama tidak tersimpan")
		}
		if !ac.AllAsrama || !ac.IsSuperAdmin || ac.AsramaID != nil {
			t.Fatalf("konteks tidak sesuai: %+v", ac)
		}
		c.Status(http.StatusOK)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/scoped", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if resolver.called {
		t.Fatal("resolver tidak perlu dipanggil untuk mode semua asrama")
	}
}

func TestAsramaSuperAdminWithHeaderValidatesAsrama(t *testing.T) {
	asramaID := uuid.New()
	resolver := &fakeResolver{
		allowed: true,
		result: AsramaContext{
			AsramaID:     &asramaID,
			IsSuperAdmin: true,
		},
	}
	router := asramaTestRouter(Principal{UserID: uuid.New(), IsSuperAdmin: true}, resolver, func(c *gin.Context) {
		ac, ok := AsramaContextFromContext(c)
		if !ok {
			t.Fatal("konteks asrama tidak tersimpan")
		}
		if ac.AllAsrama || ac.AsramaID == nil || *ac.AsramaID != asramaID {
			t.Fatalf("konteks tidak sesuai: %+v", ac)
		}
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/scoped", nil)
	request.Header.Set("X-Asrama-Id", asramaID.String())
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !resolver.called || !resolver.gotSuperUser || resolver.gotAsramaID != asramaID {
		t.Fatalf("resolver menerima argumen tidak sesuai: %+v", resolver)
	}
}

func permissionTestRouter(ac AsramaContext, checker *fakePermissionChecker, aksi string) *gin.Engine {
	router := testEngine()
	router.GET("/perm", func(c *gin.Context) {
		SetAsramaContext(c, ac)
		c.Next()
	}, RequirePermission(checker, "data_warga", aksi), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return router
}

func TestRequirePermissionAllowsAndDenies(t *testing.T) {
	asramaID := uuid.New()
	roleID := uuid.New()
	ac := AsramaContext{UserID: uuid.New(), AsramaID: &asramaID, RoleID: &roleID}

	checker := &fakePermissionChecker{allowed: true}
	router := permissionTestRouter(ac, checker, AksiView)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/perm", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !checker.called || checker.gotKode != "data_warga" || checker.gotAksi != AksiView {
		t.Fatalf("checker menerima argumen tidak sesuai: %+v", checker)
	}

	checker = &fakePermissionChecker{allowed: false}
	router = permissionTestRouter(ac, checker, AksiManage)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/perm", nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestRequirePermissionRejectsWriteInAllAsramaMode(t *testing.T) {
	checker := &fakePermissionChecker{allowed: true}
	ac := AsramaContext{UserID: uuid.New(), IsSuperAdmin: true, AllAsrama: true}
	router := permissionTestRouter(ac, checker, AksiManage)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/perm", nil))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if checker.called {
		t.Fatal("checker tidak boleh dipanggil untuk aksi tulis tanpa asrama aktif")
	}
}

func TestRequirePermissionInternalError(t *testing.T) {
	checker := &fakePermissionChecker{err: errors.New("db down")}
	asramaID := uuid.New()
	router := permissionTestRouter(AsramaContext{UserID: uuid.New(), AsramaID: &asramaID}, checker, AksiView)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/perm", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
