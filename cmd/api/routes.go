package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("api/v1")
	{
		v1.POST("/image", app.createImage)
		v1.GET("/image", app.getImages)
		v1.GET("/image/:id", app.getImage)
		v1.PUT("/image/:id", app.updateImage)
		v1.DELETE("/image/:id", app.deleteImage)

		v1.POST("/auth/register", app.registerUser)
		v1.GET("/users/:id", app.getUserById)

		v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	return g
}
