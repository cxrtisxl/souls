package server

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/cxrtisxl/gonstruct/auth"
	"github.com/cxrtisxl/gonstruct/cors"
	"github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func Run() {
	service, err := auth.NewWebOAuthJWT(
		"https://territories-publisher-virtually-dude.trycloudflare.com",
		"https://schedules-idaho-licenses-simply.trycloudflare.com/refresh",
		http.SameSiteNoneMode,
		entities.UserFromOAuth,
		[]goth.ProviderConfig{
			&google.Config{
				ClientKey: os.Getenv("GOOGLE_KEY"),
				Secret:    os.Getenv("GOOGLE_SECRET"),
			},
		},
	)
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	err = service.Mount(mux, "/auth", httptools.DefaultErrorHandler)
	if err != nil {
		panic(err)
	}

	mux.Handle("GET /dbg", httptools.DefaultErrorHandler(httptools.HandlerFunc(DbgHandler)))

	corsService := cors.New(
		[]string{"https://schedules-idaho-licenses-simply.trycloudflare.com"},
		[]string{"GET", "POST"},
		[]string{"Content-Type", "Authorization"},
	)
	addr := "127.0.0.1:8080"
	slog.Info("running server on " + addr)
	err = http.ListenAndServe(addr, corsService.Middleware(mux))
	if err != nil {
		panic(err)
	}
}
