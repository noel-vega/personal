package database

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func GetConnection() (*pgx.Conn, error) {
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
		return nil, err
	}
	return conn, nil
}
