package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    // get request, primul argument este calea
	server.GET("events/:id", getEvent)  // get a specific event by id
	server.POST("/events", createEvent) // post requeste creeaza obiectul event
	server.PUT("/events/:id", updateEvent)
	server.DELETE("/events/:id", deleteEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)
}
