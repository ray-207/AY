package main

import (
	"context"
	"log"
	"net"
	"time"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"
	"AyBackend/Services/AdditionalUserInformationService/handlers"
	"AyBackend/Services/AdditionalUserInformationService/storage"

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

	lis, err := net.Listen("tcp", "localhost:9084")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)
	additionaluserinfov1.RegisterAdditionalUserInfoServiceServer(s, &handlers.AdditionalUserInfoHandler{
		DB:       db,
		Supabase: supabase,
	})
	reflection.Register(s)

	log.Println("AdditionalUserInformationService running on localhost:9084")
	log.Fatal(s.Serve(lis))
}
