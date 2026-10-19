package server

import (
	"encoding/json"
	"errors"
	"net/http"

	gtools "github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
	"github.com/cxrtisxl/souls/core/tools"
)

var CommentsHandler = gtools.HandlerFunc(commentsHandler)

func commentsHandler(w http.ResponseWriter, r *http.Request) error {
	// TODO private posts
	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		return &gtools.StatusError{
			Code: 400,
			Msg:  "post_id is not provided",
			Err:  errors.New("post_id is not provided"),
		}
	}
	cursor := r.URL.Query().Get("cursor")
	comments, err := entities.CommentsByPost(postID, 2, cursor)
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
	commentsb, err := json.Marshal(comments)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(commentsb)
	return nil
}
