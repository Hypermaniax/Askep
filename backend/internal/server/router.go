package server

import (
	"context"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"askep/backend/internal/config"
	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/berita"
	"askep/backend/internal/modules/dashboard"
	"askep/backend/internal/modules/impor"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/laporan"
	"askep/backend/internal/modules/pelanggaran"
	"askep/backend/internal/modules/peminjaman"
	"askep/backend/internal/modules/pendaftaran"
	"askep/backend/internal/modules/pengaduan"
	"askep/backend/internal/modules/pengguna"
	"askep/backend/internal/modules/pengumuman"
	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/struktur"
	"askep/backend/internal/modules/tamu"
	"askep/backend/internal/modules/warga"
	"askep/backend/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

const healthCheckTimeout = 2 * time.Second

var registerValidatorOnce sync.Once

type healthHandler struct {
	db *gorm.DB
}

func NewRouter(cfg config.Config, db *gorm.DB) *gin.Engine {
	registerValidatorTagNames()

	router := gin.New()
	router.Use(gin.Recovery(), middleware.CORS(cfg.CORSOrigin), middleware.CSRF(cfg.CORSOrigin))

	health := &healthHandler{db: db}
	router.GET("/healthz", health.check)

	v1 := router.Group("/api/v1")
	v1.GET("/healthz", health.check)

	if db != nil {
		access := rbac.NewAccessService(db)
		authService := auth.NewService(cfg, db, access)

		protected := v1.Group("")
		protected.Use(middleware.Auth(authService))

		asramaMiddleware := middleware.Asrama(access)

		auth.RegisterRoutes(v1, protected, auth.NewHandler(authService, cfg.CookieSecure))
		rbac.RegisterRoutes(protected, rbac.NewHandler(access), access, asramaMiddleware)
		asrama.RegisterRoutes(protected, asrama.NewHandler(asrama.NewService(db, access)), access, asramaMiddleware)
		kamar.RegisterRoutes(protected, kamar.NewHandler(kamar.NewService(db)), access, asramaMiddleware)
		inventaris.RegisterRoutes(protected, inventaris.NewHandler(inventaris.NewService(db)), access, asramaMiddleware)
		warga.RegisterRoutes(protected, warga.NewHandler(warga.NewService(db, access)), access, asramaMiddleware)
		tamu.RegisterRoutes(protected, tamu.NewHandler(tamu.NewService(db)), access, asramaMiddleware)
		pengumuman.RegisterRoutes(protected, pengumuman.NewHandler(pengumuman.NewService(db, access)), access, asramaMiddleware)
		dashboard.RegisterRoutes(protected, dashboard.NewHandler(dashboard.NewService(db, access)))
		laporan.RegisterRoutes(protected, laporan.NewHandler(laporan.NewService(db)), access, asramaMiddleware)
		impor.RegisterRoutes(protected, impor.NewHandler(impor.NewService(db, access)), access, asramaMiddleware)
		audit.RegisterRoutes(protected, audit.NewHandler(audit.NewService(db)), access, asramaMiddleware)
		pengguna.RegisterRoutes(protected, pengguna.NewHandler(pengguna.NewService(db)))
		pelanggaran.RegisterRoutes(protected, pelanggaran.NewHandler(pelanggaran.NewService(db, access)), access, asramaMiddleware)
		struktur.RegisterRoutes(protected, struktur.NewHandler(struktur.NewService(db, access)), access, asramaMiddleware)
		peminjaman.RegisterRoutes(protected, peminjaman.NewHandler(peminjaman.NewService(db, access)), access, asramaMiddleware)

		store, storeErr := storage.NewStore(cfg.UploadDir, cfg.MaxUploadMB)
		if storeErr != nil {
			slog.Error("gagal menyiapkan penyimpanan upload", "error", storeErr)
		} else {
			pendaftaran.RegisterRoutes(protected, pendaftaran.NewHandler(pendaftaran.NewService(db, store, access)), access, asramaMiddleware)
			keuangan.RegisterRoutes(protected, keuangan.NewHandler(keuangan.NewService(db, store, access)), access, asramaMiddleware)
			pengaduan.RegisterRoutes(protected, pengaduan.NewHandler(pengaduan.NewService(db, store)), access, asramaMiddleware)
			kegiatanService := kegiatan.NewService(db, store, access)
			kegiatanHandler := kegiatan.NewHandler(kegiatanService)
			kegiatan.RegisterRoutes(protected, kegiatanHandler, access, asramaMiddleware)
			beritaService := berita.NewService(db, store, access)
			beritaHandler := berita.NewHandler(beritaService)
			berita.RegisterRoutes(protected, beritaHandler, access, asramaMiddleware)
			public := v1.Group("/public", middleware.PublicRateLimit())
			kegiatan.RegisterPublicRoutes(public, kegiatanHandler)
			berita.RegisterPublicRoutes(public, beritaHandler)
		}
	}

	return router
}

func registerValidatorTagNames() {
	registerValidatorOnce.Do(func() {
		if engine, ok := binding.Validator.Engine().(*validator.Validate); ok {
			engine.RegisterTagNameFunc(func(field reflect.StructField) string {
				name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
				if name == "-" || name == "" {
					return field.Name
				}
				return name
			})
		}
	})
}

func (h *healthHandler) check(c *gin.Context) {
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthCheckTimeout)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
