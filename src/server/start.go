package server

import (
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashodhanketkar/meapi/src/research"
)

type Middleware func(http.Handler) http.Handler

func Start(db *pgxpool.Pool) {
	mux := http.NewServeMux()

	handleRegisters(mux, db)
	handler := addMiddleware(mux, logger)

	server := &http.Server{
		Addr:         ":5000",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	func() {
		log.Println("Starting server...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	exit(server)
}

func handleRegisters(mux *http.ServeMux, db *pgxpool.Pool) {
	research.Register(mux, db)
}
