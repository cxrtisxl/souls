package entities

import (
	"context"
	b64 "encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
	"github.com/jackc/pgx/v5"
)

type CommentRaw struct {
	ID           string    `json:"id"`
	PostID       string    `json:"post_id"`
	AuthorID     string    `json:"author_id"`
	AuthorHandle string    `json:"author_handle"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
}

type Comment struct {
	ID        string       `json:"id"`
	PostID    string       `json:"post_id"`
	Author    *UserProfile `json:"author"`
	Content   string       `json:"content"`
	CreatedAt time.Time    `json:"created_at"`
}

func (cr *CommentRaw) ToComment() Comment {
	return Comment{
		ID:     cr.ID,
		PostID: cr.PostID,
		Author: &UserProfile{
			ID:     cr.AuthorID,
			Handle: cr.AuthorHandle,
		},
		Content:   cr.Content,
		CreatedAt: cr.CreatedAt,
	}
}

func (c *Comment) Cursor() string {
	cursorCreatedDate := c.CreatedAt.Format(time.RFC3339Nano)
	return b64.StdEncoding.EncodeToString([]byte(cursorCreatedDate + tools.CURSOR_SEPARATOR + c.ID))
}

func CommentsByPost(postID string, limit int, b64Cursor string) (*tools.CursorResponse[Comment], error) {
	var rows pgx.Rows
	var err error
	if b64Cursor == "" {
		rows, err = services.DB.Query(
			context.Background(),
			`
			SELECT
				c.id,
				c.post_id,
				u.id as author_id,
				u.handle as author_handle,
				c.content,
				c.created_at
			FROM comments c
			join users u on c.author_id = u.id
			WHERE c.post_id = $1
			ORDER BY c.created_at ASC, c.id ASC
			LIMIT $2;
        `,
			postID, limit+1,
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
					c.id,
					c.post_id,
					u.id as author_id,
					u.handle as author_handle,
					c.content,
					c.created_at
				FROM comments c
				join users u on c.author_id = u.id
				WHERE c.post_id = $1
					AND (c.created_at, c.id) >= ($2, $3)
				ORDER BY c.created_at ASC, c.id ASC
				LIMIT $4;
        	`,
			postID, cursor[0], cursor[1], limit+1,
		)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments = make([]Comment, 0)
	for rows.Next() {
		commentRaw := CommentRaw{}

		err := rows.Scan(
			&commentRaw.ID,
			&commentRaw.PostID,
			&commentRaw.AuthorID,
			&commentRaw.AuthorHandle,
			&commentRaw.Content,
			&commentRaw.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		comments = append(comments, commentRaw.ToComment())
	}

	if len(comments) == limit+1 {
		last := comments[len(comments)-1]
		return &tools.CursorResponse[Comment]{
			Items: comments[:len(comments)-1],
			Next:  last.Cursor(),
		}, nil
	}

	return &tools.CursorResponse[Comment]{
		Items: comments,
		Next:  "",
	}, nil
}
