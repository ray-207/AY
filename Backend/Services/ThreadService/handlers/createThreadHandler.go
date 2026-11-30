package handlers

import (
    "context"
    "fmt"
    "log"
    "strconv"
    "strings"
    "unicode/utf8"
    threadv1 "AyBackend/gen/thread/v1"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

const (
    maxThreadMessageLen = 1000
    maxMediaMessageLen  = 300
    maxMediaPerThread   = 5
    mediaTypeImage = 1
    mediaTypeVideo = 2
)

func (h *ThreadHandler) CreateThread(
    ctx context.Context,
    req *threadv1.CreateThreadRequest,
) (*threadv1.CreateThreadResponse, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Unauthenticated, "missing authentication metadata")
    }
    ids := md.Get("x-user-id")
    if len(ids) == 0 || ids[0] == "" {
        return nil, status.Error(codes.Unauthenticated, "missing user ID")
    }
    userID, err := strconv.ParseInt(ids[0], 10, 64)
    if err != nil || userID <= 0 {
        return nil, status.Error(codes.Unauthenticated, "invalid user ID")
    }
    message := strings.TrimSpace(req.GetThreadMessage())
    media := req.GetMediaLinks()

    if message == "" && len(media) == 0 {
        return nil, status.Error(codes.InvalidArgument, "thread cannot be empty")
    }
    if utf8.RuneCountInString(message) > maxThreadMessageLen {
        return nil, status.Error(codes.InvalidArgument, "thread message too long")
    }
    if len(media) > maxMediaPerThread {
        return nil, status.Error(codes.InvalidArgument, "too many media items")
    }

    ownPrefix := fmt.Sprintf("threads/%d/", userID)
    for i, m := range media {
        link := m.GetThreadDataLink()
        if !strings.HasPrefix(link, ownPrefix) || strings.Contains(link, "..") {
            return nil, status.Errorf(codes.InvalidArgument, "media %d: invalid storage path", i)
        }
        if t := m.GetThreadType(); t != mediaTypeImage && t != mediaTypeVideo {
            return nil, status.Errorf(codes.InvalidArgument, "media %d: invalid type", i)
        }
        if utf8.RuneCountInString(m.GetMediaLinkMessage()) > maxMediaMessageLen {
            return nil, status.Errorf(codes.InvalidArgument, "media %d: caption too long", i)
        }
    }
    tx, err := h.DB.BeginTx(ctx, nil)
    if err != nil {
        log.Printf("CreateThread begin tx: %v", err)
        return nil, status.Error(codes.Internal, "failed to create thread")
    }
    defer tx.Rollback()
    if _, err := tx.ExecContext(ctx,
        `INSERT INTO ayuser (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
        userID,
    ); err != nil {
        log.Printf("CreateThread ensure user: %v", err)
        return nil, status.Error(codes.Internal, "failed to create thread")
    }
    var threadID int64
    err = tx.QueryRowContext(ctx,
        `INSERT INTO thread (user_id, thread_message)
         VALUES ($1, NULLIF($2, ''))
         RETURNING thread_id`,
        userID, message,
    ).Scan(&threadID)
    if err != nil {
        log.Printf("CreateThread insert thread: %v", err)
        return nil, status.Error(codes.Internal, "failed to create thread")
    }

    for i, m := range media {
        _, err := tx.ExecContext(ctx,
            `INSERT INTO medialink
                (thread_id, thread_data_type, thread_data_link, display_order, medialink_message)
             VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
            threadID,
            m.GetThreadType(),
            m.GetThreadDataLink(),
            i, 
            strings.TrimSpace(m.GetMediaLinkMessage()),
        )
        if err != nil {
            log.Printf("CreateThread insert media: %v", err)
            return nil, status.Error(codes.Internal, "failed to save media")
        }
    }
    if err := tx.Commit(); err != nil {
        log.Printf("CreateThread commit: %v", err)
        return nil, status.Error(codes.Internal, "failed to create thread")
    }
    return &threadv1.CreateThreadResponse{Status: true}, nil
}