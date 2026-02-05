package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func exit(server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server shutdown successfully")
}

func addMiddleware(handler http.Handler, next ...Middleware) http.Handler {
	for i := range next {
		handler = next[i](handler)
	}

	return handler
}

func addRouters(mux *http.ServeMux, routers ...func(mux *http.ServeMux)) {
	for _, r := range routers {
		r(mux)
	}
}
