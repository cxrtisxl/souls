package entities

import (
	"context"
	"fmt"
	"strings"
	"time"

	b64 "encoding/base64"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
	"github.com/jackc/pgx/v5"
)

type Post struct {
	FeedID    string                         `json:"feed_id,omitempty"`
	ID        string                         `json:"id"`
	Title     string                         `json:"title"`
	Content   string                         `json:"content"`
	EditedAt  *time.Time                     `json:"edited_at,omitempty"`
	CreatedAt time.Time                      `json:"created_at"`
	Comments  *tools.CursorResponse[Comment] `json:"comments"`
	// Reactions
	// Comments count
}

func (p *Post) Cursor() string {
	cursorCreatedDate := p.CreatedAt.Format(time.RFC3339Nano)
	return b64.StdEncoding.EncodeToString([]byte(cursorCreatedDate + tools.CURSOR_SEPARATOR + p.ID))
}

func PostsByFeedID(FeedID string, limit int, b64Cursor string, commentsLimit int) (*tools.CursorResponse[Post], error) {
	// AND (created_at, id) < ($2, $3)
	// ORDER BY created_at DESC, id DESC
	var rows pgx.Rows
	var err error

	if b64Cursor == "" {
		rows, err = services.DB.Query(
			context.Background(),
			`
				SELECT
					p.feed_id,
					p.id,
					p.title,
					p.content,
					p.edited_at,
					p.created_at,
					(select COALESCE(jsonb_agg(csq), '[]'::jsonb)
						FROM (
							SELECT
								c.id,
								c.post_id,
								u.id as author_id,
								u.handle as author_handle,
								c.content,
								c.created_at
							FROM comments c
							join users u on c.author_id = u.id
							WHERE c.post_id = p.id
							ORDER BY c.created_at, c.id
							LIMIT $3
						) AS csq
					) as comments
				FROM posts p
				WHERE p.feed_id = $1
				ORDER BY p.created_at DESC, p.id DESC
				LIMIT $2
        	`,
			FeedID, limit+1, commentsLimit,
		)
	} else {
		var sDec []byte
		sDec, err = b64.StdEncoding.DecodeString(b64Cursor)
		if err != nil {
			return nil, &tools.CursorError{
				Code:    233, // WC (Wrong Cursor)
				Message: fmt.Sprint("wrong cursor", b64Cursor),
			}
		}
		cursor := strings.Split(string(sDec), tools.CURSOR_SEPARATOR)
		if len(cursor) != 2 {
			return nil, &tools.CursorError{
				Code:    233, // WC (Wrong Cursor)
				Message: fmt.Sprint("wrong cursor", b64Cursor),
			}
		}
		rows, err = services.DB.Query(
			context.Background(),
			`
				SELECT
					p.feed_id,
					p.id,
					p.title,
					p.content,
					p.edited_at,
					p.created_at,
					(select COALESCE(jsonb_agg(csq), '[]'::jsonb)
						FROM (
							SELECT
								c.id,
								c.post_id,
								u.id as author_id,
								u.handle as author_handle,
								c.content,
								c.created_at
							FROM comments c
							join users u on c.author_id = u.id
							WHERE c.post_id = p.id
							ORDER BY c.created_at, c.id
							LIMIT $5
						) AS csq
					) as comments
				FROM posts p
				WHERE p.feed_id = $1
					AND (p.created_at, p.id) <= ($2, $3)
				ORDER BY p.created_at DESC, p.id DESC
				LIMIT $4
        	`,
			FeedID,
			cursor[0],
			cursor[1],
			limit+1,
			commentsLimit+1,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts = make([]Post, 0)
	for rows.Next() {
		post := Post{}
		commentsRaw := make([]CommentRaw, 0)

		err := rows.Scan(
			&post.FeedID,
			&post.ID,
			&post.Title,
			&post.Content,
			&post.EditedAt,
			&post.CreatedAt,
			&commentsRaw,
		)
		if err != nil {
			return nil, err
		}

		comments := make([]Comment, len(commentsRaw))
		for i, commentRaw := range commentsRaw {
			comments[i] = commentRaw.ToComment()
		}

		if len(comments) == commentsLimit+1 {
			last := comments[len(comments)-1]
			post.Comments = &tools.CursorResponse[Comment]{
				Items: comments[:len(comments)-1],
				Next:  last.Cursor(),
			}
		} else {
			post.Comments = &tools.CursorResponse[Comment]{
				Items: comments,
				Next:  "",
			}
		}

		posts = append(posts, post)
	}

	if len(posts) == limit+1 {
		last := posts[len(posts)-1]
		return &tools.CursorResponse[Post]{
			Items: posts[:len(posts)-1],
			Next:  last.Cursor(),
		}, nil
	}

	return &tools.CursorResponse[Post]{
		Items: posts,
		Next:  "",
	}, nil
}
