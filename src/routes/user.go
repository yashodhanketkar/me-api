package routes

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/handlers"
)

func SetupUserRoutes() *http.ServeMux {
	r := http.NewServeMux()

	r.HandleFunc("POST /users", handlers.CreateUser)
	r.HandleFunc("GET /users", handlers.GetUsers)

	return r
}
