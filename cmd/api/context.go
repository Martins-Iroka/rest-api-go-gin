package main

import (
	"github.com/gin-gonic/gin"
	"rest-api-go-gin.com/internal/database"
)

func (app *application) getUserFromContext(c *gin.Context) *database.User {
	contextUser, exist := c.Get("user")
	if !exist {
		return &database.User{}
	}
	user, ok := contextUser.(*database.User)
	if !ok {
		return &database.User{}
	}

	return user
}
