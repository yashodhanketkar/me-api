package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yashodhanketkar/meapi/src/utils"
)

func start(handler http.Handler) {
	port := os.Getenv("PORT")
	if port != "" {
		port = "5000"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	func() {
		log.Printf("Starting server on :%s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	exit(server)
}

func addMiddlewares(handler http.Handler, next ...utils.Middleware) http.Handler {
	for i := len(next) - 1; i >= 0; i-- {
		handler = next[i](handler)
	}

	return handler
}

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
