package handlers

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"unicode/utf8"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	userv1 "AyBackend/gen/user/v1"
)

const (
	searchUserLimit    = 8
	maxSearchSubstrLen = 100
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (s *UserHandler) FindUsersFromSubstring(ctx context.Context, req *userv1.FindUsersFromSubstringRequest) (*userv1.FindUsersFromSubstringResponse, error) {
	sub := strings.TrimSpace(req.GetSubstring())
	if sub == "" {
		return &userv1.FindUsersFromSubstringResponse{}, nil
	}
	if utf8.RuneCountInString(sub) > maxSearchSubstrLen {
		return nil, status.Error(codes.InvalidArgument, "search text too long")
	}
	pattern := "%" + likeEscaper.Replace(sub) + "%"

	rows, err := s.DB.QueryContext(ctx,
		`SELECT user_id, first_name, last_name, username
		FROM Users
		WHERE username ILIKE $1 ESCAPE '\' OR first_name ILIKE $1 ESCAPE '\'
		ORDER BY username
		LIMIT $2`,
		pattern, searchUserLimit)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	defer rows.Close()

	res := &userv1.FindUsersFromSubstringResponse{}
	for rows.Next() {
		u := &userv1.UserSummary{}
		var lastName sql.NullString
		if err := rows.Scan(&u.UserId, &u.FirstName, &lastName, &u.Username); err != nil {
			log.Println(err)
			return nil, status.Error(codes.Internal, "internal server error!")
		}
		u.LastName = lastName.String
		res.Users = append(res.Users, u)
	}
	if err := rows.Err(); err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	return res, nil
}