package main

import (
	"log"

	"louapi/base"
	"louapi/server"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	var endpoints = []server.Endpoint{
		{Prefix: "/education", Handler: base.EducationRoutes},
		{Prefix: "/experience", Handler: base.ExperienceRoutes},
		{Prefix: "/project", Handler: base.ProjectRoutes},
		{Prefix: "/publication", Handler: base.PublicationsRoutes},
		{Prefix: "/skill", Handler: base.SkillRoutes},
		{Prefix: "/social", Handler: base.SocialRoutes},
		{Prefix: "/user", Handler: base.UserRoutes},
	}

	server.Run(endpoints)
}
