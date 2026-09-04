package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cxrtisxl/gonstruct/httptools"
	gtools "github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
)

var UserHandler = gtools.HandlerFunc(userHandler)
var UserProfileHandler = gtools.HandlerFunc(userProfileHandler)

func userProfileHandler(w http.ResponseWriter, r *http.Request) error {
	id := r.URL.Query().Get("id")
	handle := r.URL.Query().Get("handle")
	if id == "" && handle == "" {
		return &gtools.StatusError{
			Code: 400,
			Msg:  "user id is missing",
			Err:  errors.New("user id is missing"),
		}
	}

	userProfile, err := entities.UserProfileBy(id, handle)
	if err != nil {
		return err
	}

	userProfileb, err := json.Marshal(userProfile)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(userProfileb)
	return nil
}

func userHandler(w http.ResponseWriter, r *http.Request) error {
	id, ok := auth.UserID(r.Context())
	if !ok {
		return &httptools.StatusError{
			Code: 401,
			Err:  errors.New("wasn't able to retrieve user id from the context"),
		}
	}

	if id == "" {
		return &gtools.StatusError{
			Code: 400,
			Msg:  "user id is missing",
			Err:  errors.New("user id is missing"),
		}
	}

	user, err := entities.UserBy(id, "")
	if err != nil {
		return err
	}

	userb, err := json.Marshal(user)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(userb)
	return nil
}
