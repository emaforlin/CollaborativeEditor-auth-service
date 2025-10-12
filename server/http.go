package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/emaforlin/ce-auth-service/service"
	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	router *gin.Engine
	srv    *http.Server

	userService *service.UserService
	authService *service.AuthService
}

func (s *HttpServer) SetAuthService(service *service.AuthService) error {
	if service == nil {
		return fmt.Errorf("auth service cannot be nil")
	}
	s.authService = service
	return nil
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
		srv:    &http.Server{},
	}
	server.setupRoutes()
	return server
}

func (h *HttpServer) setupRoutes() {
	// Add basic middleware
	h.router.Use(gin.Logger())
	h.router.Use(gin.Recovery())

	h.router.POST("/register", h.registerUser)
	h.router.POST("/login", h.authenticateUser)

}

func (h *HttpServer) Start() error {
	if h.authService == nil {
		return fmt.Errorf("auth service cannot be nil")
	}

	if h.userService == nil {
		return fmt.Errorf("user service cannot be nil")
	}

	h.srv = &http.Server{
		Addr:    ":9000",
		Handler: h.router.Handler(),
	}

	go func() {
		if err := h.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Printf("Shutting down server...")
	h.Stop()

	return nil
}

func (h *HttpServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.srv.Shutdown(ctx); err != nil {
		log.Println("Server shutdown:", err)
		return err
	}

	log.Println("Server exiting")
	return nil
}
