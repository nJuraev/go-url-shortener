package redirect

import (
	"errors"
	"golang.org/x/exp/slog"
	"net/http"
	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

//go:generate go run github.com/vektra/mockery/v2@latest --name=URLGetter
type URLGetter interface {
	GetURL(alias string) (string, error)
}

func New(log *slog.Logger, urlGetter URLGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.redirect.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		alias := chi.URLParam(r, "alias")

		if alias == "" {
			log.Info("alias is empty")
			w.WriteHeader(http.StatusBadRequest) // Set status code to 400
			render.JSON(w, r, resp.Error("invalid request"))

			return
		}
		redirectURL, err := urlGetter.GetURL(alias)

		if errors.Is(err, storage.ErrURLNotFound) {
			log.Info("url not found")
			w.WriteHeader(http.StatusNotFound) // Set status code to 404
			render.JSON(w, r, resp.Error("url not found"))

			return
		}

		if err != nil {
			log.Error("failed to get url", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError) // Set status code to 500
			render.JSON(w, r, resp.Error("internal error"))

			return
		}

		http.Redirect(w, r, redirectURL, http.StatusFound)
	}
}
