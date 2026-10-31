package router

import (
	"net/http"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// New membuat dan mengembalikan instance router Gin dengan ketergantungan database.
func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	var authHandler *handler.AuthHandler
	var adminUserHandler *handler.AdminUserHandler
	if db != nil {
		userRepo := repository.NewUserRepository(db)
		authService := service.NewAuthService(userRepo, cfg.JWTSecret, 24*time.Hour)
		authHandler = handler.NewAuthHandler(authService)

		adminUserRepo := repository.NewAdminUserRepository(db)
		adminUserService := service.NewAdminUserService(adminUserRepo)
		adminUserHandler = handler.NewAdminUserHandler(adminUserService)
	}

	return NewWithHandlers(cfg, authHandler, adminUserHandler)
}

// NewWithHandler membuat instance router Gin dengan authHandler yang di-inject langsung (berguna untuk testing).
// Dipertahankan agar tes BE-01 yang sudah ada tetap berjalan tanpa perubahan.
func NewWithHandler(cfg *config.Config, authHandler *handler.AuthHandler) *gin.Engine {
	return NewWithHandlers(cfg, authHandler, nil)
}

// NewWithHandlers membuat instance router Gin dengan semua handler yang di-inject langsung.
// Handler yang nil tidak didaftarkan route-nya.
func NewWithHandlers(cfg *config.Config, authHandler *handler.AuthHandler, adminUserHandler *handler.AdminUserHandler) *gin.Engine {
	r := gin.Default()

	// Pasang middleware CORS secara global
	r.Use(middleware.CORS(cfg.AllowedOrigins))

	// Seragamkan respons untuk rute yang tidak ditemukan (404 Not Found)
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "Rute tidak ditemukan", "ROUTE_NOT_FOUND")
	})

	// Route publik di luar /api
	r.GET("/ping", handler.Ping)

	// Grup route untuk API versi 1
	api := r.Group("/api/v1")
	{
		// Rute publik
		api.GET("/ping", handler.Ping)

		// Rute Autentikasi
		if authHandler != nil {
			auth := api.Group("/auth")
			{
				auth.POST("/login", authHandler.Login)
			}
		}

		// BE-02: Kelola akun pengguna (khusus Admin), alamat: /api/v1/admin/...
		if adminUserHandler != nil {
			admin := api.Group("/admin")
			admin.Use(middleware.Authenticate(cfg.JWTSecret), middleware.RequireRoles("admin"))
			{
				admin.GET("/user-options", adminUserHandler.UserOptions)
				admin.GET("/users", adminUserHandler.List)
				admin.GET("/users/:id", adminUserHandler.GetByID)
				admin.POST("/users", adminUserHandler.Create)
				admin.PUT("/users/:id", adminUserHandler.Update)
				admin.PATCH("/users/:id/status", adminUserHandler.UpdateStatus)
				admin.POST("/users/:id/reset-password", adminUserHandler.ResetPassword)
			}
		}

		// Grup rute terproteksi (memerlukan token JWT)
		protected := api.Group("/protected")
		protected.Use(middleware.Authenticate(cfg.JWTSecret))
		{
			// Dapat diakses oleh semua peran yang berhasil login
			protected.GET("/profile", func(c *gin.Context) {
				claims, _ := c.Get(middleware.ContextClaims)
				response.Success(c, http.StatusOK, "Profil berhasil diakses", claims)
			})

			// Khusus peran Admin
			adminGroup := protected.Group("/admin")
			adminGroup.Use(middleware.RequireRoles("admin"))
			{
				adminGroup.GET("/dashboard", func(c *gin.Context) {
					response.Success(c, http.StatusOK, "Selamat datang di dashboard Admin", gin.H{
						"role": "admin",
					})
				})
			}

			// Khusus peran Guru (atau Admin)
			teacherGroup := protected.Group("/teacher")
			teacherGroup.Use(middleware.RequireRoles("teacher", "admin"))
			{
				teacherGroup.GET("/dashboard", func(c *gin.Context) {
					response.Success(c, http.StatusOK, "Selamat datang di dashboard Guru", gin.H{
						"role": c.GetString(middleware.ContextUserRole),
					})
				})
			}

			// Khusus peran Siswa
			studentGroup := protected.Group("/student")
			studentGroup.Use(middleware.RequireRoles("student"))
			{
				studentGroup.GET("/dashboard", func(c *gin.Context) {
					response.Success(c, http.StatusOK, "Selamat datang di dashboard Siswa", gin.H{
						"role": "student",
					})
				})
			}
		}
	}

	return r
}
