package handlers

import (
	"context"
	"database/sql"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "AyBackend/gen/user/v1"
)

func(s *UserHandler) GetUserInformation(ctx context.Context, req *userv1.GetUserInformationRequest) (*userv1.GetUserInformationResponse, error){
	res := &userv1.GetUserInformationResponse{}

	var(
		lastName sql.NullString
	)

	err := s.DB.QueryRowContext(
		ctx, `
			SELECT first_name, last_name, username, email
			FROM Users
			WHERE user_id = $1
		`, req.UserId,
	).Scan(&res.FirstName, &lastName, &res.Username, &res.Email);

	if errors.Is(err, sql.ErrNoRows){
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal server error")
	}

	res.LastName = lastName.String

	return res, nil
}