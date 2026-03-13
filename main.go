package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/yashodhanketkar/meapi/src/project"
	"github.com/yashodhanketkar/meapi/src/server"
	"github.com/yashodhanketkar/meapi/src/users"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	var endpoints = []server.Endpoint{
		{Prefix: "/users", Handler: users.Routes},
		{Prefix: "/projects", Handler: project.Routes},
	}

	server.Run(endpoints)
}
