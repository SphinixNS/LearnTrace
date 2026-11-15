package router

import (
	"net/http"
	"time"

	"backend/internal/audit"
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
	var adminSubjectHandler *handler.AdminSubjectHandler
	var activeCheckers []func(userID int64) (bool, string, error)
	var adminClassHandler *handler.AdminClassHandler
	var adminDashboardHandler *handler.AdminDashboardHandler
	var adminSettingsHandler *handler.AdminSettingsHandler
	var adminAuditHandler *handler.AdminAuditHandler
	var adminImportHandler *handler.AdminImportHandler
	var teacherHandler *handler.TeacherHandler
	var teacherSimilarityHandler *handler.TeacherSimilarityHandler
	var teacherSummaryHandler *handler.TeacherSummaryHandler
	var teacherReferenceHandler *handler.TeacherAIReferenceHandler
	var teacherSuggestionHandler *handler.TeacherAISuggestionHandler
	var teacherExplanationHandler *handler.TeacherAIExplanationHandler
	var teacherMisconceptionHandler *handler.TeacherMisconceptionHandler
	var studentHandler *handler.StudentHandler
	if db != nil {
		userRepo := repository.NewUserRepository(db)
		authService := service.NewAuthService(userRepo, cfg.JWTSecret, 24*time.Hour)

		// BE-20: penulis audit dipakai semua handler aksi admin dan login.
		auditLogRepo := repository.NewAuditLogRepository(db)
		auditWriter := audit.NewWriter(auditLogRepo)

		authHandler = handler.NewAuthHandler(authService, auditWriter)
		activeCheckers = append(activeCheckers, userRepo.GetAuthState)

		adminUserRepo := repository.NewAdminUserRepository(db)
		adminUserService := service.NewAdminUserService(adminUserRepo)
		adminUserHandler = handler.NewAdminUserHandler(adminUserService, auditWriter)

		adminClassRepo := repository.NewAdminClassRepository(db)
		adminClassService := service.NewAdminClassService(adminClassRepo)
		adminClassHandler = handler.NewAdminClassHandler(adminClassService, auditWriter)

		// BE-04: daftar/kelola mapel, pilihan guru, dan penautan mapel-guru ke kelas.
		adminSubjectRepo := repository.NewAdminSubjectRepository(db)
		adminSubjectService := service.NewAdminSubjectService(adminSubjectRepo)
		adminSubjectHandler = handler.NewAdminSubjectHandler(adminSubjectService, auditWriter)

		adminDashboardRepo := repository.NewAdminDashboardRepository(db)
		adminDashboardService := service.NewAdminDashboardService(adminDashboardRepo)
		adminDashboardHandler = handler.NewAdminDashboardHandler(adminDashboardService)

		// BE-19: Pengaturan Sistem dan pintu tunggal memanggil AI (aigateway).
		systemSettingRepo := repository.NewSystemSettingRepository(db)
		systemSettingService := service.NewSystemSettingService(systemSettingRepo, cfg.AppEncryptionKey)
		adminSettingsHandler = handler.NewAdminSettingsHandler(systemSettingService, auditWriter)

		// BE-20: pembacaan log audit oleh admin.
		auditLogService := service.NewAuditLogService(auditLogRepo)
		adminAuditHandler = handler.NewAdminAuditHandler(auditLogService)

		// BE-21: impor CSV akun dan keanggotaan kelas.
		adminImportRepo := repository.NewAdminImportRepository(db)
		adminImportService := service.NewAdminImportService(adminUserRepo, adminClassRepo, adminImportRepo)
		adminImportHandler = handler.NewAdminImportHandler(adminImportService, auditWriter)

		// BE-07: dashboard dan kelas milik guru yang sedang login.
		teacherRepo := repository.NewTeacherRepository(db)
		teacherService := service.NewTeacherService(teacherRepo)
		teacherHandler = handler.NewTeacherHandler(teacherService)

		// BE-22: kemiripan antar siswa dalam satu tugas.
		similarityRepo := repository.NewSimilarityRepository(db)
		similarityService := service.NewTeacherSimilarityService(teacherRepo, similarityRepo)
		teacherSimilarityHandler = handler.NewTeacherSimilarityHandler(similarityService)

		// BE-23: ringkasan proses per jawaban (narasi AI + fallback templat).
		// Koneksi AI dipakai bersama dengan Pengaturan Sistem (BE-19).
		analysisSummaryRepo := repository.NewAnalysisSummaryRepository(db)
		summaryService := service.NewTeacherSummaryService(teacherRepo, analysisSummaryRepo, systemSettingService, nil)
		teacherSummaryHandler = handler.NewTeacherSummaryHandler(summaryService)

		// BE-24: referensi jawaban AI. Generator dipasang ke service tugas
		// sehingga publish yang sukses otomatis membuat referensi, tanpa
		// pernah menggagalkan terbit gara-gara AI.
		referenceRepo := repository.NewAIReferenceRepository(db)
		referenceService := service.NewTeacherAIReferenceService(teacherRepo, referenceRepo, systemSettingService, nil)
		teacherService.SetAIReferenceGenerator(referenceService)
		teacherReferenceHandler = handler.NewTeacherAIReferenceHandler(referenceService)

		// BE-25: saran nilai dan feedback AI. Data Tinjau dipakai ulang dari
		// service tugas (metrik, level, jawaban); hasil tidak pernah disimpan.
		suggestionService := service.NewTeacherAISuggestionService(teacherService, teacherRepo, systemSettingService, nil)
		teacherSuggestionHandler = handler.NewTeacherAISuggestionHandler(suggestionService)

		// BE-26: penjelas kode/kueri jawaban siswa. Referensi AI BE-24 dipakai
		// sebagai pembanding bila tersedia; kode tidak pernah dijalankan.
		explanationRepo := repository.NewAIExplanationRepository(db)
		explanationService := service.NewTeacherAIExplanationService(teacherRepo, explanationRepo, referenceRepo, systemSettingService, nil)
		teacherExplanationHandler = handler.NewTeacherAIExplanationHandler(explanationService)

		// BE-27: ringkasan miskonsepsi per soal. Jawaban dikirim anonim; cache
		// kemiripan BE-22 dipakai sebagai sinyal agregat bila tersedia.
		misconceptionRepo := repository.NewMisconceptionRepository(db)
		misconceptionService := service.NewTeacherMisconceptionService(teacherRepo, misconceptionRepo, systemSettingService, nil)
		teacherMisconceptionHandler = handler.NewTeacherMisconceptionHandler(misconceptionService)

		// BE-10: dashboard dan tugas siswa
		studentRepo := repository.NewStudentRepository(db)
		studentService := service.NewStudentService(studentRepo)
		studentHandler = handler.NewStudentHandler(studentService)
	}

	return newWithHandlersAndClass(cfg, authHandler, adminUserHandler, adminSubjectHandler, adminClassHandler, adminDashboardHandler, adminSettingsHandler, adminAuditHandler, adminImportHandler, teacherHandler, teacherSimilarityHandler, teacherSummaryHandler, teacherReferenceHandler, teacherSuggestionHandler, teacherExplanationHandler, teacherMisconceptionHandler, studentHandler, activeCheckers...)
}

// NewWithHandler membuat instance router Gin dengan authHandler yang di-inject langsung (berguna untuk testing).
// Dipertahankan agar tes BE-01 yang sudah ada tetap berjalan tanpa perubahan.
func NewWithHandler(cfg *config.Config, authHandler *handler.AuthHandler) *gin.Engine {
	return NewWithHandlers(cfg, authHandler, nil, nil)
}

// NewWithHandlers membuat instance router Gin dengan semua handler yang di-inject langsung.
// Handler yang nil tidak didaftarkan route-nya.
// activeCheckers opsional: dipakai untuk memeriksa status akun dan sesi di setiap permintaan.
func NewWithHandlers(cfg *config.Config, authHandler *handler.AuthHandler, adminUserHandler *handler.AdminUserHandler, adminSubjectHandler *handler.AdminSubjectHandler, activeCheckers ...func(userID int64) (bool, string, error)) *gin.Engine {
	return NewWithHandlersAndClass(cfg, authHandler, adminUserHandler, adminSubjectHandler, nil, activeCheckers...)
}

// NewWithHandlersAndClass also registers BE-03 class routes when adminClassHandler is provided.
func NewWithHandlersAndClass(cfg *config.Config, authHandler *handler.AuthHandler, adminUserHandler *handler.AdminUserHandler, adminSubjectHandler *handler.AdminSubjectHandler, adminClassHandler *handler.AdminClassHandler, activeCheckers ...func(userID int64) (bool, string, error)) *gin.Engine {
	return newWithHandlersAndClass(cfg, authHandler, adminUserHandler, adminSubjectHandler, adminClassHandler, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, activeCheckers...)
}

// NewWithAdminSettings membuat router dengan hanya route Pengaturan Sistem
// (BE-19) yang didaftarkan. Dipakai untuk menguji khusus route settings.
func NewWithAdminSettings(cfg *config.Config, adminSettingsHandler *handler.AdminSettingsHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, adminSettingsHandler, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
}

// NewWithAdminAudit membuat router dengan hanya route log audit (BE-20) yang
// didaftarkan. Dipakai untuk menguji khusus route audit.
func NewWithAdminAudit(cfg *config.Config, adminAuditHandler *handler.AdminAuditHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, adminAuditHandler, nil, nil, nil, nil, nil, nil, nil, nil, nil)
}

// NewWithAdminImport membuat router dengan hanya route impor CSV (BE-21) yang
// didaftarkan. Dipakai untuk menguji khusus route impor.
func NewWithAdminImport(cfg *config.Config, adminImportHandler *handler.AdminImportHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, adminImportHandler, nil, nil, nil, nil, nil, nil, nil, nil)
}

// NewWithTeacherSimilarity membuat router dengan hanya route kemiripan (BE-22)
// yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherSimilarity(cfg *config.Config, teacherSimilarityHandler *handler.TeacherSimilarityHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherSimilarityHandler, nil, nil, nil, nil, nil, nil)
}

// NewWithTeacherSummary membuat router dengan hanya route ringkasan proses
// (BE-23) yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherSummary(cfg *config.Config, teacherSummaryHandler *handler.TeacherSummaryHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherSummaryHandler, nil, nil, nil, nil, nil)
}

// NewWithTeacherReference membuat router dengan hanya route referensi AI
// (BE-24) yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherReference(cfg *config.Config, teacherReferenceHandler *handler.TeacherAIReferenceHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherReferenceHandler, nil, nil, nil, nil)
}

// NewWithTeacherSuggestion membuat router dengan hanya route saran nilai AI
// (BE-25) yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherSuggestion(cfg *config.Config, teacherSuggestionHandler *handler.TeacherAISuggestionHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherSuggestionHandler, nil, nil, nil)
}

// NewWithTeacherExplanation membuat router dengan hanya route penjelas kode
// (BE-26) yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherExplanation(cfg *config.Config, teacherExplanationHandler *handler.TeacherAIExplanationHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherExplanationHandler, nil, nil)
}

// NewWithTeacherMisconception membuat router dengan hanya route ringkasan
// miskonsepsi (BE-27) yang didaftarkan. Dipakai untuk menguji route tersebut.
func NewWithTeacherMisconception(cfg *config.Config, teacherMisconceptionHandler *handler.TeacherMisconceptionHandler) *gin.Engine {
	return newWithHandlersAndClass(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, teacherMisconceptionHandler, nil)
}

func newWithHandlersAndClass(cfg *config.Config, authHandler *handler.AuthHandler, adminUserHandler *handler.AdminUserHandler, adminSubjectHandler *handler.AdminSubjectHandler, adminClassHandler *handler.AdminClassHandler, adminDashboardHandler *handler.AdminDashboardHandler, adminSettingsHandler *handler.AdminSettingsHandler, adminAuditHandler *handler.AdminAuditHandler, adminImportHandler *handler.AdminImportHandler, teacherHandler *handler.TeacherHandler, teacherSimilarityHandler *handler.TeacherSimilarityHandler, teacherSummaryHandler *handler.TeacherSummaryHandler, teacherReferenceHandler *handler.TeacherAIReferenceHandler, teacherSuggestionHandler *handler.TeacherAISuggestionHandler, teacherExplanationHandler *handler.TeacherAIExplanationHandler, teacherMisconceptionHandler *handler.TeacherMisconceptionHandler, studentHandler *handler.StudentHandler, activeCheckers ...func(userID int64) (bool, string, error)) *gin.Engine {
	r := gin.Default()

	// Pasang middleware CORS secara global
	r.Use(middleware.CORS(cfg.AllowedOrigins))

	// Semua route terproteksi memakai pemeriksaan token + status akun.
	requireAuth := middleware.Authenticate(cfg.JWTSecret, activeCheckers...)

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
				auth.GET("/me", requireAuth, authHandler.Me)
				auth.POST("/change-password", requireAuth, authHandler.ChangePassword)
			}
		}

		// Rute admin BE-02, BE-03, BE-04, BE-19, BE-20, dan BE-21 memakai
		// autentikasi dan role yang sama.
		if adminUserHandler != nil || adminSubjectHandler != nil || adminClassHandler != nil || adminSettingsHandler != nil || adminAuditHandler != nil || adminImportHandler != nil {
			admin := api.Group("/admin")
			admin.Use(requireAuth, middleware.RequireRoles("admin"))
			if adminUserHandler != nil {
				admin.GET("/user-options", adminUserHandler.UserOptions)
				admin.GET("/users", adminUserHandler.List)
				admin.GET("/users/:id", adminUserHandler.GetByID)
				admin.POST("/users", adminUserHandler.Create)
				admin.PUT("/users/:id", adminUserHandler.Update)
				admin.PATCH("/users/:id/status", adminUserHandler.UpdateStatus)
				admin.POST("/users/:id/reset-password", adminUserHandler.ResetPassword)
				admin.GET("/users/:id/subject-change", adminUserHandler.SubjectChangePreview)
				admin.POST("/users/:id/subject-change", adminUserHandler.ChangeSubject)
			}
			// BE-21: impor akun massal. Form manual di atas tidak berubah.
			if adminImportHandler != nil {
				admin.POST("/users/import", adminImportHandler.ImportUsers)
			}
			if adminSubjectHandler != nil {
				admin.GET("/subjects", adminSubjectHandler.ListSubjects)
				admin.POST("/subjects", adminSubjectHandler.CreateSubject)
				admin.GET("/subjects/:id", adminSubjectHandler.GetSubjectByID)
				admin.PUT("/subjects/:id", adminSubjectHandler.UpdateSubject)
				admin.DELETE("/subjects/:id", adminSubjectHandler.DeleteSubject)

				admin.GET("/teachers/options", adminSubjectHandler.TeacherOptions)

				admin.GET("/class-subjects", adminSubjectHandler.ListClassSubjects)
				admin.POST("/class-subjects", adminSubjectHandler.CreateClassSubject)
				admin.DELETE("/class-subjects/:id", adminSubjectHandler.DeleteClassSubject)
			}
			if adminClassHandler != nil {
				admin.GET("/classes", adminClassHandler.List)
				admin.POST("/classes", adminClassHandler.Create)
				admin.GET("/classes/:id", adminClassHandler.GetByID)
				admin.PUT("/classes/:id", adminClassHandler.Update)
				admin.DELETE("/classes/:id", adminClassHandler.Delete)
				admin.POST("/classes/:id/students", adminClassHandler.AddStudent)
				admin.DELETE("/classes/:id/students/:studentId", adminClassHandler.RemoveStudent)
			}
			// BE-21: impor keanggotaan siswa ke satu kelas.
			if adminImportHandler != nil {
				admin.POST("/classes/:id/students/import", adminImportHandler.ImportStudents)
			}
			// BE-19: Pengaturan Sistem (koneksi AI dan ambang default).
			if adminSettingsHandler != nil {
				admin.GET("/settings", adminSettingsHandler.GetSettings)
				admin.PUT("/settings", adminSettingsHandler.UpdateSettings)
				admin.POST("/settings/test-connection", adminSettingsHandler.TestConnection)
			}
			// BE-20: pembacaan log audit.
			if adminAuditHandler != nil {
				admin.GET("/audit-logs", adminAuditHandler.List)
			}
		}
		if adminDashboardHandler != nil {
			dashboard := api.Group("/admin")
			dashboard.Use(requireAuth, middleware.RequireRoles("admin"))
			dashboard.GET("/dashboard", adminDashboardHandler.Get)
		}

		// BE-07 dan BE-08: dashboard, kelas, dan tugas guru. Alamatnya tanpa prefix /protected
		// sesuai kontrak task, dan hanya bisa diakses peran guru.
		if teacherHandler != nil {
			teacher := api.Group("/teacher")
			teacher.Use(requireAuth, middleware.RequireRoles("teacher"))
			teacher.GET("/dashboard", teacherHandler.Dashboard)
			teacher.GET("/classes", teacherHandler.ListClasses)
			teacher.GET("/classes/:id", teacherHandler.GetClassByID)

			// BE-08: Assignment CRUD
			teacher.GET("/assignments/defaults", teacherHandler.GetAssignmentDefaults)
			teacher.GET("/assignments", teacherHandler.ListAssignments)
			teacher.POST("/assignments", teacherHandler.CreateAssignment)
			teacher.GET("/assignments/:id", teacherHandler.GetAssignmentByID)
			teacher.PUT("/assignments/:id", teacherHandler.UpdateAssignment)
			teacher.DELETE("/assignments/:id", teacherHandler.DeleteAssignment)

			// BE-09: Publish and Close
			teacher.POST("/assignments/:id/publish", teacherHandler.PublishAssignment)
			teacher.POST("/assignments/:id/close", teacherHandler.CloseAssignment)

			// BE-15: monitoring pengerjaan dan metrik indikator.
			teacher.GET("/assignments/:id/submissions", teacherHandler.ListAssignmentSubmissions)
			teacher.GET("/submissions/:id", teacherHandler.GetSubmissionDetail)

			// BE-16: replay pengerjaan dan linimasa aktivitas.
			teacher.GET("/submissions/:id/replay", teacherHandler.GetSubmissionReplay)
			teacher.GET("/submissions/:id/timeline", teacherHandler.GetSubmissionTimeline)

			// BE-17: penilaian manual dan otomatis.
			teacher.PUT("/submissions/:id/grade", teacherHandler.GradeSubmission)
			teacher.POST("/submissions/:id/auto-grade", teacherHandler.AutoGradeSubmission)

			// BE-18: ekspor nilai tugas dalam bentuk CSV.
			teacher.GET("/assignments/:id/export.csv", teacherHandler.ExportAssignmentGrades)
		}

		// BE-22: kemiripan antar siswa. Route terpisah dari teacherHandler supaya
		// service kemiripan tidak memperbesar antarmuka TeacherService.
		if teacherSimilarityHandler != nil {
			similarities := api.Group("/teacher")
			similarities.Use(requireAuth, middleware.RequireRoles("teacher"))
			similarities.GET("/assignments/:id/similarities", teacherSimilarityHandler.ListSimilarities)
		}

		// BE-23: ringkasan proses per jawaban. Route terpisah seperti BE-22;
		// hanya guru pemilik tugas yang boleh memanggil.
		if teacherSummaryHandler != nil {
			summaries := api.Group("/teacher")
			summaries.Use(requireAuth, middleware.RequireRoles("teacher"))
			summaries.POST("/answers/:answerId/summary", teacherSummaryHandler.CreateSummary)
			summaries.GET("/answers/:answerId/summary", teacherSummaryHandler.GetSummary)
		}

		// BE-24: referensi jawaban AI per soal. Route terpisah seperti BE-22;
		// hanya guru pemilik tugas yang boleh memanggil.
		if teacherReferenceHandler != nil {
			references := api.Group("/teacher")
			references.Use(requireAuth, middleware.RequireRoles("teacher"))
			references.GET("/assignments/:id/ai-references", teacherReferenceHandler.ListReferences)
			references.POST("/questions/:questionId/ai-references", teacherReferenceHandler.RegenerateQuestion)
		}

		// BE-25: saran nilai dan feedback AI untuk satu pengerjaan. Route
		// terpisah seperti BE-22; hanya guru pemilik tugas yang boleh memanggil.
		if teacherSuggestionHandler != nil {
			suggestions := api.Group("/teacher")
			suggestions.Use(requireAuth, middleware.RequireRoles("teacher"))
			suggestions.POST("/submissions/:id/ai-suggestion", teacherSuggestionHandler.SuggestGrades)
		}

		// BE-26: penjelas kode/kueri untuk satu jawaban. Route terpisah seperti
		// BE-22; hanya guru pemilik tugas yang boleh memanggil.
		if teacherExplanationHandler != nil {
			explanations := api.Group("/teacher")
			explanations.Use(requireAuth, middleware.RequireRoles("teacher"))
			explanations.POST("/answers/:answerId/ai-explanation", teacherExplanationHandler.ExplainAnswer)
		}

		// BE-27: ringkasan miskonsepsi per soal. Route terpisah seperti BE-22;
		// hanya guru pemilik tugas yang boleh memanggil.
		if teacherMisconceptionHandler != nil {
			misconceptions := api.Group("/teacher")
			misconceptions.Use(requireAuth, middleware.RequireRoles("teacher"))
			misconceptions.POST("/assignments/:id/questions/:questionId/misconception-summary", teacherMisconceptionHandler.SummarizeMisconceptions)
		}

		// BE-10: endpoint siswa untuk melihat tugas
		if studentHandler != nil {
			student := api.Group("/student")
			student.Use(requireAuth, middleware.RequireRoles("student"))
			student.GET("/dashboard", studentHandler.GetDashboard)
			student.GET("/assignments", studentHandler.ListAssignments)
			student.GET("/assignments/:id", studentHandler.GetAssignmentDetail)
			student.POST("/assignments/:id/start", studentHandler.StartAssignment)
			student.POST("/submissions/:id/submit", studentHandler.SubmitSubmission)
			student.GET("/submissions/:id/result", studentHandler.GetSubmissionResult)

			// BE-12: workspace, autosave jawaban, dan halaman baca-saja.
			student.GET("/submissions/:id/workspace", studentHandler.GetWorkspace)
			student.GET("/submissions/:id", studentHandler.GetSubmissionDetail)
			student.PUT("/answers/:answerId", studentHandler.SaveAnswer)
			student.POST("/submissions/:id/events", studentHandler.AppendActivityEvents)
		}

		// Grup rute terproteksi (memerlukan token JWT)
		protected := api.Group("/protected")
		protected.Use(requireAuth)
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

			// Khusus peran Guru
			teacherGroup := protected.Group("/teacher")
			teacherGroup.Use(middleware.RequireRoles("teacher"))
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
