package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var allowedMediaTypes = map[string]string{
	"image/jpeg":      "jpg",
	"image/png":       "png",
	"image/webp":      "webp",
	"image/gif":       "gif",
	"video/mp4":       "mp4",
	"video/webm":      "webm",
	"video/quicktime": "mov",
}
func (h *OtherUserHandler) CreateMessageMediaUploadUrl(ctx context.Context, req *otheruserv1.CreateMessageMediaUploadUrlRequest) (*otheruserv1.CreateMessageMediaUploadUrlResponse, error){
	me, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	mimeType := strings.ToLower(strings.TrimSpace(req.GetMimeType()))
	extension, ok := allowedMediaTypes[mimeType]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "unsupported media type")
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, status.Error(codes.Internal, "failed to generate filename")
	}

	storagePath := fmt.Sprintf("messages/%d/%s.%s", me, hex.EncodeToString(randomBytes), extension)

	uploadURL, err := h.Supabase.CreateSignedUploadURL(ctx, storagePath)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "failed to generate upload URL")
	}

	return &otheruserv1.CreateMessageMediaUploadUrlResponse{
		UploadUrl:   uploadURL,
		StoragePath: storagePath,
	}, nil
}