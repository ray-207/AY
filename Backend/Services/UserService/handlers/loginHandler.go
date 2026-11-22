package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "AyBackend/gen/user/v1"
	"AyBackend/Services/UserService/lib"
)

func (s *UserHandler) Login(ctx context.Context, req *userv1.LoginRequest) (*userv1.LoginResponse, error) {
	var (
		userID         int64
		hashedPassword string
		lastName       sql.NullString
		dob            time.Time      
	)
	res := &userv1.LoginResponse{}

	err := s.DB.QueryRowContext(ctx,
		`SELECT user_id, password_hash, first_name, last_name, username, date_of_birth, email
		 FROM Users WHERE username = $1`,
		req.Username,
	).Scan(&userID, &hashedPassword, &res.FirstName, &lastName, &res.Username, &dob, &res.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password!")
	}
	if err != nil {
		log.Println("Error:", err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	if !lib.VerifyPassword(req.Password, hashedPassword) {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password!")
	}

	res.LastName = lastName.String
	res.DateOfBirth = dob.Format("2006-01-02")

	access, err := lib.NewAccessToken(userID, s.JwtSecret)
	if err != nil{
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	raw, hash, err := lib.NewRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	_, err = s.DB.ExecContext(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expire_time) VALUES ($1, $2, $3)`,
		userID, hash, time.Now().Add(lib.RefreshTokenTTL),
	)
	
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	res.Token = access
	res.RefreshToken = raw
	res.ExpiresIn = int64(lib.AccessTokenTTL.Seconds())

	return res, nil
}
