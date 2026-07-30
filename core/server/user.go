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

func userHandler(w http.ResponseWriter, r *http.Request) error {
	id, ok := auth.UserID(r.Context())
	if !ok {
		return &httptools.StatusError{
			Code: 401,
			Err:  errors.New("wasn't able to retrieve user id from the context"),
		}
	}
	user, err := entities.UserById(id)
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
