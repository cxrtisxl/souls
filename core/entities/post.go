package entities

import (
	"context"
	"fmt"
	"strings"
	"time"

	b64 "encoding/base64"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/jackc/pgx/v5"
)

type Post struct {
	FeedID    string     `json:"feed_id,omitempty"`
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	EditedAt  *time.Time `json:"edited_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	// Reactions
	// Comments count
}

type Posts struct {
	Items []Post `json:"items"`
	Next  string `json:"next,omitempty"`
}

type PostError struct {
	Code    int
	Message string
}

func (e *PostError) Error() string {
	return e.Message
}

const POSTS_CURSOR_SEPARATOR = "|"

func (p *Post) Cursor() string {
	cursorCreatedDate := p.CreatedAt.Format(time.RFC3339Nano)
	return b64.StdEncoding.EncodeToString([]byte(cursorCreatedDate + POSTS_CURSOR_SEPARATOR + p.ID))
}

func PostsByFeedID(FeedID string, limit int, b64Cursor string) (*Posts, error) {
	// AND (created_at, id) < ($2, $3)
	// ORDER BY created_at DESC, id DESC
	var rows pgx.Rows
	var err error

	if b64Cursor == "" {
		rows, err = services.DB.Query(
			context.Background(),
			`
				SELECT
					feed_id,
					id,
					title,
					content,
					edited_at,
					created_at
				FROM posts
				WHERE feed_id = $1
				ORDER BY created_at DESC, id DESC
				LIMIT $2
        	`,
			FeedID,
			limit+1,
		)
	} else {
		sDec, err := b64.StdEncoding.DecodeString(b64Cursor)
		if err != nil {
			return nil, &PostError{
				Code:    233, // WC (Wrong Cursor)
				Message: fmt.Sprint("wrong cursor", b64Cursor),
			}
		}
		cursor := strings.Split(string(sDec), POSTS_CURSOR_SEPARATOR)
		if len(cursor) != 2 {
			return nil, &PostError{
				Code:    233, // WC (Wrong Cursor)
				Message: fmt.Sprint("wrong cursor", b64Cursor),
			}
		}
		rows, err = services.DB.Query(
			context.Background(),
			`
				SELECT
					feed_id,
					id,
					title,
					content,
					edited_at,
					created_at
				FROM posts
				WHERE feed_id = $1
					AND (created_at, id) <= ($2, $3)
				ORDER BY created_at DESC, id DESC
				LIMIT $4
        	`,
			FeedID,
			cursor[0],
			cursor[1],
			limit+1,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts = make([]Post, 0)
	for rows.Next() {
		post := Post{}

		err := rows.Scan(
			&post.FeedID,
			&post.ID,
			&post.Title,
			&post.Content,
			&post.EditedAt,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if len(posts) == limit+1 {
		last := posts[len(posts)-1]
		return &Posts{
			Items: posts[:len(posts)-1],
			Next:  last.Cursor(),
		}, nil
	}

	return &Posts{
		Items: posts,
		Next:  "",
	}, nil
}
