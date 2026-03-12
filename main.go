package main

import (
	"github.com/yashodhanketkar/meapi/src/server"
	"github.com/yashodhanketkar/meapi/src/users"
)

func main() {
	var endpoints = []server.Endpoint{
		{Prefix: "/users", Handler: users.Routes},
	}

	server.Run(endpoints)
}
