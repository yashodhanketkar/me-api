package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashodhanketkar/meapi/src/server"
	"github.com/yashodhanketkar/meapi/src/utils"
)

func main() {
	db := getDB()
	defer db.Close()

	server.Start(db)
}

func getDB() *pgxpool.Pool {
	env := utils.NewEnv()
	if err := env.Load(".env.dev"); err != nil {
		log.Fatal(err)
	}

	db_url, err := env.Get("DB_URL")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(context.Background(), db_url)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(ctx); err != nil {
		log.Fatal("Unable to reach database: ", err)
	}

	return db
}
