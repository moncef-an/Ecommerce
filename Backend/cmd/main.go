package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"

	_ "github.com/moncef-an/ecom/docs"
	cart "github.com/moncef-an/ecom/internal/cart"
	categories "github.com/moncef-an/ecom/internal/categories"
	"github.com/moncef-an/ecom/internal/database"
	"github.com/moncef-an/ecom/internal/database/sqlc"
	"github.com/moncef-an/ecom/internal/middleware"
	order "github.com/moncef-an/ecom/internal/order"
	product "github.com/moncef-an/ecom/internal/product"
	"github.com/moncef-an/ecom/internal/redis"
	"github.com/moncef-an/ecom/internal/routes"
	user "github.com/moncef-an/ecom/internal/user"
)


func main() {
	app := fiber.New()

	// 1. Panic Recovery Middleware (prevents process crashes on unhandled errors)
	app.Use(recover.New())

	// 2. Audit & Access Logger
	app.Use(logger.New())

	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file")
	}

	// 3. Secure Cross-Origin Resource Sharing (CORS) Configuration
	allowedOrigins := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	}
	if envOrigin := os.Getenv("CLIENT_ORIGIN"); envOrigin != "" {
		for _, o := range strings.Split(envOrigin, ",") {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				allowedOrigins = append(allowedOrigins, trimmed)
			}
		}
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		AllowCredentials: true,
	}))

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dbUser := os.Getenv("DB_USER")
		if dbUser == "" {
			dbUser = "root"
		}
		dbHost := os.Getenv("DB_HOST")
		if dbHost == "" {
			dbHost = "localhost"
		}
		dbPort := os.Getenv("DB_PORT")
		if dbPort == "" {
			dbPort = "3306"
		}
		dbPassword := os.Getenv("DB_PASSWORD")
		dbName := os.Getenv("DB_NAME")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPassword, dbHost, dbPort, dbName)
	}

	password := os.Getenv("REDIS_PASSWORD")
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	if err := database.Connect(dsn); err != nil {
		log.Fatalf("could not connect to the database: %v", err)
	}

	if err := redis.Connect(password, addr); err != nil {
		log.Fatalf("could not connect to redis: %v", err)
	}

	db := database.GetDB()
	sqlDB := database.GetSQLDB()
	sqlQueries := sqlc.New(sqlDB)
	rdb := redis.GetRedis()
	rateLimiter := middleware.NewRedisRateLimiter(rdb)

	// User Layer (sqlc)
	cache := user.NewUserRedisStore(rdb)
	userRepo := user.NewUserRepository(sqlQueries)
	userSvc := user.NewUserService(userRepo, cache)
	userHandler := user.NewUserHandler(userSvc)

	// Categories Layer (sqlc)
	categoryRepo := categories.NewCategoryRepository(sqlQueries)
	categorySvc := categories.NewCategoryService(categoryRepo)
	categoryHandler := categories.NewCategoryHandler(categorySvc)

	// Product Layer (sqlc)
	newProductCache := product.NewProductCache(rdb)
	productRepo := product.NewProductRepository(sqlQueries)
	productSvc := product.NewProductService(productRepo, categoryRepo, newProductCache)
	productHandler := product.NewProductHandler(productSvc)

	// Order Layer
	orderRepo := order.NewRepository(db)
	orderSvc := order.NewService(orderRepo)
	orderHandler := order.NewHandler(orderSvc)

	// Cart Layer (sqlc)
	cartRepo := cart.NewRepository(sqlDB, sqlQueries)
	cartSvc := cart.NewCartService(cartRepo)
	cartHandler := cart.NewCartHandler(cartSvc)

	// Routes Setup
	routes.SetupRoutes(app, userHandler, categoryHandler, productHandler, orderHandler, cartHandler, rateLimiter)

	// Swagger Setup
	app.Get("/swagger/*", swaggo.HandlerDefault)

	log.Fatal(app.Listen(":3030"))
}
