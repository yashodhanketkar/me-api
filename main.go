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
		{Prefix: "/educations", Handler: route.EducationRoutes},
		{Prefix: "/experiences", Handler: route.ExperienceRoutes},
		{Prefix: "/projects", Handler: route.ProjectRoutes},
		{Prefix: "/publications", Handler: route.PublicationsRoutes},
		{Prefix: "/skills", Handler: route.SkillRoutes},
		{Prefix: "/socials", Handler: route.SocialRoutes},
		{Prefix: "/users", Handler: route.UserRoutes},
	}

	server.Run(endpoints)
}
