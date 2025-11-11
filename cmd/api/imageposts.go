package main

import (
	"go-booru/internal/database"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (app *application) createImagepost(c *gin.Context) {
	var imagepost database.ImagePost

	if err := c.ShouldBindJSON(&imagepost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := app.models.Images.insert(&imagepost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, imagepost)
}

func (app *application) getImagepost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ImagePost id"})
		return
	}

	imagepost, err := app.models.Images.Get(id)

	if imagepost == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ImagePost not found"})
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve ImagePost"})
	}

	c.JSON(http.StatusOK, imagepost)
}

func (app *application) updateImagepost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ImagePost id"})
		return
	}
}
