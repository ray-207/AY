package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	profileFolder = "profiles"
	bannerFolder  = "banners"
)

func (h *AdditionalUserInfoHandler) CreateImageUploadUrl(ctx context.Context, req *additionaluserinfov1.CreateImageUploadUrlRequest) (*additionaluserinfov1.CreateImageUploadUrlResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var folder string
	switch req.GetKind() {
	case additionaluserinfov1.ImageKind_IMAGE_KIND_PROFILE:
		folder = profileFolder
	case additionaluserinfov1.ImageKind_IMAGE_KIND_BANNER:
		folder = bannerFolder
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid image kind")
	}

	allowedTypes := map[string]string{
		"image/jpeg": "jpg",
		"image/png":  "png",
		"image/webp": "webp",
		"image/gif":  "gif",
	}
	extension, ok := allowedTypes[strings.ToLower(strings.TrimSpace(req.GetMimeType()))]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "unsupported image type")
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, status.Error(codes.Internal, "failed to generate filename")
	}

	storagePath := fmt.Sprintf("%s/%d/%s.%s", folder, userID, hex.EncodeToString(randomBytes), extension)

	uploadURL, err := h.Supabase.CreateSignedUploadURL(ctx, storagePath)
	if err != nil {
		log.Printf("Supabase upload URL error: %v", err)
		return nil, status.Error(codes.Internal, "failed to generate upload URL")
	}

	return &additionaluserinfov1.CreateImageUploadUrlResponse{
		UploadUrl:   uploadURL,
		StoragePath: storagePath,
	}, nil
}
