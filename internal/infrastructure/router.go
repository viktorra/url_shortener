package infrastructure

import (
	"net/http"

	"github.com/viktorra/url_shortener/internal/adapter/handler"
)

func NewRouter(urlHandler *handler.URLHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/shorten", urlHandler.Shorten)
	mux.HandleFunc("GET /{code}", urlHandler.Redirect)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("OK"))
		if err != nil {
			return
		}
	})

	return mux
}
