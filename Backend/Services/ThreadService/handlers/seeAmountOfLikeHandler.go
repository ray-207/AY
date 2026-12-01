package handlers

import (
	"context"
	"log"

	threadv1 "AyBackend/gen/thread/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxAmountThreadIDs = 100

func (h *ThreadHandler) SeeAmountOfLike(ctx context.Context, req *threadv1.SeeAmountRequest) (*threadv1.SeeAmountResponse, error) {
	return h.seeAmount(ctx, req.GetThreadIds(),
		`SELECT thread_id, COUNT(*) FROM threadLike WHERE thread_id = ANY($1) GROUP BY thread_id`,
		"SeeAmountOfLike",
	)
}

func (h *ThreadHandler) seeAmount(ctx context.Context, threadIDs []int64, query string, name string) (*threadv1.SeeAmountResponse, error) {
	if _, err := userIDFromContext(ctx); err != nil {
		return nil, err
	}
	if len(threadIDs) > maxAmountThreadIDs {
		return nil, status.Error(codes.InvalidArgument, "too many thread IDs")
	}
	counts, err := h.countByThread(ctx, query, threadIDs)
	if err != nil {
		log.Printf("%s: %v", name, err)
		return nil, status.Error(codes.Internal, "failed to count")
	}
	return &threadv1.SeeAmountResponse{Amounts: counts}, nil
}

func (h *ThreadHandler) countByThread(ctx context.Context, query string, threadIDs []int64) (map[int64]int64, error) {
	counts := make(map[int64]int64, len(threadIDs))
	if len(threadIDs) == 0 {
		return counts, nil
	}
	for _, id := range threadIDs {
		counts[id] = 0
	}
	rows, err := h.DB.QueryContext(ctx, query, threadIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var threadID, count int64
		if err := rows.Scan(&threadID, &count); err != nil {
			return nil, err
		}
		counts[threadID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}