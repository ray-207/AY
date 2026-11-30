package handlers

import (
    "context"
    "log"
    "strconv"
    "strings"
    "time"
    "unicode/utf8"
    threadv1 "AyBackend/gen/thread/v1"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

const (
    maxCommentLen   = 1000
    commentPageSize = 20
)

func (h *ThreadHandler) CreateComment(ctx context.Context, req *threadv1.CreateCommentRequest) (*threadv1.CreateCommentResponse, error) {
    userID, err := userIDFromContext(ctx)
    if err != nil {
        return nil, err
    }

    threadID := req.GetThreadId()
    msg := strings.TrimSpace(req.GetCommentMessage())

    if threadID <= 0 {
        return nil, status.Error(codes.InvalidArgument, "invalid thread ID")
    }
    if msg == "" {
        return nil, status.Error(codes.InvalidArgument, "comment cannot be empty")
    }
    if utf8.RuneCountInString(msg) > maxCommentLen {
        return nil, status.Error(codes.InvalidArgument, "comment too long")
    }

    exists, err := h.threadExists(ctx, threadID)
    if err != nil {
        log.Printf("CreateComment exists: %v", err)
        return nil, status.Error(codes.Internal, "failed to create comment")
    }
    if !exists {
        return nil, status.Error(codes.NotFound, "thread not found")
    }

    var (
        commentID int64
        createdAt time.Time
    )
    err = h.DB.QueryRowContext(ctx,
        `INSERT INTO comment (user_id, thread_id, comment_message)
         VALUES ($1, $2, $3)
         RETURNING comment_id, created_at`,
        userID, threadID, msg,
    ).Scan(&commentID, &createdAt)
    if err != nil {
        log.Printf("CreateComment insert: %v", err)
        return nil, status.Error(codes.Internal, "failed to create comment")
    }
    return &threadv1.CreateCommentResponse{
        Comment: &threadv1.Comment{
            CommentId:      commentID,
            UserId:         strconv.FormatInt(userID, 10),
            CommentMessage: msg,
            CreatedAtUnix:  createdAt.Unix(),
        },
    }, nil
}

func (h *ThreadHandler) GetComments(ctx context.Context, req *threadv1.GetCommentsRequest) (*threadv1.GetCommentsResponse, error) {
    if _, err := userIDFromContext(ctx); err != nil {
        return nil, err
    }

    threadID := req.GetThreadId()
    after := req.GetAfterCommentId()
    if threadID <= 0 || after < 0 {
        return nil, status.Error(codes.InvalidArgument, "invalid request")
    }
    rows, err := h.DB.QueryContext(ctx,
        `SELECT comment_id, user_id, comment_message, created_at
         FROM comment
         WHERE thread_id = $1 AND comment_id > $2
         ORDER BY comment_id ASC
         LIMIT $3`,
        threadID, after, commentPageSize+1,
    )
    if err != nil {
        log.Printf("GetComments query: %v", err)
        return nil, status.Error(codes.Internal, "failed to load comments")
    }
    defer rows.Close()

    resp := &threadv1.GetCommentsResponse{}
    for rows.Next() {
        var (
            c         threadv1.Comment
            userID    int64
            createdAt time.Time
        )
        if err := rows.Scan(&c.CommentId, &userID, &c.CommentMessage, &createdAt); err != nil {
            log.Printf("GetComments scan: %v", err)
            return nil, status.Error(codes.Internal, "failed to load comments")
        }
        c.UserId = strconv.FormatInt(userID, 10)
        c.CreatedAtUnix = createdAt.Unix()
        resp.Comments = append(resp.Comments, &c)
    }
    if err := rows.Err(); err != nil {
        log.Printf("GetComments rows: %v", err)
        return nil, status.Error(codes.Internal, "failed to load comments")
    }

    if len(resp.Comments) > commentPageSize {
        resp.Comments = resp.Comments[:commentPageSize]
        resp.NextAfterCommentId = resp.Comments[commentPageSize-1].CommentId
    }
    if err := h.DB.QueryRowContext(ctx,
        `SELECT COUNT(*) FROM comment WHERE thread_id = $1`, threadID,
    ).Scan(&resp.TotalComments); err != nil {
        log.Printf("GetComments count: %v", err)
        return nil, status.Error(codes.Internal, "failed to count comments")
    }
    return resp, nil
}