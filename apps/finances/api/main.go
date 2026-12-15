package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Expense struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}

func main() {
	// urlExample := "postgres://username:password@localhost:5432/database_name"
	var conn *pgx.Conn
	var err error
	for i := 0; i < 10; i++ {
		conn, err = pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
		if err == nil {
			break
		}
		log.Printf("db not ready (%v), retrying...", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close(context.Background())
	r := gin.Default()

	r.GET("/expenses", func(c *gin.Context) {
		// Return JSON response
		expenses := []Expense{
			{ID: 1, Name: "Diapers", Amount: 75},
			{ID: 1, Name: "Car Insurance", Amount: 90},
			{ID: 1, Name: "Gas", Amount: 500},
		}
		c.JSON(http.StatusOK, expenses)
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
