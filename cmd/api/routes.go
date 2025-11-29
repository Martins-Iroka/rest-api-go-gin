package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const eventId = "/events/:id"

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("/api/v1")
	{
		v1.POST("/events", app.createEvent)
		v1.GET("/events", app.getAllEvents)
		v1.GET(eventId, app.getEvent)
		v1.PUT(eventId, app.updateEvent)
		v1.DELETE(eventId, app.deleteEvent)

		v1.POST("/auth/register", app.registerUser)
	}
	return g
}
