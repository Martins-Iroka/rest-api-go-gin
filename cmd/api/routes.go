package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const eventId = "/events/:id"

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("/api/v1")
	{

		v1.GET("/events", app.getAllEvents)
		v1.GET(eventId, app.getEvent)

		v1.GET(eventId+"/attendees", app.getAttendeesForEvent)
		v1.GET("/attendees/:id/events", app.getEventsByAttendee)

		v1.POST("/auth/register", app.registerUser)
		v1.POST("/auth/login", app.login)
	}

	authGroup := v1.Group("/")
	authGroup.Use(app.authMiddleware())
	{
		authGroup.POST("/events", app.createEvent)
		authGroup.PUT(eventId, app.updateEvent)
		authGroup.DELETE(eventId, app.deleteEvent)
		authGroup.POST(eventId+"/attendees/:userId", app.addAttendeeToEvent)
		authGroup.DELETE(eventId+"/attendees/:userId", app.deleteAttendeeFromEvent)
	}

	g.GET("/swagger/*any", func(ctx *gin.Context) {
		if ctx.Request.RequestURI == "/swagger/" {
			ctx.Redirect(302, "/swagger/index.html")
		}

		ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8080/swagger/doc.json"))(ctx)
	})
	return g
}
