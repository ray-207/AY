package handlers

import (
	"context"
)

func (h *ThreadHandler) SeeAmountOfLike(ctx context.Context, threadIDs []int64) (map[int64]int64, error) {
	return h.countByThread(ctx,
		`SELECT thread_id, COUNT(*) FROM threadLike WHERE thread_id = ANY($1) GROUP BY thread_id`,
		threadIDs,
	)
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