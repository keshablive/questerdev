package main

import (
	"context"
	"log"
	"os"
	"time"

	iamControllers "quester/internal/modules/iam/controllers"
	iamModels "quester/internal/modules/iam/models"
	iamRepositories "quester/internal/modules/iam/repositories"
	iamRoutes "quester/internal/modules/iam/routes"
	iamServices "quester/internal/modules/iam/services"

	questControllers "quester/internal/modules/quest/controllers"
	questModels "quester/internal/modules/quest/models"
	questRepositories "quester/internal/modules/quest/repositories"
	questRoutes "quester/internal/modules/quest/routes"
	questServices "quester/internal/modules/quest/services"

	gamificationControllers "quester/internal/modules/gamification/controllers"
	gamificationJobs "quester/internal/modules/gamification/jobs"
	gamificationModels "quester/internal/modules/gamification/models"
	gamificationRepositories "quester/internal/modules/gamification/repositories"
	gamificationRoutes "quester/internal/modules/gamification/routes"
	gamificationServices "quester/internal/modules/gamification/services"
	gamificationSubscribers "quester/internal/modules/gamification/subscribers"

	notificationControllers "quester/internal/modules/notification/controllers"
	notificationModels "quester/internal/modules/notification/models"
	notificationRepositories "quester/internal/modules/notification/repositories"
	notificationRoutes "quester/internal/modules/notification/routes"
	notificationServices "quester/internal/modules/notification/services"
	notificationSubscribers "quester/internal/modules/notification/subscribers"
	notificationWS "quester/internal/modules/notification/websocket"

	lmsControllers "quester/internal/modules/lms/controllers"
	lmsModels "quester/internal/modules/lms/models"
	lmsRepositories "quester/internal/modules/lms/repositories"
	lmsRoutes "quester/internal/modules/lms/routes"
	lmsServices "quester/internal/modules/lms/services"
	lmsSubscribers "quester/internal/modules/lms/subscribers"

	socialControllers "quester/internal/modules/social/controllers"
	socialModels "quester/internal/modules/social/models"
	socialRepositories "quester/internal/modules/social/repositories"
	socialRoutes "quester/internal/modules/social/routes"
	socialServices "quester/internal/modules/social/services"

	streamingControllers "quester/internal/modules/streaming/controllers"
	streamingModels "quester/internal/modules/streaming/models"
	streamingRepositories "quester/internal/modules/streaming/repositories"
	streamingRoutes "quester/internal/modules/streaming/routes"
	streamingServices "quester/internal/modules/streaming/services"

	marketplaceControllers "quester/internal/modules/marketplace/controllers"
	marketplaceModels "quester/internal/modules/marketplace/models"
	marketplaceRepositories "quester/internal/modules/marketplace/repositories"
	marketplaceRoutes "quester/internal/modules/marketplace/routes"
	marketplaceServices "quester/internal/modules/marketplace/services"

	messagingControllers "quester/internal/modules/messaging/controllers"
	messagingModels "quester/internal/modules/messaging/models"
	messagingRepositories "quester/internal/modules/messaging/repositories"
	messagingRoutes "quester/internal/modules/messaging/routes"
	messagingServices "quester/internal/modules/messaging/services"

	"quester/internal/shared/config"
	"quester/internal/shared/database"
	"quester/internal/shared/email"
	"quester/internal/shared/events"
	"quester/internal/shared/jwt"
	"quester/internal/shared/logging"
	"quester/internal/shared/metrics"
	sharedMiddleware "quester/internal/shared/middleware"
	"quester/internal/shared/oauth"
	sharedRedis "quester/internal/shared/redis"
	"quester/internal/shared/validation"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.LoadWithDefaults()

	// Initialize validation
	validation.Init()

	// Initialize JWT
	jwt.Init(&jwt.Config{
		Secret:        cfg.JWTSecret,
		Expiry:        cfg.JWTExpiry,
		RefreshExpiry: cfg.JWTRefreshExpiry,
		Issuer:        "quester",
	})

	// Connect to database
	ctx := context.Background()
	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Transaction Manager
	tm := database.NewGormTransactionManager(db)

	// Auto-migrate IAM models
	if err := db.AutoMigrate(
		&iamModels.User{},
		&iamModels.Role{},
		&iamModels.Permission{},
		&iamModels.Session{},
		&iamModels.PasswordReset{},
	); err != nil {
		log.Fatalf("Failed to run IAM migrations: %v", err)
	}

	// Auto-migrate Quest models
	if err := db.AutoMigrate(
		&questModels.Quest{},
		&questModels.Step{},
		&questModels.Enrollment{},
		&questModels.Progress{},
	); err != nil {
		log.Fatalf("Failed to run Quest migrations: %v", err)
	}

	// Auto-migrate Gamification models
	if err := db.AutoMigrate(
		&gamificationModels.XPTransaction{},
		&gamificationModels.Level{},
		&gamificationModels.LevelThreshold{},
		&gamificationModels.Badge{},
		&gamificationModels.UserBadge{},
		&gamificationModels.Leaderboard{},
	); err != nil {
		log.Fatalf("Failed to run Gamification migrations: %v", err)
	}

	// Auto-migrate Notification models
	if err := db.AutoMigrate(
		&notificationModels.Notification{},
		&notificationModels.Template{},
		&notificationModels.UserPreference{},
	); err != nil {
		log.Fatalf("Failed to run Notification migrations: %v", err)
	}

	// Auto-migrate LMS models
	if err := db.AutoMigrate(
		&lmsModels.Course{},
		&lmsModels.Lesson{},
		&lmsModels.Assessment{},
		&lmsModels.Certificate{},
		&lmsModels.Enrollment{},
		&lmsModels.LessonProgress{},
		&lmsModels.CoursePrerequisite{},
		&lmsModels.AssessmentAttempt{},
		&lmsModels.VideoProgress{},
	); err != nil {
		log.Fatalf("Failed to run LMS migrations: %v", err)
	}

	// Auto-migrate Social models
	if err := db.AutoMigrate(
		&socialModels.Post{},
		&socialModels.Comment{},
		&socialModels.Like{},
		&socialModels.Follow{},
	); err != nil {
		log.Fatalf("Failed to run Social migrations: %v", err)
	}

	// Auto-migrate Streaming models
	if err := db.AutoMigrate(
		&streamingModels.Streamer{},
		&streamingModels.Stream{},
		&streamingModels.VOD{},
		&streamingModels.Recording{},
		&streamingModels.WatchProgress{},
	); err != nil {
		log.Fatalf("Failed to run Streaming migrations: %v", err)
	}

	// Auto-migrate Marketplace models
	if err := db.AutoMigrate(
		&marketplaceModels.Product{},
		&marketplaceModels.Order{},
		&marketplaceModels.OrderItem{},
		&marketplaceModels.Cart{},
		&marketplaceModels.CartItem{},
		&marketplaceModels.Listing{},
	); err != nil {
		log.Fatalf("Failed to run Marketplace migrations: %v", err)
	}

	// Auto-migrate Messaging models
	if err := db.AutoMigrate(
		&messagingModels.Conversation{},
		&messagingModels.Participant{},
		&messagingModels.Message{},
	); err != nil {
		log.Fatalf("Failed to run Messaging migrations: %v", err)
	}

	// Connect to Redis
	redisClient, err := sharedRedis.Connect(ctx)
	var eventBus *events.EventBus
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
		// Continue without Redis - events will only work locally
		eventBus = events.NewEventBus(nil)
	} else {
		// Initialize event bus with Redis
		events.Init(redisClient)
		eventBus = events.NewEventBus(redisClient)
	}

	// ========================
	// Initialize IAM Module
	// ========================
	userRepo := iamRepositories.NewUserRepository(db)
	sessionRepo := iamRepositories.NewSessionRepository(db)
	resetRepo := iamRepositories.NewPasswordResetRepository(db)
	roleRepo := iamRepositories.NewRoleRepository(db)
	permissionRepo := iamRepositories.NewPermissionRepository(db)

	// Initialize email service
	emailService := email.NewResendClient(email.ResendConfig{
		APIKey:      cfg.ResendAPIKey,
		FromAddress: cfg.ResendFromAddress,
		FromName:    cfg.ResendFromName,
	})
	if emailService.IsConfigured() {
		log.Println("📧 Resend email service configured")
	} else {
		log.Println("⚠️  Resend email service not configured (RESEND_API_KEY not set)")
	}

	// Initialize OAuth clients
	googleClient := oauth.NewGoogleClient(cfg.GoogleClientID)
	appleClient := oauth.NewAppleClient(oauth.AppleConfig{
		ClientID: cfg.AppleClientID,
		TeamID:   cfg.AppleTeamID,
		KeyID:    cfg.AppleKeyID,
	})
	if googleClient.IsConfigured() {
		log.Println("🔑 Google OAuth configured")
	} else {
		log.Println("⚠️  Google OAuth not configured (GOOGLE_CLIENT_ID not set)")
	}
	if appleClient.IsConfigured() {
		log.Println("🍎 Apple Sign In configured")
	} else {
		log.Println("⚠️  Apple Sign In not configured (APPLE_CLIENT_ID not set)")
	}

	userService := iamServices.NewUserService(userRepo, tm)
	authService := iamServices.NewAuthService(userRepo, sessionRepo, resetRepo, emailService, cfg.FrontendURL, googleClient, appleClient, tm)
	roleService := iamServices.NewRoleService(roleRepo, permissionRepo, tm)

	userController := iamControllers.NewUserController(userService)
	authController := iamControllers.NewAuthController(authService)
	roleController := iamControllers.NewRoleController(roleService)

	// Set permission checker for RBAC middleware
	sharedMiddleware.SetPermissionChecker(&permissionCheckerImpl{permissionRepo: permissionRepo})

	// ========================
	// Initialize Quest Module
	// ========================
	questRepo := questRepositories.NewQuestRepository(db)
	stepRepo := questRepositories.NewStepRepository(db)
	enrollmentRepo := questRepositories.NewEnrollmentRepository(db)
	progressRepo := questRepositories.NewProgressRepository(db)

	questService := questServices.NewQuestService(questRepo, stepRepo, enrollmentRepo, tm)
	stepService := questServices.NewStepService(questRepo, stepRepo, tm)
	enrollmentService := questServices.NewEnrollmentService(questRepo, stepRepo, enrollmentRepo, eventBus, tm)
	progressService := questServices.NewProgressService(questRepo, stepRepo, enrollmentRepo, progressRepo, eventBus, tm)

	questController := questControllers.NewQuestController(questService)
	stepController := questControllers.NewStepController(stepService)
	enrollmentController := questControllers.NewEnrollmentController(enrollmentService)
	progressController := questControllers.NewProgressController(progressService)
	quizService := questServices.NewQuizService(stepRepo, progressRepo, enrollmentRepo, eventBus, tm)
	quizController := questControllers.NewQuizController(quizService)

	// ========================
	// Initialize Gamification Module
	// ========================
	xpRepo := gamificationRepositories.NewXPRepository(db)
	levelRepo := gamificationRepositories.NewLevelRepository(db)
	badgeRepo := gamificationRepositories.NewBadgeRepository(db)
	userBadgeRepo := gamificationRepositories.NewUserBadgeRepository(db)
	leaderboardRepo := gamificationRepositories.NewLeaderboardRepository(db)

	xpService := gamificationServices.NewXPService(xpRepo, levelRepo, eventBus, tm)
	levelService := gamificationServices.NewLevelService(levelRepo, tm)
	badgeService := gamificationServices.NewBadgeService(badgeRepo, userBadgeRepo, eventBus, tm)
	leaderboardService := gamificationServices.NewLeaderboardService(leaderboardRepo, tm)

	gamificationController := gamificationControllers.NewGamificationController(xpService, levelService, badgeService, leaderboardService)
	adminController := gamificationControllers.NewAdminController(xpService, badgeService)

	// Initialize gamification event subscribers
	gamificationSub := gamificationSubscribers.NewGamificationSubscriber(xpService, levelService)
	gamificationSub.Subscribe(eventBus)

	// Start background jobs
	leaderboardJob := gamificationJobs.NewLeaderboardUpdateJob(leaderboardService, db, 5*time.Minute)
	leaderboardJob.Start()

	// ========================
	// Initialize Notification Module
	// ========================
	notificationRepo := notificationRepositories.NewNotificationRepository(db)
	templateRepo := notificationRepositories.NewTemplateRepository(db)
	preferenceRepo := notificationRepositories.NewPreferenceRepository(db)

	notificationService := notificationServices.NewNotificationService(notificationRepo, templateRepo, preferenceRepo, tm)
	templateService := notificationServices.NewTemplateService(templateRepo, tm)

	notificationController := notificationControllers.NewNotificationController(notificationService)
	templateController := notificationControllers.NewTemplateController(templateService)
	preferenceController := notificationControllers.NewPreferenceController(preferenceRepo)

	// Initialize WebSocket hub
	wsHub := notificationWS.NewHub(redisClient)
	go wsHub.Run()

	// Initialize notification event subscribers
	notificationSub := notificationSubscribers.NewNotificationSubscriber(notificationService, wsHub)
	notificationSub.Subscribe(eventBus)

	// ========================
	// Initialize LMS Module
	// ========================
	lmsCourseRepo := lmsRepositories.NewCourseRepository(db)
	lmsLessonRepo := lmsRepositories.NewLessonRepository(db)
	lmsEnrollmentRepo := lmsRepositories.NewEnrollmentRepository(db)
	lmsProgressRepo := lmsRepositories.NewProgressRepository(db)
	lmsAssessmentRepo := lmsRepositories.NewAssessmentRepository(db)
	lmsCertificateRepo := lmsRepositories.NewCertificateRepository(db)

	lmsCourseService := lmsServices.NewCourseService(lmsCourseRepo, lmsEnrollmentRepo, tm)
	lmsLessonService := lmsServices.NewLessonService(lmsLessonRepo, lmsProgressRepo, lmsEnrollmentRepo, eventBus, tm)
	lmsEnrollmentService := lmsServices.NewEnrollmentService(lmsCourseRepo, lmsEnrollmentRepo, eventBus, tm)
	lmsAssessmentService := lmsServices.NewAssessmentService(lmsAssessmentRepo, lmsProgressRepo, eventBus, tm)
	lmsCertificateService := lmsServices.NewCertificateService(lmsCertificateRepo, lmsCourseRepo, tm)

	lmsCourseController := lmsControllers.NewCourseController(lmsCourseService, lmsEnrollmentService)
	lmsLessonController := lmsControllers.NewLessonController(lmsLessonService)
	lmsAssessmentController := lmsControllers.NewAssessmentController(lmsAssessmentService)
	lmsAdminController := lmsControllers.NewAdminController(lmsCourseService, lmsLessonService, lmsAssessmentService)
	lmsCertificateController := lmsControllers.NewCertificateController(lmsCertificateService)

	// Initialize LMS event subscribers
	lmsSub := lmsSubscribers.NewLMSSubscriber(lmsCertificateService)
	lmsSub.Subscribe(eventBus)

	// ========================
	// Initialize Social Module
	// ========================
	postRepo := socialRepositories.NewPostRepository(db)
	commentRepo := socialRepositories.NewCommentRepository(db)
	likeRepo := socialRepositories.NewLikeRepository(db)
	followRepo := socialRepositories.NewFollowRepository(db)

	postService := socialServices.NewPostService(postRepo, likeRepo, eventBus, tm)
	commentService := socialServices.NewCommentService(commentRepo, postRepo, likeRepo, eventBus, tm)
	likeService := socialServices.NewLikeService(likeRepo, postRepo, commentRepo, eventBus, tm)
	followService := socialServices.NewFollowService(followRepo, tm)

	postController := socialControllers.NewPostController(postService)
	commentController := socialControllers.NewCommentController(commentService)
	likeController := socialControllers.NewLikeController(likeService)
	followController := socialControllers.NewFollowController(followService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Quester API",
		ErrorHandler: errorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New()) // Keep Fiber logger for request logging
	app.Use(cors.New())
	app.Use(metrics.Middleware()) // Prometheus metrics

	// Security middleware
	app.Use(sharedMiddleware.SecurityHeaders())
	app.Use(sharedMiddleware.RequestID())
	app.Use(sharedMiddleware.RateLimit()) // 300 req/min default

	logging.Info("🔒 Security middleware enabled",
		"features", []string{"headers", "rate_limiting", "request_id"})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"status":  "healthy",
				"service": "quester-api",
			},
		})
	})

	// Metrics endpoint
	app.Get("/metrics", metrics.Handler())

	// API v1 routes with tenant middleware
	v1 := app.Group("/api/v1", sharedMiddleware.ExtractTenant())

	// Auth middleware for protected routes
	authMiddleware := sharedMiddleware.Auth()

	// Register IAM module routes
	iamRoutes.Register(v1, userController, authController, roleController)

	// Register Quest module routes
	questRoutes.Register(app, authMiddleware, questController, stepController, enrollmentController, progressController, quizController)

	// Register Gamification module routes
	gamificationRoutes.Register(app, authMiddleware, gamificationController, adminController)

	// Register Notification module routes
	notificationRoutes.Register(app, authMiddleware, notificationController, templateController, preferenceController)

	// Register LMS module routes
	lmsRoutes.Register(app, authMiddleware, lmsCourseController, lmsLessonController, lmsAssessmentController, lmsAdminController, lmsCertificateController)

	// Register Social module routes
	socialRoutes.Register(app, authMiddleware, postController, commentController, likeController, followController)

	// ========================
	// Initialize Streaming Module
	// ========================
	streamerRepo := streamingRepositories.NewStreamerRepository(db)
	streamRepo := streamingRepositories.NewStreamRepository(db)
	vodRepo := streamingRepositories.NewVODRepository(db)
	streamingCommentRepo := streamingRepositories.NewCommentRepository(db)
	streamingReportRepo := streamingRepositories.NewReportRepository(db)
	streamingProgressRepo := streamingRepositories.NewProgressRepository(db)

	streamService := streamingServices.NewStreamService(streamRepo, streamerRepo, streamingProgressRepo, eventBus, tm)
	vodService := streamingServices.NewVODService(vodRepo, streamerRepo, streamingCommentRepo, eventBus, tm)
	reportService := streamingServices.NewReportService(streamingReportRepo, tm)

	streamController := streamingControllers.NewStreamController(streamService)
	vodController := streamingControllers.NewVODController(vodService)
	reportController := streamingControllers.NewReportController(reportService)
	streamingAdminController := streamingControllers.NewAdminController(streamerRepo)

	// Register Streaming module routes
	streamingRoutes.Register(app, authMiddleware, streamController, vodController, reportController, streamingAdminController)

	// ========================
	// Initialize Marketplace Module
	// ========================
	productRepo := marketplaceRepositories.NewProductRepository(db)
	orderRepo := marketplaceRepositories.NewOrderRepository(db)
	cartRepo := marketplaceRepositories.NewCartRepository(db)
	listingRepo := marketplaceRepositories.NewListingRepository(db)

	productService := marketplaceServices.NewProductService(productRepo, eventBus, tm)
	cartService := marketplaceServices.NewCartService(cartRepo, productRepo, tm)
	orderService := marketplaceServices.NewOrderService(orderRepo, cartRepo, productRepo, eventBus, tm)
	listingService := marketplaceServices.NewListingService(listingRepo, eventBus, tm)

	productController := marketplaceControllers.NewProductController(productService)
	cartController := marketplaceControllers.NewCartController(cartService)
	orderController := marketplaceControllers.NewOrderController(orderService)
	listingController := marketplaceControllers.NewListingController(listingService)

	// Register Marketplace module routes
	marketplaceRoutes.Register(app, authMiddleware, productController, cartController, orderController, listingController)

	// ========================
	// Initialize Messaging Module
	// ========================
	convRepo := messagingRepositories.NewConversationRepository(db)
	messageRepo := messagingRepositories.NewMessageRepository(db)

	convService := messagingServices.NewConversationService(convRepo, messageRepo, tm)
	messageService := messagingServices.NewMessageService(messageRepo, convRepo, eventBus, tm)

	convController := messagingControllers.NewConversationController(convService)
	messageController := messagingControllers.NewMessageController(messageService)

	// Register Messaging module routes
	messagingRoutes.Register(app, authMiddleware, convController, messageController)

	// WebSocket endpoint for real-time notifications
	app.Use("/ws", notificationWS.UpgradeMiddleware())
	app.Get("/ws/notifications", notificationWS.Handler(wsHub))

	// All 9 modules registered! 🎉

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Quester API starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// errorHandler handles Fiber errors with standard response format
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		},
	})
}

// permissionCheckerImpl implements middleware.PermissionChecker
type permissionCheckerImpl struct {
	permissionRepo *iamRepositories.PermissionRepository
}

func (p *permissionCheckerImpl) HasPermission(tenantID, userID uuid.UUID, resource, action string) (bool, error) {
	ctx := context.Background()
	return p.permissionRepo.HasPermission(ctx, tenantID, userID, resource, action)
}
