package server

import (
	"fmt"

	"github.com/emaforlin/ce-auth-service/service"
	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	router *gin.Engine
	port   string

	userService *service.UserService
}

func (s *HttpServer) SetUserService(service *service.UserService) error {
	if service == nil {
		return fmt.Errorf("user service cannot be nil")
	}
	s.userService = service
	return nil
}

func NewHttpServer(port string) *HttpServer {
	server := &HttpServer{
		router: gin.Default(),
		port:   port,
	}
	server.setupRoutes()
	return server
}

func (h *HttpServer) setupRoutes() {
	// Add basic middleware
	h.router.Use(gin.Logger())
	h.router.Use(gin.Recovery())

	h.router.POST("/register", h.registerUser)

}

func (h *HttpServer) Start() error {
	if h.userService == nil {
		return fmt.Errorf("user service cannot be nil")
	}
	return h.router.Run(":" + h.port)
}
