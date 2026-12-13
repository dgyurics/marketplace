package routes

import (
	"net/http"
	"time"

	"github.com/dgyurics/marketplace/middleware"
	"github.com/dgyurics/marketplace/types"
)

type BaseRouter interface {
	RegisterRoutes()
}

type router struct {
	mux                 *http.ServeMux
	authMiddleware      middleware.Authorizer
	rateLimitMiddleware middleware.RateLimit
}

func NewRouter(mux *http.ServeMux, authMiddleware middleware.Authorizer, rateLimitMiddleware middleware.RateLimit) router {
	return router{
		mux:                 mux,
		authMiddleware:      authMiddleware,
		rateLimitMiddleware: rateLimitMiddleware,
	}
}

// secure restricts endpoint access to users with the specified role or higher
func (h *router) secure(role types.Role) func(next http.HandlerFunc) http.HandlerFunc {
	return h.authMiddleware.RequireRole(role)
}

// limit applies rate limiting to the specified handler function
func (h *router) limit(next http.HandlerFunc, limit int, expiry time.Duration) http.HandlerFunc {
	return h.rateLimitMiddleware.LimitAndRecordHit(next, limit, expiry)
}

// registers all routes for the router
func RegisterAllRoutes(routes ...BaseRouter) {
	for _, route := range routes {
		route.RegisterRoutes()
	}
}
