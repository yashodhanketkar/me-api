package server

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/middlewares"
)

func Run(endpoints []Endpoint) {
	config.ConnectMongo()
	jwtHandler := config.NewJWTHandler()
	mainMux := http.NewServeMux()
	RouteStaging(mainMux, jwtHandler, endpoints)

	handler := addMiddlewares(mainMux, middlewares.Logger) // handle common middlewares

	// start server
	start(handler)
}
