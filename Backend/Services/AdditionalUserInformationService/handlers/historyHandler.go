package handlers

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxSearchQueryLen   = 300
	defaultHistoryLimit = 20
	maxHistoryLimit     = 50
)

func (h *AdditionalUserInfoHandler) InsertUserHistory(ctx context.Context, req *additionaluserinfov1.InsertUserHistoryRequest) (*additionaluserinfov1.InsertUserHistoryResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	query := strings.TrimSpace(req.GetSearchQuery())
	if query == "" {
		return nil, status.Error(codes.InvalidArgument, "search query cannot be empty")
	}
	if utf8.RuneCountInString(query) > maxSearchQueryLen {
		return nil, status.Error(codes.InvalidArgument, "search query too long")
	}

	if err := h.ensureUser(ctx, userID); err != nil {
		log.Printf("InsertUserHistory ensure user: %v", err)
		return nil, status.Error(codes.Internal, "failed to save search history")
	}

	var searchID int64
	var searchedAt time.Time
	if err := h.DB.QueryRowContext(ctx,
		`INSERT INTO userSearchHistory (user_id, search_query) VALUES ($1, $2)
		 RETURNING search_id, searched_at`,
		userID, query,
	).Scan(&searchID, &searchedAt); err != nil {
		log.Printf("InsertUserHistory: %v", err)
		return nil, status.Error(codes.Internal, "failed to save search history")
	}

	return &additionaluserinfov1.InsertUserHistoryResponse{
		SearchId:   searchID,
		SearchedAt: searchedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (h *AdditionalUserInfoHandler) GetUserHistory(ctx context.Context, req *additionaluserinfov1.GetUserHistoryRequest) (*additionaluserinfov1.GetUserHistoryResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	limit := req.GetLimit()
	if limit <= 0 {
		limit = defaultHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}

	rows, err := h.DB.QueryContext(ctx,
		`SELECT search_id, search_query, searched_at FROM userSearchHistory
		 WHERE user_id = $1 ORDER BY searched_at DESC LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		log.Printf("GetUserHistory: %v", err)
		return nil, status.Error(codes.Internal, "failed to get search history")
	}
	defer rows.Close()

	history := []*additionaluserinfov1.SearchHistoryItem{}
	for rows.Next() {
		var item additionaluserinfov1.SearchHistoryItem
		var searchedAt time.Time
		if err := rows.Scan(&item.SearchId, &item.SearchQuery, &searchedAt); err != nil {
			log.Printf("GetUserHistory scan: %v", err)
			return nil, status.Error(codes.Internal, "failed to get search history")
		}
		item.SearchedAt = searchedAt.UTC().Format(time.RFC3339)
		history = append(history, &item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("GetUserHistory rows: %v", err)
		return nil, status.Error(codes.Internal, "failed to get search history")
	}

	return &additionaluserinfov1.GetUserHistoryResponse{History: history}, nil
}
