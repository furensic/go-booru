package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("api/v1")
	{
		v1.POST("/image", app.createImagepost)
		v1.GET("/image", app.getImageposts)
		v1.GET("/image/:id", app.getImagepost)
		v1.PUT("/image/:id", app.updateImagepost)
		v1.DELETE("/image/:id", app.deleteImagepost)
	}
	return g
}
