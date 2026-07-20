package server

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/cxrtisxl/gonstruct/cors"
	gtools "github.com/cxrtisxl/gonstruct/httptools"
)

var errHandler = gtools.DefaultErrorHandler

func Run() {
	mux := http.NewServeMux()

	authInit(mux, "/account")
	var private = auth.Middleware

	mux.Handle("GET /account", errHandler(private(AccountHandler)))

	corsService := cors.New(
		[]string{os.Getenv("UI_DOMAIN")},
		[]string{"GET", "POST"},
		[]string{"Content-Type", "Authorization"},
	)
	addr := "127.0.0.1:8080"
	slog.Info("running server on " + addr)
	err := http.ListenAndServe(addr, corsService.Middleware(mux))
	if err != nil {
		panic(err)
	}
}
