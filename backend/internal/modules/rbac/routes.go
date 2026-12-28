package rbac

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	protected.GET("/me/asramas", handler.MeAsramas)
	protected.GET("/me/menus", handler.MeMenus)

	roleView := middleware.RequirePermission(checker, "pengaturan.role", middleware.AksiView)
	roleManage := middleware.RequirePermission(checker, "pengaturan.role", middleware.AksiManage)
	menuView := middleware.RequirePermission(checker, "pengaturan.menu", middleware.AksiView)
	menuManage := middleware.RequirePermission(checker, "pengaturan.menu", middleware.AksiManage)

	asramaRoutes := protected.Group("/asramas", asramaMiddleware)
	asramaRoutes.GET("/:id/roles", roleView, handler.ListRoles)
	asramaRoutes.POST("/:id/roles", roleManage, handler.CreateRole)

	roleRoutes := protected.Group("/roles", asramaMiddleware)
	roleRoutes.PATCH("/:id", roleManage, handler.UpdateRole)
	roleRoutes.DELETE("/:id", roleManage, handler.DeleteRole)
	roleRoutes.GET("/:id/menus", roleView, handler.RoleMenus)
	roleRoutes.PUT("/:id/menus", roleManage, handler.ReplaceRoleMenus)
	roleRoutes.GET("/:id/anggota", roleView, handler.ListMembers)
	roleRoutes.POST("/:id/anggota", roleManage, handler.AssignMember)
	roleRoutes.DELETE("/:id/anggota/:userId", roleManage, handler.RemoveMember)

	menuRoutes := protected.Group("/menus", asramaMiddleware)
	menuRoutes.GET("", menuView, handler.ListMenus)
	menuRoutes.PATCH("/:id", menuManage, handler.UpdateMenu)
}
