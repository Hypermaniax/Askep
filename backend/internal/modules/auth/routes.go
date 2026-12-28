package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(public, protected *gin.RouterGroup, handler *Handler) {
	public.POST("/auth/register", handler.Register)
	public.POST("/auth/login", handler.Login)
	protected.POST("/auth/logout", handler.Logout)
	protected.GET("/me", handler.Me)
	protected.PATCH("/me", handler.UpdateMe)
	protected.POST("/me/password", handler.ChangePassword)
}
