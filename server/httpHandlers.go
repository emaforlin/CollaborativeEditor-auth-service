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
