package main

import (
	"log"

	"backend-api/config"
	"backend-api/controllers"
	"backend-api/middlewares"
	"backend-api/repositories"
	"backend-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	userRepository := repositories.NewUserRepository(db)
	userController := controllers.NewUserController(userRepository)

	router := gin.Default()
	router.Use(middlewares.RateLimit(5, 10))

	routes.RegisterUserRoutes(router, userController)

	log.Println("Server running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}