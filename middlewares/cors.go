package middlewares

import (
	"net/http"

	"github.com/rs/cors"
)

func Cors(next http.Handler) http.Handler {
	core := cors.AllowAll()
	return core.Handler(next)
}
