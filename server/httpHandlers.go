package server

import (
	"net/http"

	"github.com/emaforlin/ce-auth-service/service"
	"github.com/gin-gonic/gin"
)

func (h *HttpServer) registerUser(c *gin.Context) {
	var body service.RegisterUserDto
	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "error registering user",
		})
		return
	}

	if err := h.userService.RegisterUser(body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered",
	})
}

func (h *HttpServer) authenticateUser(c *gin.Context) {
	var body service.LoginUserDto
	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}

	token, err := h.authService.LoginUser(body)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"token": token,
		})
		return
	}
	c.JSON(http.StatusUnauthorized, gin.H{
		"message": "Unauthorized",
	})
}
