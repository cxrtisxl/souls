package entities

import (
	"context"
	"fmt"

	"github.com/cxrtisxl/souls/core/services"
	"github.com/cxrtisxl/souls/core/tools"
)

type Feed struct {
	ID    string                      `json:"id"`
	Name  string                      `json:"name"`
	Posts *tools.CursorResponse[Post] `json:"posts,omitempty"`
}

type FeedError struct {
	Code    int
	Message string
}

func (e *FeedError) Error() string {
	return e.Message
}

func (f *Feed) validate(requestedID string) error {
	if f.ID == "" || f.Name == "" {
		return &FeedError{
			Code:    404,
			Message: fmt.Sprint("non-existing or malformed Feed: ", requestedID),
		}
	}
	return nil
}

func FeedById(ID string) (Feed, error) {
	row := services.DB.QueryRow(
		context.Background(),
		`
        SELECT
            id,
            name
        FROM feeds
		WHERE id = $1
        `,
		ID,
	)

	feed := Feed{}
	row.Scan(&feed.ID, &feed.Name)

	err := (&feed).validate(ID)
	if err != nil {
		return Feed{}, err
	}

	return feed, nil
}

func FeedByIdEnriched(ID string, postsLimit int) (Feed, error) {
	row := services.DB.QueryRow(
		context.Background(),
		`
			SELECT
				f.id,
				f.name,
				(select COALESCE(jsonb_agg(p), '[]'::jsonb)
					FROM (
						SELECT *
						FROM posts
						WHERE feed_id = $1
						ORDER BY created_at DESC, id DESC
						LIMIT $2
					) AS p
				) as posts
			FROM feeds AS f
			WHERE f.id = $1;
		`,
		ID,
		postsLimit+1,
	)

	posts := make([]Post, postsLimit+1)
	feed := Feed{}
	row.Scan(&feed.ID, &feed.Name, &posts)

	err := (&feed).validate(ID)
	if err != nil {
		return Feed{}, err
	}

	if len(posts) == postsLimit+1 {
		last := posts[len(posts)-1]
		feed.Posts = &tools.CursorResponse[Post]{
			Items: posts[:len(posts)-1],
			Next:  last.Cursor(),
		}
	} else {
		feed.Posts = &tools.CursorResponse[Post]{
			Items: posts,
			Next:  "",
		}
	}

	return feed, nil
}
