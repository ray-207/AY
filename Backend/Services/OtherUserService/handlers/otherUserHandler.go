package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/OtherUserService/storage"
	"context"
	"database/sql"
	"log"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type OtherUserHandler struct {
	otheruserv1.UnimplementedOtherUserServiceServer
	DB	*sql.DB
	UserClient userv1.UserServiceClient
	Supabase *storage.SupabaseStorage
}

func userIDFromContext(ctx context.Context) (int64, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, status.Error(codes.Unauthenticated, "missing authentication metadata")
	}
	ids := md.Get("x-user-id")
	if len(ids) == 0 || ids[0] == "" {
		return 0, status.Error(codes.Unauthenticated, "missing user ID")
	}
	id, err := strconv.ParseInt(ids[0], 10, 64)
	if err != nil || id <= 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user ID")
	}
	return id, nil
}

func (h *OtherUserHandler) ensureUser(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO userFollower (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, id)
	return err
}
func (h *OtherUserHandler) userExists(ctx context.Context, id int64) error {
	_, err := h.UserClient.GetUserInformation(ctx, &userv1.GetUserInformationRequest{UserId:id})
	if status.Code((err)) == codes.NotFound {
		return status.Error(codes.NotFound, "user not found!")
	}
	if err != nil {
		log.Println(err)
		return status.Error(codes.Unavailable, "Could not verify user!")
	}
	return nil
}