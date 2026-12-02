package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	"context"
	"log"
	"sync"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultPopularLimit = 10
	maxPopularLimit     = 20
)

func (h *OtherUserHandler) GetPopularUsers(ctx context.Context, req *otheruserv1.GetPopularUsersRequest) (*otheruserv1.GetPopularUsersResponse, error) {
	limit := req.GetLimit()
	if limit <= 0 {
		limit = defaultPopularLimit
	}
	if limit > maxPopularLimit {
		limit = maxPopularLimit
	}

	me, err := userIDFromContext(ctx)
	if err != nil {
		me = 0
	}
	if me > 0 {
		if _, err := h.DB.ExecContext(ctx,
			`INSERT INTO userFollower (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, me,
		); err != nil {
			log.Println(err)
		}
	}

	rows, err := h.DB.QueryContext(ctx,
		`SELECT f.user_id,
			(SELECT COUNT(*) FROM userFollowing WHERE user_followed_id = f.user_id) AS followers,
			(SELECT COUNT(*) FROM userFollowing WHERE user_following_id = f.user_id),
			EXISTS (SELECT 1 FROM userFollowing WHERE user_following_id = $2 AND user_followed_id = f.user_id)
		FROM userFollower f
		ORDER BY followers DESC, f.user_id
		LIMIT $1`,
		limit, me)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	defer rows.Close()

	var profiles []*otheruserv1.UserProfile
	for rows.Next() {
		p := &otheruserv1.UserProfile{}
		if err := rows.Scan(&p.UserId, &p.FollowerCount, &p.FollowingCount, &p.IsFollowing); err != nil {
			log.Println(err)
			return nil, status.Error(codes.Internal, "internal server error!")
		}
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	found := make([]bool, len(profiles))
	errs := make([]error, len(profiles))
	var wg sync.WaitGroup
	for i, p := range profiles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			info, err := h.getUserInformation(ctx, p.UserId)
			if err != nil {
				errs[i] = err
				return
			}
			p.FirstName = info.GetFirstName()
			p.LastName = info.GetLastName()
			p.Username = info.GetUsername()
			found[i] = true
		}()
	}
	wg.Wait()

	res := &otheruserv1.GetPopularUsersResponse{}
	for i, p := range profiles {
		if found[i] {
			res.Users = append(res.Users, p)
			continue
		}
		if status.Code(errs[i]) != codes.NotFound {
			return nil, errs[i]
		}
	}
	return res, nil
}