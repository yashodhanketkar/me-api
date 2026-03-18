package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/yashodhanketkar/meapi/src/route"
	"github.com/yashodhanketkar/meapi/src/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	var endpoints = []server.Endpoint{
		{Prefix: "/education", Handler: route.EducationRoutes},
		{Prefix: "/experience", Handler: route.ExperienceRoutes},
		{Prefix: "/project", Handler: route.ProjectRoutes},
		{Prefix: "/publication", Handler: route.PublicationsRoutes},
		{Prefix: "/skill", Handler: route.SkillRoutes},
		{Prefix: "/social", Handler: route.SocialRoutes},
		{Prefix: "/user", Handler: route.UserRoutes},
	}

	server.Run(endpoints)
}
