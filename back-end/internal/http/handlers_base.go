package http

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"github.com/bluecontor/test-2026-i/internal/model"
	"github.com/bluecontor/test-2026-i/internal/store"
)

// ---------- helpers (puedes dejarlos en tu archivo actual) ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

// ---------- handlers ----------

// POST /api/auth/register
func (a *API) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Password = strings.TrimSpace(req.Password)

	if req.Name == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION", "name, email and password are required")
		return
	}

	created, err := a.Store.CreateUser(req)
	if err != nil {
		if err == store.ErrAlreadyExists {
			writeError(w, http.StatusConflict, "ALREADY_EXISTS", "email already registered")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "unexpected error")
		return
	}

	// No devolvemos password
	resp := model.LoginResponse{
		UserID:    created.ID,
		UserName:  created.Name,
		AvatarURL: created.AvatarURL,
	}

	writeJSON(w, http.StatusCreated, resp)
}

// POST /api/auth/login
func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	pass := strings.TrimSpace(req.Password)

	if email == "" || pass == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION", "email and password are required")
		return
	}

	u, err := a.Store.Authenticate(email, pass)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "unexpected error")
		return
	}

	resp := model.LoginResponse{
		UserID:    u.ID,
		UserName:  u.Name,
		AvatarURL: u.AvatarURL,
	}

	writeJSON(w, http.StatusOK, resp)
}

// GET /api/movies?page=1&page_size=12
func (a *API) handleListMovies(w http.ResponseWriter, r *http.Request) {
	page := parseIntQuery(r, "page", 1)
	pageSize := parseIntQuery(r, "page_size", 12)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 12
	}
	if pageSize > 50 {
		pageSize = 50
	}

	items, total := a.Store.ListMovieViewsPage(page, pageSize)

	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	resp := model.PageResponse[model.MovieView]{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}

	writeJSON(w, http.StatusOK, resp)
}

// GET /api/movies/{id}
func (a *API) handleGetMovie(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid movie id")
		return
	}

	m, err := a.Store.GetMovieViewByID(id)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "movie not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "unexpected error")
		return
	}

	writeJSON(w, http.StatusOK, m)
}

// GET /api/movies/{id}/showtimes
func (a *API) handleGetMovieShowtimes(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	movieID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || movieID <= 0 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid movie id")
		return
	}

	// Ensure movie exists and get showtimes
	showtimes, err := a.Store.GetMovieShowtimes(movieID)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "movie not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "unexpected error")
		return
	}

	loc, err := time.LoadLocation("America/Guayaquil")
	if err != nil {
		loc = time.FixedZone("ECT", -5*60*60)
	}

	// Group by Ecuador local date
	type dayAgg struct {
		date    string
		regular []model.MovieShowtimeItem
		vip     []model.MovieShowtimeItem
	}

	byDate := make(map[string]*dayAgg)

	for _, st := range showtimes {
		t := st.StartAtEC.In(loc)
		dateKey := t.Format("2006-01-02")
		timeStr := t.Format("15:04")

		d, ok := byDate[dateKey]
		if !ok {
			d = &dayAgg{date: dateKey}
			byDate[dateKey] = d
		}

		item := model.MovieShowtimeItem{
			Time:   timeStr,
			Status: st.Status,
		}

		if st.IsVIP {
			d.vip = append(d.vip, item)
		} else {
			d.regular = append(d.regular, item)
		}
	}

	// Convert map to slice and sort
	dates := make([]model.MovieShowtimeDay, 0, len(byDate))
	for _, d := range byDate {
		sort.Slice(d.regular, func(i, j int) bool { return d.regular[i].Time < d.regular[j].Time })
		sort.Slice(d.vip, func(i, j int) bool { return d.vip[i].Time < d.vip[j].Time })

		dates = append(dates, model.MovieShowtimeDay{
			Date:    d.date,
			Regular: d.regular,
			VIP:     d.vip,
		})
	}

	sort.Slice(dates, func(i, j int) bool { return dates[i].Date < dates[j].Date })

	resp := model.MovieShowtimesResponse{
		MovieID:   movieID,
		Showtimes: dates,
	}

	writeJSON(w, http.StatusOK, resp)
}

func parseIntQuery(r *http.Request, key string, def int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
