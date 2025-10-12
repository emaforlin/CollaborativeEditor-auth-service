package main

import (
	"log"

	"github.com/emaforlin/ce-auth-service/repository"
	"github.com/emaforlin/ce-auth-service/server"
	"github.com/emaforlin/ce-auth-service/service"
	"github.com/emaforlin/ce-auth-service/utils"
)

func main() {
	// Create HTTP server instance
	httpServer := server.NewHttpServer("9000")

	log.Println("Starting HTTP server on port 9000...")
	log.Println("Visit http://localhost:9000/hello to test the endpoint")

	// Get database credentials
	user := utils.GetEnvOrDefault("DB_USER", "postgres")
	pass := utils.GetEnvOrDefault("DB_PASSWORD", "password")
	host := utils.GetEnvOrDefault("DB_HOST", "localhost")
	dbport := utils.GetPortFromEnv("DB_PORT", 5432)
	dbname := utils.GetEnvOrDefault("DB_NAME", "auth_service")

	userRepository := repository.NewPostgresRepository(user, pass, host, dbport, dbname)

	userService := service.NewUserService(userRepository)
	authService := service.NewAuthService(userRepository)

	httpServer.SetUserService(userService)
	httpServer.SetAuthService(authService)

	// Start the server
	if err := httpServer.Start(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
