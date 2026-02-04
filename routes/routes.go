package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/isaruh/be-caesar/handler"
)

func Routes(r *gin.Engine) {
	r.POST("/encrypt", handler.Encrypting)
	r.POST("/decrypt", handler.Decrypting)
}