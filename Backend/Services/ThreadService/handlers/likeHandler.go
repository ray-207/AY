package handlers

import (
    "context"
    "log"
    threadv1 "AyBackend/gen/thread/v1"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)
func (h *ThreadHandler) LikeThread(ctx context.Context, req *threadv1.LikeThreadRequest) (*threadv1.LikeThreadResponse, error) {
    return h.setLike(ctx, req.GetThreadId(), true)
}
func (h *ThreadHandler) UnlikeThread(ctx context.Context, req *threadv1.LikeThreadRequest) (*threadv1.LikeThreadResponse, error) {
    return h.setLike(ctx, req.GetThreadId(), false)
}
func (h *ThreadHandler) setLike(ctx context.Context, threadID int64, like bool) (*threadv1.LikeThreadResponse, error) {
    userID, err := userIDFromContext(ctx)
    if err != nil {
        return nil, err
    }
    if threadID <= 0 {
        return nil, status.Error(codes.InvalidArgument, "invalid thread ID")
    }

    exists, err := h.threadExists(ctx, threadID)
    if err != nil {
        log.Printf("setLike exists: %v", err)
        return nil, status.Error(codes.Internal, "failed to update like")
    }
    if !exists {
        return nil, status.Error(codes.NotFound, "thread not found")
    }

    if like {
        _, err = h.DB.ExecContext(ctx,
            `INSERT INTO threadLike (user_id, thread_id) VALUES ($1, $2)
             ON CONFLICT (user_id, thread_id) DO NOTHING`,
            userID, threadID)
    } else {
        _, err = h.DB.ExecContext(ctx,
            `DELETE FROM threadLike WHERE user_id = $1 AND thread_id = $2`,
            userID, threadID)
    }
    if err != nil {
        log.Printf("setLike write: %v", err)
        return nil, status.Error(codes.Internal, "failed to update like")
    }

    var count int64
    if err := h.DB.QueryRowContext(ctx,
        `SELECT COUNT(*) FROM threadLike WHERE thread_id = $1`, threadID,
    ).Scan(&count); err != nil {
        log.Printf("setLike count: %v", err)
        return nil, status.Error(codes.Internal, "failed to count likes")
    }
    return &threadv1.LikeThreadResponse{Liked: like, LikeCount: count}, nil
}
func (h *ThreadHandler) GetLikeCount(ctx context.Context, req *threadv1.LikeThreadRequest) (*threadv1.GetLikeCountResponse, error) {
    if _, err := userIDFromContext(ctx); err != nil {
        return nil, err
    }
    threadID := req.GetThreadId()
    if threadID <= 0 {
        return nil, status.Error(codes.InvalidArgument, "invalid thread ID")
    }

    var count int64
    if err := h.DB.QueryRowContext(ctx,
        `SELECT COUNT(*) FROM threadLike WHERE thread_id = $1`, threadID,
    ).Scan(&count); err != nil {
        log.Printf("GetLikeCount: %v", err)
        return nil, status.Error(codes.Internal, "failed to count likes")
    }
    return &threadv1.GetLikeCountResponse{LikeCount: count}, nil
}

func (h *ThreadHandler) IsThreadLiked(ctx context.Context, req *threadv1.LikeThreadRequest) (*threadv1.IsThreadLikedResponse, error) {
    userID, err := userIDFromContext(ctx)
    if err != nil {
        return nil, err
    }
    threadID := req.GetThreadId()
    if threadID <= 0 {
        return nil, status.Error(codes.InvalidArgument, "invalid thread ID")
    }

    var liked bool
    if err := h.DB.QueryRowContext(ctx,
        `SELECT EXISTS(SELECT 1 FROM threadLike WHERE user_id = $1 AND thread_id = $2)`,
        userID, threadID,
    ).Scan(&liked); err != nil {
        log.Printf("IsThreadLiked: %v", err)
        return nil, status.Error(codes.Internal, "failed to check like")
    }
    return &threadv1.IsThreadLikedResponse{Liked: liked}, nil
}
