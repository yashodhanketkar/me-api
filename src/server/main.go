package server

import (
	"net/http"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/middlewares"
)

func Run(endpoints []Endpoint) {
	// configre database connection
	config.ConnectMongo()

	// create main multiplexer and register routes
	mainMux := http.NewServeMux()
	RouteStaging(mainMux, endpoints)

	// add middlewares
	handler := addMiddlewares(mainMux, middlewares.Logger)

	// start server
	start(handler)
}
