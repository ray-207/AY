package main

import (
	"log"
	"net/http"

	"AyBackend/Services/UserService/handlers"
)

func main() {
	db, err := connectToDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	log.Println("Connected to PostgreSQL")

	userHandler := &handlers.UserHandler{
		DB: db,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users/register", userHandler.Register)
	log.Println("service running on :8081")

	log.Fatal(http.ListenAndServe(":8081", mux))
}
