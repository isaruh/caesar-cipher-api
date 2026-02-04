package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaruh/be-caesar/model"
	"github.com/isaruh/be-caesar/service"
)

func Encrypting(c *gin.Context) {
	var request model.CipherRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	result := service.Encrypt(request.Text, request.Shift)
	response := model.CipherResponse{Result: result}

	c.JSON(http.StatusCreated, response)
}

func Decrypting(c *gin.Context) {
	var request model.CipherRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	result := service.Decrypt(request.Text, request.Shift)
	response := model.CipherResponse{Result: result}

	c.JSON(http.StatusCreated, response)
}