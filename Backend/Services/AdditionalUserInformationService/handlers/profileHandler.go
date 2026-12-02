package handlers

import (
	"context"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"
)

func (h *AdditionalUserInfoHandler) UploadProfile(ctx context.Context, req *additionaluserinfov1.UploadProfileRequest) (*additionaluserinfov1.UploadProfileResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.setImage(ctx, userID, "profile_picture_path", profileFolder, req.GetStoragePath()); err != nil {
		return nil, err
	}
	return &additionaluserinfov1.UploadProfileResponse{UserProfile: req.GetStoragePath()}, nil
}

func (h *AdditionalUserInfoHandler) RemoveProfile(ctx context.Context, _ *additionaluserinfov1.RemoveProfileRequest) (*additionaluserinfov1.RemoveProfileResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	removed, err := h.removeImage(ctx, userID, "profile_picture_path")
	if err != nil {
		return nil, err
	}
	return &additionaluserinfov1.RemoveProfileResponse{Removed: removed}, nil
}
