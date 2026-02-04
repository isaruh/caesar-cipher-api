package main

import (
	"github.com/gin-gonic/gin"
	"github.com/isaruh/be-caesar/routes"
)

func main() {
	r := gin.Default()

	routes.Routes(r)

	r.Run(":9999")
}