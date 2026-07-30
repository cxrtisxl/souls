package server

import (
	"net/http"
	"os"

	gauth "github.com/cxrtisxl/gonstruct/auth"
	"github.com/cxrtisxl/gonstruct/httptools"
	"github.com/cxrtisxl/souls/core/entities"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

var auth *gauth.OAuthJWT

func authInit(mux *http.ServeMux, redirect string) {
	var err error
	auth, err = gauth.NewWebOAuthJWT(
		os.Getenv("BASE_DOMAIN"),
		os.Getenv("APP_DOMAIN")+redirect,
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

	err = auth.Mount(mux, "/auth", httptools.DefaultErrorHandler)
	if err != nil {
		panic(err)
	}
}
