package server

import (
	"encoding/json"
	"net/http"

	"github.com/cxrtisxl/souls/core/entities"
)

func DbgHandler(w http.ResponseWriter, r *http.Request) error {
	u, _ := entities.TryNewUser(r.URL.Query()["id"][0])
	ub, err := json.Marshal(u)
	if err != nil {
		return err
	}
	w.Write(ub)
	return nil
}
