package main

import (
	"net/http"

	_ "addis-eats-api/docs"
	"addis-eats-api/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Addis Eats API
// @version 1.0
// @description Food delivery API for Addis Ababa.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey bearerAuth
// @in header
// @name Authorization
// @description Enter 'Bearer ' followed by a signed JWT access token.

type middleware func(http.Handler) http.Handler

func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	authed := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(h)
	}
	customer := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(app.requireRole(user.RoleCustomer)(h))
	}

	// Health check
	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("GET /v1/health", app.health)

	// Authentication routes
	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	// Menu routes
	mux.HandleFunc("GET /menu", app.listDishes)
	mux.HandleFunc("GET /menu/{id}", app.showDish)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	// Order routes
	mux.Handle("GET /orders", authed(app.listOrders))
	mux.Handle("POST /orders", customer(app.createOrder))
	mux.Handle("DELETE /orders/{id}", customer(app.cancelOrder))
	mux.Handle("POST /v1/orders", customer(app.createOrder))
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.patchOrder))
	mux.HandleFunc("/", app.notFoundRoute)

	return chain(
		mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
		app.rateLimit,
	)
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}
