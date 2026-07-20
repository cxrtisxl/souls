package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cxrtisxl/gonstruct/httptools"
	gtools "github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
)

var AccountHandler = gtools.HandlerFunc(accountHandler)

func accountHandler(w http.ResponseWriter, r *http.Request) error {
	id, ok := auth.UserID(r.Context())
	if !ok {
		return &httptools.StatusError{
			Code: 401,
			Err:  errors.New("wasn't able to retrieve user id from the context"),
		}
	}
	account := entities.AccountById(id)
	accb, err := json.Marshal(account)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(accb)
	return nil
}
