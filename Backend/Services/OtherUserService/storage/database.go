package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectToDB()(*sql.DB, error){
	ConnectionString := os.Getenv("OTHER_USER_DATABASE_URL")

	if(ConnectionString == ""){
		return nil, fmt.Errorf("OTHER_USER_DATABASE_URL not configured")
	}

	db, err := sql.Open("pgx", ConnectionString)

	if(err != nil){
		return nil, err
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(10 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)

	defer cancel()

	if err := db.PingContext(ctx) ; err != nil{
		db.Close()
		return nil, err
	}

	return db, nil
}