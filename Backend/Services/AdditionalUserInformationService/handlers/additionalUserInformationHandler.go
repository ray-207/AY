package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"
	"AyBackend/Services/AdditionalUserInformationService/storage"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AdditionalUserInfoHandler struct {
	additionaluserinfov1.UnimplementedAdditionalUserInfoServiceServer

	DB       *sql.DB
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

func (h *AdditionalUserInfoHandler) ensureUser(ctx context.Context, userID int64) error {
	_, err := h.DB.ExecContext(ctx,
		`INSERT INTO userAdditionalInfo (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
		userID,
	)
	return err
}

func (h *AdditionalUserInfoHandler) GetUserAdditionalInfo(ctx context.Context, req *additionaluserinfov1.GetUserAdditionalInfoRequest) (*additionaluserinfov1.GetUserAdditionalInfoResponse, error) {
	if _, err := userIDFromContext(ctx); err != nil {
		return nil, err
	}
	userID := req.GetUserId()
	if userID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	var profile, banner sql.NullString
	err := h.DB.QueryRowContext(ctx,
		`SELECT profile_picture_path, banner_path FROM userAdditionalInfo WHERE user_id = $1`,
		userID,
	).Scan(&profile, &banner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("GetUserAdditionalInfo: %v", err)
		return nil, status.Error(codes.Internal, "failed to get user info")
	}

	return &additionaluserinfov1.GetUserAdditionalInfoResponse{
		UserId:      userID,
		UserProfile: profile.String,
		UserBanner:  banner.String,
	}, nil
}

func (h *AdditionalUserInfoHandler) setImage(ctx context.Context, userID int64, column, folder, storagePath string) error {
	ownPrefix := fmt.Sprintf("%s/%d/", folder, userID)
	if !strings.HasPrefix(storagePath, ownPrefix) || strings.Contains(storagePath, "..") {
		return status.Error(codes.InvalidArgument, "invalid storage path")
	}

	exists, err := h.Supabase.ObjectExists(ctx, storagePath)
	if err != nil {
		log.Printf("setImage exists: %v", err)
		return status.Error(codes.Internal, "failed to check uploaded image")
	}
	if !exists {
		return status.Error(codes.NotFound, "uploaded image not found")
	}

	if err := h.ensureUser(ctx, userID); err != nil {
		log.Printf("setImage ensure user: %v", err)
		return status.Error(codes.Internal, "failed to save image")
	}

	var oldPath sql.NullString
	err = h.DB.QueryRowContext(ctx,
		`WITH old AS (SELECT `+column+` AS path FROM userAdditionalInfo WHERE user_id = $1 FOR UPDATE)
		 UPDATE userAdditionalInfo SET `+column+` = $2, updated_at = NOW()
		 WHERE user_id = $1
		 RETURNING (SELECT path FROM old)`,
		userID, storagePath,
	).Scan(&oldPath)
	if err != nil {
		log.Printf("setImage update: %v", err)
		return status.Error(codes.Internal, "failed to save image")
	}

	if oldPath.Valid && oldPath.String != "" && oldPath.String != storagePath {
		if err := h.Supabase.DeleteObjects(ctx, oldPath.String); err != nil {
			log.Printf("setImage delete old: %v", err)
		}
	}
	return nil
}

func (h *AdditionalUserInfoHandler) removeImage(ctx context.Context, userID int64, column string) (bool, error) {
	var oldPath sql.NullString
	err := h.DB.QueryRowContext(ctx,
		`WITH old AS (SELECT `+column+` AS path FROM userAdditionalInfo WHERE user_id = $1 FOR UPDATE)
		 UPDATE userAdditionalInfo SET `+column+` = NULL, updated_at = NOW()
		 WHERE user_id = $1
		 RETURNING (SELECT path FROM old)`,
		userID,
	).Scan(&oldPath)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		log.Printf("removeImage: %v", err)
		return false, status.Error(codes.Internal, "failed to remove image")
	}
	if !oldPath.Valid || oldPath.String == "" {
		return false, nil
	}

	if err := h.Supabase.DeleteObjects(ctx, oldPath.String); err != nil {
		log.Printf("removeImage delete: %v", err)
	}
	return true, nil
}
