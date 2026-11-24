package main

import (
	"log"
	"net"
	"context"
	"time"
	
	threadv1 "AyBackend/gen/thread/v1"
	"AyBackend/Services/ThreadService/handlers"
	"AyBackend/Services/ThreadService/storage"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func loggingInterceptor(
    ctx context.Context,
    req any,
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (any, error) {

    start := time.Now()

    log.Println("gRPC request received:", info.FullMethod)

    resp, err := handler(ctx, req)

    if err != nil {
        log.Println("gRPC request failed:", err)
    } else {
        log.Println("gRPC request completed successfully")
    }

    log.Println("gRPC duration:", time.Since(start))

    return resp, err
}

func main() {
	db, err := storage.ConnectToDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	log.Println("Connected to PostgreSQL")

	supabase, err := storage.NewSupabaseStorage()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Initialize supabase storage")

	lis, err := net.Listen("tcp", "localhost:9082")
	if err != nil{
		log.Fatal(err)
	}

	s := grpc.NewServer(
    	grpc.UnaryInterceptor(loggingInterceptor),
	)
	threadv1.RegisterThreadServiceServer(s, &handlers.ThreadHandler{
		DB: db,
		Supabase: supabase,
	})
	reflection.Register(s)

	log.Println("UserService running on localhost:9082")
	log.Fatal(s.Serve(lis))
}