package main

import (
	"os"

	"louapi/base"
	"louapi/server"

	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		_ = godotenv.Load()
	}

	var endpoints = []server.Endpoint{
		{Prefix: "/api/education", Handler: base.EducationRoutes},
		{Prefix: "/api/experience", Handler: base.ExperienceRoutes},
		{Prefix: "/api/project", Handler: base.ProjectRoutes},
		{Prefix: "/api/publication", Handler: base.PublicationsRoutes},
		{Prefix: "/api/skill", Handler: base.SkillRoutes},
		{Prefix: "/api/social", Handler: base.SocialRoutes},
		{Prefix: "/api/user", Handler: base.UserRoutes},
	}

	server.Run(endpoints)
}
