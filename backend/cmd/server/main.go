package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/test-forge/test-forge/internal/api"
	"github.com/test-forge/test-forge/internal/config"
	"github.com/test-forge/test-forge/internal/middleware"
	"github.com/test-forge/test-forge/internal/models"
	"github.com/test-forge/test-forge/internal/runner"
	"github.com/test-forge/test-forge/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := models.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize services
	storage := services.NewStorageService(cfg.UploadDir, cfg.BuildDir, cfg.TeacherDir)
	runnerManager := runner.NewManager()

	log.Printf("Registered runners: %v", runnerManager.SupportedLanguages())

	// Initialize build worker
	buildWorker := services.NewBuildWorker(db, runnerManager, storage, cfg.WorkerPoolSize)
	buildWorker.Start()

	// Initialize handlers
	authHandler := api.NewAuthHandler(db, cfg)
	assignmentHandler := api.NewAssignmentHandler(db, storage, runnerManager)
	submissionHandler := api.NewSubmissionHandler(db, storage, buildWorker)
	reportHandler := api.NewReportHandler(db)

	// Setup Gin router
	r := gin.Default()

	// CORS
	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}
	if cfg.FrontendURL == "*" {
		corsConfig.AllowAllOrigins = true
		corsConfig.AllowCredentials = false
	} else {
		corsConfig.AllowOrigins = []string{cfg.FrontendURL}
	}
	r.Use(cors.New(corsConfig))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "languages": runnerManager.SupportedLanguages()})
	})

	// Public routes
	pub := r.Group("/api")
	{
		pub.POST("/auth/register", authHandler.Register)
		pub.POST("/auth/login", authHandler.Login)
	}

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Auth
		protected.GET("/auth/me", authHandler.Me)

		// Assignments
		protected.GET("/assignments", assignmentHandler.List)
		protected.GET("/assignments/:id", assignmentHandler.Get)

		// Teacher-only assignment management
		teacherRoutes := protected.Group("")
		teacherRoutes.Use(middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
		{
			teacherRoutes.POST("/assignments", assignmentHandler.Create)
			teacherRoutes.PUT("/assignments/:id", assignmentHandler.Update)
			teacherRoutes.DELETE("/assignments/:id", assignmentHandler.Delete)
			teacherRoutes.GET("/assignments/:id/report", reportHandler.GetAssignmentReport)
		}

		// Submissions
		protected.POST("/assignments/:id/submit", submissionHandler.Submit)
		protected.GET("/submissions", submissionHandler.List)
		protected.GET("/submissions/:id", submissionHandler.Get)
		protected.GET("/submissions/:id/report", reportHandler.GetBuildReport)
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on :%s", cfg.ServerPort)
		if err := r.Run(":" + cfg.ServerPort); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down...")
	buildWorker.Stop()
	log.Println("Server stopped")
}
