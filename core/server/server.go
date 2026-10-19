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

	authInit(mux, "/discover")
	private := auth.Middleware

	mux.Handle("GET /user", errHandler(private(UserHandler)))
	mux.Handle("GET /profile", errHandler(UserProfileHandler))
	mux.Handle("GET /feed", errHandler(FeedHandler))
	mux.Handle("GET /feed_enriched", errHandler(FeedEnrichedHandler))
	mux.Handle("GET /posts", errHandler(PostsHandler))
	mux.Handle("GET /comments", errHandler(CommentsHandler))

	corsService := cors.New(
		[]string{os.Getenv("APP_DOMAIN")},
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
