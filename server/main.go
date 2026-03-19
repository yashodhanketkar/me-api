package server

import (
	"net/http"

	"louapi/config"
	"louapi/middlewares"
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
