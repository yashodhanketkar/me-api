package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/utils"
)

type Guard struct {
	Mux  *http.ServeMux
	Auth utils.Middleware
}

func core(jwtHandler *config.JWTHandler) utils.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			if token == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(token, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Unauthorized: Invalid Token", http.StatusUnauthorized)
				return
			}

			payload, err := jwtHandler.Validate(parts[1])
			if err != nil {
				http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), "auth", payload)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func New(mux *http.ServeMux, handler *config.JWTHandler) *Guard {
	return &Guard{Mux: mux, Auth: core(handler)}
}

func (g *Guard) HandleFunc(pattern string, handler http.HandlerFunc) {
	g.Mux.Handle(pattern, g.Auth(handler))
}
