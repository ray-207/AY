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
		`SELECT user_id, password_hash, first_name, last_name, username, date_of_birth
		 FROM Users WHERE username = $1`,
		req.Username,
	).Scan(&userID, &hashedPassword, &res.FirstName, &lastName, &res.Username, &dob)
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

	// todo: sign a JWT with Subject = userID and set res.Token

	return res, nil
}
