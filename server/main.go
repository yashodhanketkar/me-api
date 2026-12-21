package server

import (
	"net/http"
	"os"

	"louapi/config"
	"louapi/middlewares"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func Run(endpoints []Endpoint) {
	config.ConnectMongo()
	jwtHandler := config.NewJWTHandler()
	mainMux := http.NewServeMux()
	RouteStaging(mainMux, jwtHandler, endpoints)

	handler := addMiddlewares(
		mainMux,
		middlewares.Logger,
		middlewares.Cache,
	) // handle common middlewares

	// start server - lambda
	if isLambda() {
		lambdaHandler := addMiddlewares(handler, middlewares.OptionsPreflight)
		adapter := httpadapter.New(lambdaHandler)
		lambda.Start(adapter.ProxyWithContext)
		return
	}

	handler = addMiddlewares(handler, middlewares.Cors)

	// start server - local
	start(handler)
}

func isLambda() bool {
	return os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != ""
}
