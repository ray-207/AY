package handlers

import (
	"context"
	"log"

	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/UserService/lib"
)

func (s *UserHandler) Logout(ctx context.Context, _ *userv1.LogoutRequest)(*userv1.LogoutResponse, error){
	if raw := refreshTokenFromMD(ctx); raw != "" {
		if _, err := s.DB.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoke_time = now() WHERE token_hash = $1 AND revoke_time IS NULL`,
		lib.HashRefreshToken(raw)); err != nil {
			log.Println(err)
		}
	}
	return &userv1.LogoutResponse{}, nil
}
