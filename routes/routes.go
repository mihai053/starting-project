package routes

import (
	"example.com/rest-api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    // get request, primul argument este calea
	server.GET("/events/:id", getEvent)  // get a specific event by id

	authenticated := server.Group("/") // un grup de rute pe care le vom proteja
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", createEvent)
	authenticated.PUT("/events/:id", updateEvent)
	authenticated.DELETE("/events/:id", deleteEvent)
	authenticated.POST("/events/:id/register", registerForEvent)
	authenticated.DELETE("/events/:id/register", cancelRegistration)
	
	// varianta pentru a pune middleware pe o singura ruta
	// server.POST("/events", middlewares.Authenticate, createEvent) // post requeste creeaza obiectul event
	// // aici putem pune un middleware pentru o ruta specifica
	// server.PUT("/events/:id", updateEvent)
	// server.DELETE("/events/:id", deleteEvent)


	server.POST("/signup", signup)
	server.POST("/login", login)
}
