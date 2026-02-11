package http

import (
	"net/http"
)

// ---------- Candidate Tasks (Required) ----------

// GET /api/movies/{id}/comments
func (a *API) handleListMovieComments(w http.ResponseWriter, r *http.Request) {
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}

// POST /api/movies/{id}/comments
func (a *API) handleAddMovieComment(w http.ResponseWriter, r *http.Request) {
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}

// POST /api/movies/{id}/rating
func (a *API) handleRateMovie(w http.ResponseWriter, r *http.Request) {
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}

// ---------- Bonus (Optional) ----------

// Optional: POST /api/users/{userId}/favorites/{movieId}
func (a *API) handleAddFavorite(w http.ResponseWriter, r *http.Request) { // Optional
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}

// Optional: DELETE /api/users/{userId}/favorites/{movieId}
func (a *API) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) { // Optional
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}

// Optional: GET /api/users/{userId}/favorites
func (a *API) handleListFavorites(w http.ResponseWriter, r *http.Request) { // Optional
	// TODO: implementation
	writeError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "not implemented")
}
