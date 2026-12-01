package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectToDB() (*sql.DB, error) {
	connectionString := os.Getenv("ADDITIONAL_USER_DATABASE_URL")
	if connectionString == "" {
		return nil, fmt.Errorf("ADDITIONAL_USER_DATABASE_URL not configured")
	}
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(1 * time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}