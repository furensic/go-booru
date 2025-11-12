package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// getUserById godoc
//
//	@Summary	Get a User by ID
//	@Tags		users
//	@Produce	json
//	@Param		id	path		int	true	"User ID"
//	@Success	200	{object}	database.User
//	@Router		/users/{id} [get]
func (app *application) getUserById(c *gin.Context) {
	id, err := strconv.Atoi(c.Params.ByName("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := app.models.Users.Get(id)

	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found."})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// TODO:
// updateUser()
// deleteUser()
