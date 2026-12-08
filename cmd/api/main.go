package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"addis-eats-api/internal/authentication"
	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
	"addis-eats-api/internal/user"
)

type config struct {
	addr    string
	env     string
	origins []string
}

// application holds the dependencies shared by handlers.
type application struct {
	config  config
	logger  *slog.Logger
	dishes  menu.DishReader
	orders  order.OrderStore
	users   user.Store
	tokens  *auth.TokenService
	limiter *rateLimiter
}

func corsOrigins() []string {
	raw := os.Getenv("CORS_ORIGINS")
	if raw == "" {
		raw = "http://localhost:3000"
	}

	var origins []string
	for _, origin := range strings.Split(raw, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}

func main() {
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if env != "development" {
			logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
			logger.Error("JWT_SECRET must be set outside development")
			os.Exit(1)
		}
		jwtSecret = "development-only-secret-change-before-deploying"
	}
	if env != "development" && len(jwtSecret) < 32 {
		logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
		logger.Error("JWT_SECRET must be at least 32 characters outside development")
		os.Exit(1)
	}

	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	logger := slog.New(handler)

	users := user.NewMemoryStore()
	if env != "development" {
		users = user.NewEmptyMemoryStore()
	}

	app := &application{
		config:  config{addr: addr, env: env, origins: corsOrigins()},
		logger:  logger,
		dishes:  menu.NewMemoryStore(),
		orders:  order.NewMemoryStore(),
		users:   users,
		tokens:  auth.NewTokenService(jwtSecret),
		limiter: newRateLimiter(),
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Info("starting server", "addr", addr, "env", env, "version", "1.0.0")
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server startup failed", "err", err)
		os.Exit(1)
	}
}
