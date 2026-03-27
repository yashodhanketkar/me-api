package middlewares

import (
	"net/http"

	"github.com/rs/cors"
)

func Cors(next http.Handler) http.Handler {
	config := cors.AllowAll()

	return config.Handler(next)
}
