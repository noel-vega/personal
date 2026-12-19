package main

import (
	"log"

	"finances/internal/database"
	"finances/internal/expenses"

	"github.com/gin-gonic/gin"
)

func main() {
	conn, err := database.GetConnection()
	if err != nil {
		log.Fatal(err)
	}
	r := gin.Default()

	expenses := expenses.NewHandler(conn)

	r.GET("/expenses", expenses.ListExpenses)
	r.POST("/expenses", expenses.CreateExpense)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
