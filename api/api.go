package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pabloxt14/go-movie/omdb"
)

func NewHandler(apiKey string) http.Handler {
	r := chi.NewMux()

	// MIDDLEWARES
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	// ROUTES
	r.Get("/", handleSearchMovie(apiKey))

	return r
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("failed marshal json data", "error", err)

		sendJSON(w, Response{Error: "internal server error"}, http.StatusInternalServerError)

		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write response to client", "error", err)
		return
	}
}

func handleSearchMovie(apiKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		search := r.URL.Query().Get("s")

		data, err := omdb.SearchMovie(apiKey, search)
		if err != nil {
			sendJSON(w, Response{Error: "something went wrong"}, http.StatusBadGateway)
			return
		}

		sendJSON(w, Response{Data: data}, http.StatusOK)
	}
}
