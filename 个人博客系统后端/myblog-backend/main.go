package main

import (
	"log"
	"myblog-backend/config"
	"myblog-backend/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	config.Init()

	r := gin.Default()
	// Log middleware and recovery middleware are included by default
	routes.Setup(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server starting at :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
