package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/UserService/lib"
)

func refreshTokenFromMD(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := md.Get("refresh-token"); len(v) > 0 {
		return v[0]
	}
	return ""
}

func (s *UserHandler) Refresh(ctx context.Context, _ *userv1.RefreshRequest) (*userv1.RefreshResponse, error){
	oldRefreshToken := refreshTokenFromMD(ctx)
	if oldRefreshToken == "" {
		return nil, status.Error(codes.Unauthenticated, "refresh token missing")
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error:", err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	defer tx.Rollback()

	var userID int64
	err = tx.QueryRowContext(
		ctx, `UPDATE refresh_tokens SET revoke_time = now()
		WHERE token_hash = $1 AND revoke_time IS NULL AND
		expire_time > now()
		RETURNING user_id;`,
		lib.HashRefreshToken(oldRefreshToken),
	).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows){
		return nil, status.Error(codes.Unauthenticated, "invalid token!")
	}
	if err != nil {
		log.Println("Error:", err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	raw, hash, err := lib.NewRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expire_time) VALUES ($1, $2, $3)`,
		userID, hash, time.Now().Add(lib.RefreshTokenTTL),
	)
	if err != nil {
		log.Println("Error:", err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	access, err := lib.NewAccessToken(userID, s.JwtSecret)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	if err := tx.Commit(); err != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	return &userv1.RefreshResponse{
		Token: access,
		RefreshToken: raw,
		ExpiresIn: int64(lib.AccessTokenTTL.Seconds()),
	}, nil
}
