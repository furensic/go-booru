package main

import (
	"go-booru/internal/database"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// createImage godoc
//
//	@Summary	Create a new image
//	@Tags		image
//	@Accept		json
//	@Produce	json
//
//	@Param		name		query		string	false	"Image name, defaults to filename"
//	@Param		image_uri	query		string	true	"Image URI"
//
//	@Success	201			{object}	database.Image
//	@Failure	400			{object}	object
//	@Failure	500			{object}	object
//
//	@Router		/images [post]
func (app *application) createImage(c *gin.Context) {
	var image database.Image

	if err := c.ShouldBindJSON(&image); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := app.models.Images.Create(&image)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error on function app.models.Images.Create() - " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, image)
}

// getImage godoc
//
//	@Summary	Get Image by ID
//	@Tags		image
//	@Produce	json
//
//	@Param		id	path		int	true	"Image ID"
//	@Success	201	{object}	database.Image
//	@Failure	400	{object}	object
//	@Failure	500	{object}	object
//
//	@Router		/images/{id} [get]
func (app *application) getImage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ImagePost id"})
		return
	}

	image, err := app.models.Images.Get(id)

	if image == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ImagePost not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve ImagePost"})
		return
	}

	c.JSON(http.StatusOK, image)
}

func (app *application) getImages(c *gin.Context) {
	images, err := app.models.Images.GetAll()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, images)
}

func (app *application) updateImage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ImagePost id"})
		return
	}

	existingImage, err := app.models.Images.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "app.models.Images.Get(id)" + err.Error()})
		return
	}

	if existingImage == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image not found"})
	}

	updatedImage := &database.Image{}
	updatedImage.Id = existingImage.Id           // TODO: Pointer could be nil
	updatedImage.OwnerId = existingImage.OwnerId // TODO: Pointer could be nil

	if err = c.ShouldBindJSON(&updatedImage); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "c.ShouldBindJSON(&updatedImage) - " + err.Error()})
		return
	}

	updatedImage.Id = existingImage.Id

	if err = app.models.Images.Update(updatedImage); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "app.models.Images.Update(updatedImage)" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedImage)
}

func (app *application) deleteImage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err = app.models.Images.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
