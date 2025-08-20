package ddelete

import (
	"golang.org/x/exp/slog"
	"net/http"

	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type URLTrasher interface {
	DeleteURL(alias string) error
}

func New(log *slog.Logger, urlTrasher URLTrasher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.delete.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		alias := chi.URLParam(r, "alias")

		if alias == "" {
			log.Info("alias is required")

			render.JSON(w, r, resp.Error("alias is requred"))
			return
		}

		err := urlTrasher.DeleteURL(alias)
		
		if err != nil {
			log.Error("cant delete url", sl.Err(err))

			render.JSON(w, r, "cant delete url");

			return 
		}

		log.Info("url deleteled")
	}
}