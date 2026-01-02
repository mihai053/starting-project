package main

import (
	"example.com/rest-api/db"

	"example.com/rest-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// initializeaza baza de date
	db.InitDB()
	server := gin.Default() // default ca sa creezi server-ul

	routes.RegisterRoutes(server) // pentru a prelua din routes rutele cu business logic

	server.Run(":8080") // pentru a porni serverul si definesti portul aici (localhost:8080)
}
