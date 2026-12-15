/*
Marketly - Open Source E-commerce Platform
Created by Dennis Gyurics
https://github.com/dgyurics/marketly
Licensed under MIT License
*/
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dgyurics/marketly/db"
	"github.com/dgyurics/marketly/middleware"
	"github.com/dgyurics/marketly/repositories"
	"github.com/dgyurics/marketly/routes"
	"github.com/dgyurics/marketly/services"
	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load environment variables
	utilities.LoadDotEnv()

	// Root context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	config := utilities.LoadConfig()

	// Initialize logger
	utilities.InitLogger(config.Logger)

	// Initialize unique ID generator
	utilities.InitIDGenerator(config.MachineID)

	// Initialize database connection
	dbPool := db.Connect(config.Database)

	// Run database migrations
	if err := db.RunMigrations(dbPool); err != nil {
		slog.Error("Failed to run migrations", "error", err)
		os.Exit(1)
	}
	if err := createInitialAdmin(ctx, repositories.NewUserRepository(dbPool), config.Environment); err != nil {
		slog.Error("Failed to create initial administrator", "error", err)
		os.Exit(1)
	}

	// Initialize services
	services := initializeServices(dbPool, config)

	// Start schedule service
	go services.Schedule.Start(ctx)

	// Initialize and start server
	server := initializeServer(config, services)
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			slog.Error("Server error", "error", err)
		}
	}()
	gracefulShutdown(server, cancel)
}

type initialAdminRepository interface {
	GetAllAdmins(context.Context) ([]types.User, error)
	CreateUser(context.Context, *types.User) error
}

func createInitialAdmin(ctx context.Context, repo initialAdminRepository, environment types.Environment) error {
	admins, err := repo.GetAllAdmins(ctx)
	if err != nil || len(admins) > 0 {
		return err
	}

	email, password := os.Getenv("INITIAL_ADMIN_EMAIL"), os.Getenv("INITIAL_ADMIN_PASSWORD")
	if environment == types.Development && email == "" && password == "" {
		email, password = "admin@marketly.com", "admin"
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return fmt.Errorf("set INITIAL_ADMIN_EMAIL to a valid email address")
	}
	if environment != types.Development && len(password) < 12 {
		return fmt.Errorf("set INITIAL_ADMIN_PASSWORD to at least 12 characters")
	}
	if password == "" {
		return fmt.Errorf("set INITIAL_ADMIN_PASSWORD")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash initial administrator password: %w", err)
	}
	id, err := utilities.GenerateIDString()
	if err != nil {
		return err
	}
	passwordHash := string(hash)
	return repo.CreateUser(ctx, &types.User{ID: id, Email: &email, PasswordHash: &passwordHash, Role: types.RoleAdmin, Verified: true})
}

// initializeServer sets up the database, services, and HTTP server
func initializeServer(config types.Config, services servicesContainer) *http.Server {
	// create middleware
	authorizer := middleware.NewAccessControl(services.JWT)
	rateLimit := middleware.NewRateLimit(services.RateLimit, config.RateLimit)

	// create concrete ServeMux for route registration
	mux := http.NewServeMux()
	baseRouter := routes.NewRouter(mux, authorizer, rateLimit)

	// create routes
	routes.RegisterAllRoutes(
		routes.NewAddressRoutes(services.Address, services.Shipping, baseRouter),
		routes.NewShippingZoneRoutes(services.Shipping, baseRouter),
		routes.NewCartRoutes(services.Cart, baseRouter),
		routes.NewCategoryRoutes(services.Category, baseRouter),
		routes.NewConversationRoutes(services.Conversation, baseRouter),
		routes.NewHealthRoutes(baseRouter),
		routes.NewImageRoutes(services.Image, services.ImageTransform, services.Product, config.Image, baseRouter),
		routes.NewOrderRoutes(config.AppMetadata.PaymentOptions, services.Order, services.Tax, services.Payment, services.Cart, services.Address, services.User, services.Notification, baseRouter),
		routes.NewPasswordRoutes(services.Password, services.User, services.Notification, baseRouter),
		routes.NewPaymentRoutes(services.Payment, services.Cart, config.AppMetadata, baseRouter),
		routes.NewProductRoutes(services.Product, services.Assistant, baseRouter),
		routes.NewRegistrationRoutes(services.User, services.Registration, services.JWT, services.Refresh, services.Notification, baseRouter),
		routes.NewTaxRoutes(services.Cart, services.Tax, baseRouter),
		routes.NewUserRoutes(services.User, services.JWT, services.Refresh, baseRouter),
		routes.NewOfferRoutes(services.Offer, baseRouter),
		routes.NewConfigRoutes(config.AppMetadata, baseRouter),
	)

	// wrap mux with middleware after routes are registered
	handler := middleware.RequestLog(mux)

	// Create and return the server
	srvCfg := config.Server
	return &http.Server{
		Addr:           srvCfg.Addr,
		Handler:        handler,
		ReadTimeout:    srvCfg.ReadTimeout,
		WriteTimeout:   srvCfg.WriteTimeout,
		IdleTimeout:    srvCfg.IdleTimeout,
		MaxHeaderBytes: srvCfg.MaxHeaderBytes,
		ErrorLog:       srvCfg.ErrorLog,
	}
}

// initializeServices creates all services and repositories
func initializeServices(db *sql.DB, config types.Config) servicesContainer {
	// create database repositories
	addressRepository := repositories.NewAddressRepository(db)
	userRepository := repositories.NewUserRepository(db)
	categoryRepository := repositories.NewCategoryRepository(db)
	productRepository := repositories.NewProductRepository(db)
	cartRepository := repositories.NewCartRepository(db)
	orderRepository := repositories.NewOrderRepository(db)
	passwordRepository := repositories.NewPasswordRepository(db)
	rateLimitRepository := repositories.NewRateLimitRepository(db)
	refreshTokenRepository := repositories.NewRefreshRepository(db)
	taxRepository := repositories.NewTaxRepository(db)
	imageRepository := repositories.NewImageRepository(db)
	shippingZoneRepository := repositories.NewShippingZoneRepository(db)
	offerRepository := repositories.NewOfferRepository(db)
	conversationRepository := repositories.NewConversationRepository(db)
	registrationRepository := repositories.NewRegistrationRepository(db)

	// create HTTP client
	httpClient := &http.Client{Timeout: config.HTTPClientTimeout}

	// create services
	templateService := services.NewTemplateService()
	conversationService := services.NewConversationService(conversationRepository)
	emailService := services.NewEmailService(config.Email)
	notificationService := services.NewNotificationService(emailService, templateService, conversationService, config.BaseURL)
	addressService := services.NewAddressService(addressRepository)
	shippingZoneService := services.NewShippingZoneService(shippingZoneRepository)
	userService := services.NewUserService(userRepository)
	categoryService := services.NewCategoryService(categoryRepository)
	productService := services.NewProductService(productRepository)
	cartService := services.NewCartService(cartRepository, userRepository)
	paymentService := services.NewPaymentService(httpClient, config.Payment, notificationService, userService, orderRepository, cartRepository)
	scheduleService := services.NewScheduleService(db, paymentService)
	orderService := services.NewOrderService(httpClient, orderRepository, cartRepository, paymentService)
	imageService := services.NewImageService(imageRepository, config.Image)
	imageTransformService := services.NewImageTransformService(httpClient, config.ImageTransform)
	assistantService := services.NewAssistantService(productRepository, httpClient, config.Assistant, config.Image.ImageUploadPath)
	passwordService := services.NewPasswordService(passwordRepository, config.Auth.HMACSecret)
	rateLimitService := services.NewRateLimitService(rateLimitRepository)
	refreshService := services.NewRefreshService(refreshTokenRepository, config.Auth)
	registrationService := services.NewRegistrationService(registrationRepository)
	jwtService := services.NewJWTService(config.JWT)
	taxService := services.NewTaxService(httpClient, taxRepository, config.Payment)
	offerService := services.NewOfferService(productRepository, offerRepository, userService, productService, notificationService)

	return servicesContainer{
		Address:        addressService,
		Category:       categoryService,
		Cart:           cartService,
		Conversation:   conversationService,
		Image:          imageService,
		ImageTransform: imageTransformService,
		JWT:            jwtService,
		Notification:   notificationService,
		Order:          orderService,
		Password:       passwordService,
		Payment:        paymentService,
		Product:        productService,
		Assistant:      assistantService,
		Offer:          offerService,
		RateLimit:      rateLimitService,
		Refresh:        refreshService,
		Registration:   registrationService,
		Shipping:       shippingZoneService,
		Schedule:       scheduleService,
		Tax:            taxService,
		User:           userService,
	}
}

// servicesContainer holds all service dependencies
type servicesContainer struct {
	Address        services.AddressService
	Cart           services.CartService
	Category       services.CategoryService
	Conversation   services.ConversationService
	Image          services.ImageService
	ImageTransform services.ImageTransformService
	JWT            services.JWTService
	Notification   services.NotificationService
	Offer          services.OfferService
	Order          services.OrderService
	Password       services.PasswordService
	Payment        services.PaymentService
	Product        services.ProductService
	Assistant      services.AssistantService
	RateLimit      services.RateLimitService
	Refresh        services.RefreshService
	Registration   services.RegistrationService
	Shipping       services.ShippingZoneService
	Schedule       services.ScheduleService
	Tax            services.TaxService
	User           services.UserService
}

// gracefulShutdown handles termination signals and gracefully shuts down the server.
// It does so by waiting for all active connections to finish, or until a timeout is reached.
// If the timeout is reached, the server is forcefully shut down.
func gracefulShutdown(server *http.Server, cancel context.CancelFunc) {
	// Listen for OS signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Wait for a signal
	<-stop
	slog.Info("Shutdown signal received")

	// Cancel root context
	cancel()

	// Create a context with timeout for shutdown
	ctx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	// Gracefully shutdown the server
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server shutdown failed", "error", err)
	} else {
		slog.Info("Server gracefully stopped")
	}
}
