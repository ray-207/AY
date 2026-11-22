package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"AyBackend/Services/UserService/lib"
	userv1 "AyBackend/gen/user/v1"

	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)
type UserHandler struct {
	userv1.UnimplementedUserServiceServer
	DB *sql.DB
	JwtSecret []byte
}

func (s *UserHandler) Register(ctx context.Context, req *userv1.RegisterRequest) (*userv1.RegisterResponse, error) {
	HashedPassword, hashPwErr := lib.HashPassword(req.Password)
	if hashPwErr != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	HashedPersonalAnswer, HashPaErr := lib.HashPassword(req.PersonalSecurityAnswer)
	if HashPaErr != nil {
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	res := &userv1.RegisterResponse{}

	err := s.DB.QueryRowContext(
		ctx,
		`INSERT INTO Users (first_name, last_name, username, password_hash, email, date_of_birth, personal_security_answer_hash, personal_security_answer_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING user_id, username`,
		req.FirstName, req.LastName, req.Username,
		HashedPassword, req.Email, req.DateOfBirth, HashedPersonalAnswer, req.PersonalSecurityAnswerType,
	).Scan(
		&res.Id,
		&res.Username,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, status.Error(codes.AlreadyExists, "username or email already exists!")
		}

		log.Println("Error:", err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	return res, nil
}