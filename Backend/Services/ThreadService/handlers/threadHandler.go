package handlers

import(
	"context"
	"database/sql"
	"strconv"
	threadv1 "AyBackend/gen/thread/v1"
	"AyBackend/Services/ThreadService/storage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ThreadHandler struct {
	threadv1.UnimplementedThreadServiceServer

	DB *sql.DB
	Supabase *storage.SupabaseStorage
}

func userIDFromContext(ctx context.Context) (int64, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return 0, status.Error(codes.Unauthenticated, "missing authentication metadata")
    }
    ids := md.Get("x-user-id")
    if len(ids) == 0 || ids[0] == "" {
        return 0, status.Error(codes.Unauthenticated, "missing user ID")
    }
    id, err := strconv.ParseInt(ids[0], 10, 64)
    if err != nil || id <= 0 {
        return 0, status.Error(codes.Unauthenticated, "invalid user ID")
    }
    return id, nil
}

func (h *ThreadHandler) threadExists(ctx context.Context, threadID int64) (bool, error) {
    var exists bool
    err := h.DB.QueryRowContext(ctx,
        `SELECT EXISTS(SELECT 1 FROM thread WHERE thread_id = $1)`, threadID,
    ).Scan(&exists)
    return exists, err
}