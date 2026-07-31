package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"satuklik-backend/config"
	"satuklik-backend/domain/auth"
	"satuklik-backend/domain/order"
	"satuklik-backend/domain/payment"
	"satuklik-backend/domain/product"
	"satuklik-backend/domain/user"
	"satuklik-backend/pkg/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer db.Close()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
	AllowOrigins:     []string{cfg.FrontendURL},
	AllowCredentials: true,
	AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
	AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))
	
	e.GET("/ping", func(c echo.Context) error {
		if err := db.Ping(); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"message": "database not responding",
			})
		}
		return c.JSON(http.StatusOK, map[string]string{
			"message": "pong! server is running",
		})
	})

	userRepo := user.NewPostgresRepository(db)
	authService := auth.NewService(cfg, userRepo)
	authHandler := auth.NewHandler(authService, cfg.AppEnv == "production", cfg.FrontendURL)
	auth.RegisterRoutes(e, authHandler, cfg.JWTSecret)
	productRepo := product.NewPostgresRepository(db)
	productService := product.NewService(productRepo)
	productHandler := product.NewHandler(productService)
	product.RegisterRoutes(e, productHandler, cfg.JWTSecret)

	orderRepo := order.NewPostgresRepository(db)
	xenditProvider := payment.NewXenditProvider(cfg.XenditSecretKey, cfg.XenditCallbackToken)
	orderService := order.NewService(orderRepo, productRepo, xenditProvider)
	orderHandler := order.NewHandler(orderService)
	order.RegisterRoutes(e, orderHandler, cfg.JWTSecret)


	log.Printf("server starting on port %s", cfg.ServerPort)
	e.Logger.Fatal(e.Start(":" + cfg.ServerPort))
}
