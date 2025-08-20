package changealias

import (
	"golang.org/x/exp/slog"
	"net/http"
	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	OldAlias string `validate:"required, nefield=NewAlias"`
	NewAlias string
}

type Response struct {
	resp.Response
	NewAlias string `json:"newAlias"`
}

type AliasUpdater interface {
	UpdateAlias(oldAlias string, newAlias string) error
}

func New(log *slog.Logger, aliasUpdater AliasUpdater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "http-server.handlers.url.changealias.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		err := render.DecodeJSON(r.Body, &req)

		if err != nil {
			log.Error("failed to decode request body", sl.Err(err))
			render.JSON(w, r, resp.Error("failed to decode request"))

			return
		}

		log.Info("request body decoded", slog.Any("request", req))

		if err := validator.New().Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)
			log.Error("invalid request", sl.Err(err))

			render.JSON(w, r, resp.ValidationError(validateErr))

			return
		}

		err = aliasUpdater.UpdateAlias(req.OldAlias, req.NewAlias)

		if err != nil {
			log.Error("cant update alias")
			render.JSON(w, r, resp.Error("cant update alias"))

			return
		}

		render.JSON(w, r, Response{
			Response: resp.OK(),
			NewAlias: req.NewAlias,
		})
	}
}
