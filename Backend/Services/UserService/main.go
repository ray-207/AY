package main

import (
	"log"
	"net"
	"os"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/UserService/handlers"
)

func main() {
	db, err := connectToDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	log.Println("Connected to PostgreSQL")

	lis, err := net.Listen("tcp", "localhost:9081")
	if err != nil{
		log.Fatal(err)
	}

	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET missing or too short!")
	}

	s := grpc.NewServer()
	userv1.RegisterUserServiceServer(s, &handlers.UserHandler{
		DB: db,
		JwtSecret: secret,
	})
	reflection.Register(s)

	log.Println("UserService running on localhost:9081")
	log.Fatal(s.Serve(lis))
}
