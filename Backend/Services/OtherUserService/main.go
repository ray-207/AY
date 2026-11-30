package main

import (
	"log"
	"net"
	"context"
	"time"

	otheruserv1 "AyBackend/gen/otherUser"
	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/OtherUserService/handlers"
	"AyBackend/Services/OtherUserService/storage"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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

	userConn, err := grpc.NewClient("localhost:9081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer userConn.Close()

	lis, err := net.Listen("tcp", "localhost:9083")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)
	otheruserv1.RegisterOtherUserServiceServer(s, &handlers.OtherUserHandler{
		DB: db,
		UserClient: userv1.NewUserServiceClient(userConn),
		Supabase: supabase,
	})
	reflection.Register(s)

	log.Println("OtherUserService running on localhost:9083")
	log.Fatal(s.Serve(lis))
}