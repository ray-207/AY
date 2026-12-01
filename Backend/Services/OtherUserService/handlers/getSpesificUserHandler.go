package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	userv1 "AyBackend/gen/user/v1"
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *OtherUserHandler) getUserInformation(ctx context.Context, id int64) (*userv1.GetUserInformationResponse, error) {
	info, err := h.UserClient.GetUserInformation(ctx, &userv1.GetUserInformationRequest{UserId: id})
	if status.Code(err) == codes.NotFound {
		return nil, status.Error(codes.NotFound, "user not found!")
	}
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Unavailable, "could not get user information!")
	}
	return info, nil
}

func (h *OtherUserHandler) GetUserProfile(ctx context.Context, req *otheruserv1.GetUserProfileRequest) (*otheruserv1.GetUserProfileResponse, error) {
	id := req.GetUserId()
	if id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid userID")
	}

	me, err := userIDFromContext(ctx)
	if err != nil {
		me = 0
	}

	info, err := h.getUserInformation(ctx, id)
	if err != nil {
		return nil, err
	}
	profile := &otheruserv1.UserProfile{
		UserId:    id,
		FirstName: info.GetFirstName(),
		LastName:  info.GetLastName(),
		Username:  info.GetUsername(),
	}

	err = h.DB.QueryRowContext(ctx,
		`SELECT
			(SELECT COUNT(*) FROM userFollowing WHERE user_followed_id = $1),
			(SELECT COUNT(*) FROM userFollowing WHERE user_following_id = $1),
			EXISTS (SELECT 1 FROM userFollowing WHERE user_following_id = $2 AND user_followed_id = $1)`,
		id, me).Scan(&profile.FollowerCount, &profile.FollowingCount, &profile.IsFollowing)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	return &otheruserv1.GetUserProfileResponse{User: profile}, nil
}