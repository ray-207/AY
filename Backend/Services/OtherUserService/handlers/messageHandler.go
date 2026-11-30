package handlers

import (
	otheruserv1 "AyBackend/gen/otherUser"
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxMessageContentLen = 1000
	maxMediaMessageLen   = 300
	maxMediaPerMessage   = 10
	mediaTypeImage       = 1
	mediaTypeVideo       = 2
)

func (h *OtherUserHandler) SendMessage(ctx context.Context, req *otheruserv1.SendMessageRequest) (*otheruserv1.SendMessageResponse, error){
	me, err := userIDFromContext(ctx)

	if err != nil {
		return nil, err
	}
	to := req.GetReceiverUserId()
	content := strings.TrimSpace(req.GetMessageContent())
	media := req.GetMedia()

	if to <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid receiver")
	}
	if content == "" && len(media) == 0 {
		return nil, status.Error(codes.InvalidArgument, "message is empty")
	}
	if utf8.RuneCountInString(content) > maxMessageContentLen {
		return nil, status.Error(codes.InvalidArgument, "message too long")
	}
	if len(media) > maxMediaPerMessage {
		return nil, status.Error(codes.InvalidArgument, "too many media items")
	}

	ownPrefix := fmt.Sprintf("messages/%d/", me)
	for i, m := range media {
		link := m.GetMediaLink()
		if !strings.HasPrefix(link, ownPrefix) || strings.Contains(link, "..") {
			return nil, status.Errorf(codes.InvalidArgument, "media %d: invalid storage path", i)
		}
		if t := m.GetMediaType(); t != mediaTypeImage && t != mediaTypeVideo {
			return nil, status.Errorf(codes.InvalidArgument, "media %d: invalid type", i)
		}
		if utf8.RuneCountInString(m.GetMediaMessage()) > maxMediaMessageLen {
			return nil, status.Errorf(codes.InvalidArgument, "media %d: caption too long", i)
		}
	}

	if to != me {
		if err := h.userExists(ctx, to); err != nil {
			return nil, err
		}
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	defer tx.Rollback()

	if err := h.ensureUser(ctx, tx, me); err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}
	if to != me {
		if err := h.ensureUser(ctx, tx, to); err != nil {
			log.Println(err)
			return nil, status.Error(codes.Internal, "internal server error!")
		}
	}

	var id int64
	var t time.Time
	err = tx.QueryRowContext(ctx,
		`INSERT INTO userMessage (sender_user_id, receiver_user_id, message_content)
		VALUES ($1, $2, NULLIF($3, ''))
		RETURNING message_id, created_at`,
		me, to, content).Scan(&id, &t)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	for i, m := range media {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO messageMedia (message_id, media_type, media_link, display_order, media_message)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
			id,
			m.GetMediaType(),
			m.GetMediaLink(),
			i,
			strings.TrimSpace(m.GetMediaMessage()),
		)
		if err != nil {
			log.Println(err)
			return nil, status.Error(codes.Internal, "failed to save media")
		}
	}

	if err := tx.Commit(); err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error!")
	}

	return &otheruserv1.SendMessageResponse{MessageId: id, CreatedAtUnix: t.Unix()}, nil
}
