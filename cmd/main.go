package main

import (
	"log"

	"github.com/esphere-tech/n_plus_one_problem/api"
	"github.com/esphere-tech/n_plus_one_problem/db"
)

func main() {
	// Initialize database connection
	if err := db.ConnectDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Database connected successfully")

	r := api.SetupRouter()

	port := "8080"

	log.Println("Starting the server on port", port)
	r.Run(":" + port)
}
