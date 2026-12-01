package handlers

import (
	"context"

	threadv1 "AyBackend/gen/thread/v1"
)

func (h *ThreadHandler) SeeAmountOfComment(ctx context.Context, req *threadv1.SeeAmountRequest) (*threadv1.SeeAmountResponse, error) {
	return h.seeAmount(ctx, req.GetThreadIds(),
		`SELECT thread_id, COUNT(*) FROM comment WHERE thread_id = ANY($1) GROUP BY thread_id`,
		"SeeAmountOfComment",
	)
}
