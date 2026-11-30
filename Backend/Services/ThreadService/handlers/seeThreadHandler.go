package handlers

import (
    "context"
    "strconv"
    "log"
    "time"

    threadv1 "AyBackend/gen/thread/v1"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func (h *ThreadHandler) SeeThread(
    ctx context.Context,
    req *threadv1.SeeThreadRequest,
) (*threadv1.SeeThreadResponse, error) {
    log.Println("SeeThread handler called!")

    const pageSize int64 = 5

    offset := req.GetOffset()

    if offset < 0 {
        return nil, status.Error(
            codes.InvalidArgument,
            "offset cannot be negative",
        )
    }

    rows, err := h.DB.QueryContext(
        ctx,
        `
        WITH ranked_threads AS (
            SELECT
                thread_id,
                user_id,
                COALESCE(thread_message, '') AS thread_message,
                created_at,
                ROW_NUMBER() OVER (
                    ORDER BY created_at DESC, thread_id DESC
                ) AS position,
                COUNT(*) OVER() AS total
            FROM thread
        )
        SELECT
            thread_id,
            user_id,
            thread_message,
            created_at,
            total
        FROM ranked_threads
        ORDER BY
            (position - 1 - ($1 % total) + total) % total
        LIMIT $2
        `,
        offset,
        pageSize,
    )

    if err != nil {
        return nil, status.Error(
            codes.Internal,
            err.Error(),
        )
    }
    defer rows.Close()

    type threadRow struct {
        id      int64
        userID  int64
        message string
        createdAt time.Time
    }

    var threads []threadRow
    var totalThreads int64

    for rows.Next() {
        var t threadRow

        if err := rows.Scan(
            &t.id,
            &t.userID,
            &t.message,
            &t.createdAt,
            &totalThreads,
        ); err != nil {
            return nil, status.Error(
                codes.Internal,
                err.Error(),
            )
        }

        threads = append(threads, t)
    }

    if err := rows.Err(); err != nil {
        return nil, status.Error(
            codes.Internal,
            err.Error(),
        )
    }

    response := &threadv1.SeeThreadResponse{
        TotalThreads: totalThreads,
    }

    if totalThreads == 0 {
        return response, nil
    }
    for _, t := range threads {

        feed := &threadv1.ThreadMedia{
            ThreadId:             t.id,
            ThreadMessageContent: t.message,
            ThreadUserId:         strconv.FormatInt(t.userID, 10),
            CreatedAtUnix:        t.createdAt.Unix(),
        }

        mediaRows, err := h.DB.QueryContext(
            ctx,
            `
            SELECT
                thread_data_link,
                thread_data_type,
                display_order,
                COALESCE(medialink_message, '') AS medialink_message
            FROM medialink
            WHERE thread_id = $1
            ORDER BY display_order ASC, medialink_id ASC
            `,
            t.id,
        )

        if err != nil {
            return nil, status.Error(
                codes.Internal,
                err.Error(),
            )
        }

        for mediaRows.Next() {

            media := &threadv1.MediaLink{}

            if err := mediaRows.Scan(
                &media.ThreadDataLink,
                &media.ThreadType,
                &media.DisplayOrder,
                &media.MediaLinkMessage,
            ); err != nil {
                mediaRows.Close()

                return nil, status.Error(
                    codes.Internal,
                    err.Error(),
                )
            }

            feed.MediaLinks = append(
                feed.MediaLinks,
                media,
            )
        }

        if err := mediaRows.Err(); err != nil {
            mediaRows.Close()

            return nil, status.Error(
                codes.Internal,
                "failed to iterate media",
            )
        }

        mediaRows.Close()

        response.Feeds = append(
            response.Feeds,
            feed,
        )
    }
    currentOffset := offset % totalThreads
    response.NextOffset = (currentOffset + int64(len(threads))) % totalThreads

    return response, nil
}