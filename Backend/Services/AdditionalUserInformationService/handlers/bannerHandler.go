package handlers

import (
	"context"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"
)

func (h *AdditionalUserInfoHandler) UploadBanner(ctx context.Context, req *additionaluserinfov1.UploadBannerRequest) (*additionaluserinfov1.UploadBannerResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.setImage(ctx, userID, "banner_path", bannerFolder, req.GetStoragePath()); err != nil {
		return nil, err
	}
	return &additionaluserinfov1.UploadBannerResponse{UserBanner: req.GetStoragePath()}, nil
}

func (h *AdditionalUserInfoHandler) RemoveBanner(ctx context.Context, _ *additionaluserinfov1.RemoveBannerRequest) (*additionaluserinfov1.RemoveBannerResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	removed, err := h.removeImage(ctx, userID, "banner_path")
	if err != nil {
		return nil, err
	}
	return &additionaluserinfov1.RemoveBannerResponse{Removed: removed}, nil
}
