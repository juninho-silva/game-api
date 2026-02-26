package main

import (
	"context"
	"game-api/configs"
	"game-api/internal/handlers"
	"game-api/internal/middleware"
	"game-api/internal/repository"
	"game-api/internal/services"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := configs.LoadConfig()

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := setupRouter(cfg)
	srv := createServer(cfg, router)

	startServer(srv)
	waitForShutdown(srv)
}

func setupRouter(cfg *configs.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())

	gameRepo := repository.NewGameStorage()
	gameSvc := services.NewGameService(gameRepo)
	gameHandler := handlers.NewGameHandler(gameSvc)
	healthHandler := handlers.NewHealthHandler()

	registerRoutes(router, gameHandler, healthHandler)

	return router
}

func registerRoutes(r *gin.Engine, gh *handlers.GameHandler, hh *handlers.HealthHandler) {
	r.GET("/health", hh.CheckHealth)
	r.GET("/ready", hh.CheckReadiness)

	api := r.Group("/api/v1")
	{
		gamesGroup := api.Group("/games")
		{
			gamesGroup.GET("", gh.ListGames)
			gamesGroup.GET("/:id", gh.GetGameByID)
			gamesGroup.POST("", gh.AddGame)
			gamesGroup.PUT("/:id", gh.ModifyGame)
			gamesGroup.DELETE("/:id", gh.RemoveGame)
		}
	}
}

func createServer(cfg *configs.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:           cfg.ServerAddress,
		Handler:        handler,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
}

func startServer(srv *http.Server) {
	go func() {
		log.Printf("Starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()
}

func waitForShutdown(srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Initiating graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}

	log.Println("Server shutdown complete")
}
