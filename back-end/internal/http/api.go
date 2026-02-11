package http

import (
	"fmt"
	"net/http"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"

	"github.com/bluecontor/test-2026-i/internal/store"
)

type API struct {
	Store *store.MemoryStore
}

func NewAPI(s *store.MemoryStore) *API {
	return &API{Store: s}
}

func (a *API) Router() http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}).Methods(http.MethodGet)

	api := r.PathPrefix("/api").Subrouter()

	authAPI := "auth"
	api.HandleFunc(fmt.Sprintf("/%s/register", authAPI), a.handleRegister).Methods(http.MethodPost)
	api.HandleFunc(fmt.Sprintf("/%s/login", authAPI), a.handleLogin).Methods(http.MethodPost)

	movieAPI := "movies"
	api.HandleFunc(fmt.Sprintf("/%s", movieAPI), a.handleListMovies).Methods(http.MethodGet)
	api.HandleFunc(fmt.Sprintf("/%s/{id}", movieAPI), a.handleGetMovie).Methods(http.MethodGet)
	api.HandleFunc(fmt.Sprintf("/%s/{id}/showtimes", movieAPI), a.handleGetMovieShowtimes).Methods(http.MethodGet)

	// Candidate tasks (required)
	api.HandleFunc(fmt.Sprintf("/%s/{id}/comments", movieAPI), a.handleListMovieComments).Methods(http.MethodGet)
	api.HandleFunc(fmt.Sprintf("/%s/{id}/comments", movieAPI), a.handleAddMovieComment).Methods(http.MethodPost)
	api.HandleFunc(fmt.Sprintf("/%s/{id}/rating", movieAPI), a.handleRateMovie).Methods(http.MethodPost)

	// Optional
	userAPI := "users"
	api.HandleFunc(fmt.Sprintf("/%s/{userId}/favorites/{movieId}", userAPI), a.handleAddFavorite).Methods(http.MethodPost)      // Optional
	api.HandleFunc(fmt.Sprintf("/%s/{userId}/favorites/{movieId}", userAPI), a.handleRemoveFavorite).Methods(http.MethodDelete) // Optional
	api.HandleFunc(fmt.Sprintf("/%s/{userId}/favorites", userAPI), a.handleListFavorites).Methods(http.MethodGet)               // Optional

	cors := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "PATCH"}),
		handlers.AllowedHeaders([]string{"Content-Type"}),
	)

	return cors(r)
}
