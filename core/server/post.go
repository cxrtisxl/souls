package server

import (
	"encoding/json"
	"errors"
	"net/http"

	gtools "github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
	"github.com/cxrtisxl/souls/core/tools"
)

var PostsHandler = gtools.HandlerFunc(postsHandler)

func postsHandler(w http.ResponseWriter, r *http.Request) error {
	// TODO private posts
	feed := r.URL.Query().Get("feed_id")
	if feed == "" {
		return &gtools.StatusError{
			Code: 400,
			Msg:  "feed_id is not provided",
			Err:  errors.New("feed_id is not provided"),
		}
	}
	cursor := r.URL.Query().Get("cursor")
	posts, err := entities.PostsByFeedID(feed, 2, cursor, 2)
	if err != nil {
		if postError, ok := err.(*tools.CursorError); ok {
			if postError.Code == 233 {
				return &gtools.StatusError{
					Code: 400,
					Msg:  "wrong cursor",
					Err:  postError,
				}
			}
		}
		return err
	}
	postsb, err := json.Marshal(posts)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(postsb)
	return nil
}
