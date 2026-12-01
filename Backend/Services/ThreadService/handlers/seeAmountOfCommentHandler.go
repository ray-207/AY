package handlers

import (
	"context"
)

func (h *ThreadHandler) SeeAmountOfComment(ctx context.Context, threadIDs []int64) (map[int64]int64, error) {
	return h.countByThread(ctx,
		`SELECT thread_id, COUNT(*) FROM comment WHERE thread_id = ANY($1) GROUP BY thread_id`,
		threadIDs,
	)
}