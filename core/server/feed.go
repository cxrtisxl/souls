package server

import (
	"encoding/json"
	"errors"
	"net/http"

	gtools "github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
)

var FeedHandler = gtools.HandlerFunc(feedHandler)
var FeedEnrichedHandler = gtools.HandlerFunc(feedEnrichedHandler)

func getFeedQueryData(r *http.Request) (id string, err error) {
	id = r.URL.Query().Get("id")
	if id == "" {
		return id, &gtools.StatusError{
			Code: 400,
			Msg:  "id is not provided",
			Err:  errors.New("id is not provided"),
		}
	}
	return id, nil
}

func feedErrorHandler(err error) error {
	if err != nil {
		if feedErr, ok := err.(*entities.FeedError); ok {
			if feedErr.Code == 404 {
				return &gtools.StatusError{
					Code: 400,
					Msg:  "feed doesn't exist",
					Err:  feedErr,
				}
			}
		}
		return err
	}
	return nil
}

func feedHandler(w http.ResponseWriter, r *http.Request) error {
	// TODO private feeds
	id, err := getFeedQueryData(r)
	if err != nil {
		return err
	}

	feed, err := entities.FeedById(id)
	err = feedErrorHandler(err)
	if err != nil {
		return err
	}

	feedb, err := json.Marshal(feed)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(feedb)
	return nil
}

func feedEnrichedHandler(w http.ResponseWriter, r *http.Request) error {
	// TODO private feeds
	id, err := getFeedQueryData(r)
	if err != nil {
		return err
	}

	feed, err := entities.FeedByIdEnriched(id, 2)
	err = feedErrorHandler(err)
	if err != nil {
		return err
	}

	feedb, err := json.Marshal(feed)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(feedb)
	return nil
}
