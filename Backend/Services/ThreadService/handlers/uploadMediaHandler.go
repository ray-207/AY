package handlers

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "log"
    "strconv"
    "strings"

    threadv1 "AyBackend/gen/thread/v1"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

func (h *ThreadHandler) CreateMediaUploadUrl(
    ctx context.Context,
    req *threadv1.CreateMediaUploadUrlRequest,
) (*threadv1.CreateMediaUploadUrlResponse, error) {

    md, ok := metadata.FromIncomingContext(ctx)

    if !ok {
        return nil, status.Error(
            codes.Unauthenticated,
            "missing authentication metadata",
        )
    }

    userIDs := md.Get("x-user-id")

    if len(userIDs) == 0 || userIDs[0] == "" {
        return nil, status.Error(
            codes.Unauthenticated,
            "missing user ID",
        )
    }

    userID := userIDs[0]

    parsedID, err := strconv.ParseInt(userID, 10, 64)

    if err != nil || parsedID <= 0 {
        return nil, status.Error(
            codes.Unauthenticated,
            "invalid user ID",
        )
    }

    allowedTypes := map[string]string{
        "image/jpeg":      "jpg",
        "image/png":       "png",
        "image/webp":      "webp",
        "image/gif":       "gif",
        "video/mp4":       "mp4",
        "video/webm":      "webm",
        "video/quicktime": "mov",
    }

    mimeType := strings.ToLower(
        strings.TrimSpace(req.GetMimeType()),
    )

    extension, exists := allowedTypes[mimeType]

    if !exists {
        return nil, status.Error(
            codes.InvalidArgument,
            "unsupported media type",
        )
    }

    randomBytes := make([]byte, 16)

    if _, err := rand.Read(randomBytes); err != nil {
        return nil, status.Error(
            codes.Internal,
            "failed to generate filename",
        )
    }

    filename := hex.EncodeToString(randomBytes) + "." + extension

    storagePath := fmt.Sprintf(
        "threads/%d/%s",
        parsedID,
        filename,
    )

    uploadURL, err := h.Supabase.CreateSignedUploadURL(
        ctx,
        storagePath,
    )

    if err != nil {
        log.Printf("Supabase upload URL error: %v", err)

        return nil, status.Error(
            codes.Internal,
            "failed to generate upload URL",
        )
    }

    return &threadv1.CreateMediaUploadUrlResponse{
        UploadUrl:   uploadURL,
        StoragePath: storagePath,
    }, nil
}