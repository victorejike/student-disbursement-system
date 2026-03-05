package main

import (
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"student-disbursement-system/config"
	"student-disbursement-system/internal/handlers"
	"student-disbursement-system/internal/middleware"
	"student-disbursement-system/internal/queue"
	"student-disbursement-system/internal/scheduler"
	"student-disbursement-system/internal/services"
	"student-disbursement-system/internal/workers"
	"student-disbursement-system/pkg/email"
	"student-disbursement-system/pkg/payment"
	"student-disbursement-system/pkg/sms"
)

func main() {
	// Initialize logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(os.Stdout)

	// Load configuration
	cfg, err := config.Initialize()
	if err != nil {
		logger.Fatalf("Failed to initialize config: %v", err)
	}
	defer cfg.Close()

	// Initialize queue manager
	queueManager := queue.NewQueueManager(cfg.Redis)

	// Initialize payment clients
	var paystackClient *payment.PaystackClient
	var flutterwaveClient *payment.FlutterwaveClient
	var bankBulkClient *payment.BankBulkClient

	if cfg.PaystackSecretKey != "" {
		paystackClient = payment.NewPaystackClient(cfg.PaystackSecretKey)
		logger.Info("Paystack client initialized")
	}

	if cfg.FlutterwaveSecretKey != "" {
		flutterwaveClient = payment.NewFlutterwaveClient(cfg.FlutterwaveSecretKey)
		logger.Info("Flutterwave client initialized")
	}

	// Initialize email client
	var sendGridClient *email.SendGridClient
	if cfg.SendGridAPIKey != "" {
		sendGridClient = email.NewSendGridClient(cfg.SendGridAPIKey, cfg.FromEmail, cfg.AppName)
		logger.Info("SendGrid client initialized")
	}

	// Initialize SMS client
	var twilioClient *sms.TwilioClient
	if cfg.TwilioAccountSID != "" && cfg.TwilioAuthToken != "" {
		twilioClient = sms.NewTwilioClient(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioPhoneNumber)
		logger.Info("Twilio client initialized")
	}

	// Initialize services
	authService := services.NewAuthService(cfg.DB, cfg.Config)
	studentService := services.NewStudentService(cfg.DB)
	attendanceService := services.NewAttendanceService(cfg.DB)
	fraudService := services.NewFraudService(cfg.DB)
	payoutService := services.NewPayoutService(
		cfg.DB,
		queueManager,
		paystackClient,
		flutterwaveClient,
		bankBulkClient,
		fraudService,
	)
	notificationService := services.NewNotificationService(
		cfg.DB,
		queueManager,
		sendGridClient,
		twilioClient,
	)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)
	roleMiddleware := middleware.NewRoleMiddleware()
	loggingMiddleware := middleware.NewLoggingMiddleware(logger)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(cfg.Redis, cfg.RateLimitPerMinute)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	studentHandler := handlers.NewStudentHandler(studentService, attendanceService)
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService, studentService)
	payoutHandler := handlers.NewPayoutHandler(payoutService)
	webhookHandler := handlers.NewWebhookHandler(cfg.DB)

	// Initialize workers
	notificationWorker := workers.NewNotificationWorker(queueManager, notificationService)
	notificationWorker.Start()

	// Initialize schedulers
	payoutScheduler := scheduler.NewPayoutScheduler(payoutService, cfg.DB)
	payoutScheduler.Start()
	defer payoutScheduler.Stop()

	monthlySummaryScheduler := scheduler.NewMonthlySummaryScheduler(nil, notificationService, cfg.DB)
	monthlySummaryScheduler.Start()
	defer monthlySummaryScheduler.Stop()

	// Setup Gin router
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware.Logger())
	router.Use(rateLimitMiddleware.RateLimiter())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
			"app":    cfg.AppName,
			"env":    cfg.AppEnv,
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Webhook routes (public but verified by signature)
		webhook := api.Group("/webhook")
		{
			webhook.POST("/paystack", webhookHandler.HandlePaystackWebhook)
			webhook.POST("/flutterwave", webhookHandler.HandleFlutterwaveWebhook)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(authMiddleware.Authenticate())
		{
			// Auth
			protected.POST("/auth/logout", authHandler.Logout)
			protected.GET("/auth/me", authHandler.GetMe)
			protected.POST("/auth/change-password", authHandler.ChangePassword)

			// Student routes
			students := protected.Group("/students")
			{
				students.GET("/me", studentHandler.GetMyProfile)
				students.GET("/me/attendance", studentHandler.GetMyAttendance)
				students.GET("/:id", roleMiddleware.RequireAdminOrFinance(), studentHandler.GetStudent)
				students.GET("/:id/attendance", roleMiddleware.RequireAdminOrFinance(), studentHandler.GetStudentAttendance)
				students.GET("", roleMiddleware.RequireAdminOrFinance(), studentHandler.GetAllStudents)
				students.POST("", roleMiddleware.RequireAdmin(), studentHandler.CreateStudent)
				students.PUT("/:id", roleMiddleware.RequireAdmin(), studentHandler.UpdateStudent)
				students.PUT("/:id/bank-details", studentHandler.UpdateBankDetails)
			}

			// Attendance routes
			attendance := protected.Group("/attendance")
			attendance.Use(roleMiddleware.RequireAdminOrFinance())
			{
				attendance.POST("", attendanceHandler.MarkAttendance)
				attendance.POST("/bulk", attendanceHandler.BulkMarkAttendance)
				attendance.GET("/:id", attendanceHandler.GetAttendance)
				attendance.GET("/student", attendanceHandler.GetStudentAttendance)
				attendance.GET("/summary", attendanceHandler.GetAttendanceSummary)
				attendance.GET("/low-attendance", attendanceHandler.GetLowAttendance)
			}

			// Payout routes
			payouts := protected.Group("/payouts")
			{
				payouts.GET("/me", roleMiddleware.RequireStudent(), payoutHandler.GetMyPayouts)
				payouts.GET("/student/:student_id", roleMiddleware.RequireAdminOrFinance(), payoutHandler.GetStudentPayouts)
				payouts.GET("/batch/:batch_id", roleMiddleware.RequireAdminOrFinance(), payoutHandler.GetPayoutsByBatch)
				payouts.GET("/statistics", roleMiddleware.RequireAdminOrFinance(), payoutHandler.GetPayoutStatistics)

				// Admin only
				adminPayouts := payouts.Group("/")
				adminPayouts.Use(roleMiddleware.RequireAdmin())
				{
					adminPayouts.POST("/batch", payoutHandler.CreatePayoutBatch)
					adminPayouts.POST("/approve", payoutHandler.ApprovePayouts)
					adminPayouts.POST("/reject", payoutHandler.RejectPayouts)
				}
			}
		}
	}

	// Start server
	port := ":" + cfg.AppPort
	logger.Infof("Server starting on port %s", port)

	// Graceful shutdown
	srv := &http.Server{
		Addr:    port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Close database connection
	cfg.Close()

	logger.Info("Server stopped")
}
