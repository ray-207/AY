package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *OtherUserHandler) Follow(ctx context.Context, req *otheruserv1.FollowRequest) (*otheruserv1.FollowResponse, error){
	following, count, err := h.setFollow(ctx, req.GetFollowedUserId(), true)

	if err != nil {
		return nil, err
	}
	return &otheruserv1.FollowResponse{Following: following, FollowerCount: count}, nil
}

func (h *OtherUserHandler) Unfollow(ctx context.Context, req *otheruserv1.UnfollowRequest) (*otheruserv1.UnfollowResponse, error){
	following, count, err := h.setFollow(ctx, req.GetUnfollowedUserId(), false)

	if err != nil {
		return nil, err
	}
	return &otheruserv1.UnfollowResponse{Following: following, FollowerCount: count}, nil
}

func (h *OtherUserHandler) setFollow(ctx context.Context, targetID int64, follow bool)(bool, int64, error){
	me, err := userIDFromContext(ctx)
	if err != nil {
		return false, 0, err
	}
	if targetID <= 0 {return false, 0, status.Error(codes.InvalidArgument, "invalid userID")}
	if targetID == me {return false, 0, status.Error(codes.InvalidArgument, "cannot follow yourself!")}

	if follow {
		if err := h.userExists(ctx, targetID); err != nil {
			return false, 0, err
		}
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println(err)
		return false, 0, status.Error(codes.Internal, "internal server error")
	}
	defer tx.Rollback()

	if follow {
		if err := h.ensureUser(ctx, tx, me); err != nil {
			log.Println(err)
			return false, 0, status.Error(codes.Internal, "internal server error!")
		}
		if err := h.ensureUser(ctx, tx, targetID); err != nil {
			log.Println(err)
			return false, 0, status.Error(codes.Internal, "internal server error!")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO userFollowing (user_following_id, user_followed_id)
		VALUES ($1, $2) ON CONFLICT DO NOTHING`, me, targetID)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM userFollowing
		WHERE user_following_id = $1 AND user_followed_id = $2`, me, targetID)
	}

	if err != nil {
		log.Println(err)
		return false, 0, status.Error(codes.Internal, "internal server error!")
	}

	var count int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM userFollowing WHERE user_followed_id = $1`, targetID).Scan(&count); err != nil {
		log.Println(err)
		return false, 0, status.Error(codes.Internal, "internal server error!")
	}

	if err := tx.Commit(); err != nil {
		log.Println(err)
		return false, 0, status.Error(codes.Internal, "internal server error!")
	}
	return follow, count, nil
}