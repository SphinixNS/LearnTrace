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
	var adminHandler *handler.AdminHandler
	var subjectHandler *handler.SubjectHandler
	var userHandler *handler.UserHandler

	if db != nil {
		userRepo := repository.NewUserRepository(db)
		authService := service.NewAuthService(userRepo, cfg.JWTSecret, 24*time.Hour)
		authHandler = handler.NewAuthHandler(authService)

		userService := service.NewUserService(userRepo)
		userHandler = handler.NewUserHandler(userService)

		adminRepo := repository.NewAdminRepository(db)
		adminService := service.NewAdminService(adminRepo)
		adminHandler = handler.NewAdminHandler(adminService)

		subjectRepo := repository.NewSubjectRepository(db)
		subjectService := service.NewSubjectService(subjectRepo)
		subjectHandler = handler.NewSubjectHandler(subjectService)
	}

	return NewWithHandler(cfg, authHandler, adminHandler, subjectHandler, userHandler)
}

// NewWithHandler membuat instance router Gin dengan authHandler yang di-inject langsung (berguna untuk testing).
func NewWithHandler(
	cfg *config.Config,
	authHandler *handler.AuthHandler,
	adminHandler *handler.AdminHandler,
	subjectHandler *handler.SubjectHandler,
	userHandler *handler.UserHandler,
) *gin.Engine {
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
				if adminHandler != nil {
					adminGroup.GET("/dashboard", adminHandler.GetDashboard)
				} else {
					adminGroup.GET("/dashboard", func(c *gin.Context) {
						response.Success(c, http.StatusOK, "Selamat datang di dashboard Admin", gin.H{
							"role": "admin",
						})
					})
				}
				
				if userHandler != nil {
					users := adminGroup.Group("/users")
					{
						users.GET("", userHandler.GetUsers)
						users.PATCH("/:id/status", userHandler.ToggleStatus)
					}
				}
				
				if subjectHandler != nil {
					subjects := adminGroup.Group("/subjects")
					{
						subjects.GET("", subjectHandler.GetAll)
						subjects.POST("", subjectHandler.Create)
						subjects.PUT("/:id", subjectHandler.Update)
						subjects.DELETE("/:id", subjectHandler.Delete)
					}
				}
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
