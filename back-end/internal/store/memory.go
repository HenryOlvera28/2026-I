package store

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/bluecontor/test-2026-i/internal/model"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type MemoryStore struct {
	mu sync.RWMutex

	// Users
	nextUserID   int64
	usersByID    map[int64]model.User
	usersByEmail map[string]int64

	// Movies
	moviesByID    map[int64]model.Movie
	moviesOrdered []int64

	// Showtimes: movieID -> []Showtime
	showtimesByMovie map[int64][]model.Showtime
	nextShowtimeID   int64

	// Ratings: movieID -> (userID -> value)
	ratingsByMovie map[int64]map[int64]int
}

// Seeds container (si quieres cargar todo junto desde un solo JSON)
type SeedData struct {
	Users  []model.User  `json:"users"`
	Movies []model.Movie `json:"movies"`
}

func NewMemoryStoreFromSeed(seedJSON []byte) (*MemoryStore, error) {
	var seed SeedData
	if err := json.Unmarshal(seedJSON, &seed); err != nil {
		return nil, err
	}

	s := &MemoryStore{
		nextUserID:    1,
		usersByID:     make(map[int64]model.User, len(seed.Users)),
		usersByEmail:  make(map[string]int64, len(seed.Users)),
		moviesByID:    make(map[int64]model.Movie, len(seed.Movies)),
		moviesOrdered: make([]int64, 0, len(seed.Movies)),

		ratingsByMovie:   make(map[int64]map[int64]int),
		showtimesByMovie: make(map[int64][]model.Showtime),
		nextShowtimeID:   1,
	}

	// Users
	for _, u := range seed.Users {
		email := strings.ToLower(strings.TrimSpace(u.Email))
		if email == "" {
			continue
		}
		if u.ID <= 0 {
			u.ID = s.nextUserID
			s.nextUserID++
		} else if u.ID >= s.nextUserID {
			s.nextUserID = u.ID + 1
		}
		u.Email = email
		s.usersByID[u.ID] = u
		s.usersByEmail[email] = u.ID
	}

	// Movies
	for _, m := range seed.Movies {
		if m.ID <= 0 {
			// Si alguna movie viene sin ID, la ignoramos para evitar inconsistencias
			continue
		}
		s.moviesByID[m.ID] = m
		s.moviesOrdered = append(s.moviesOrdered, m.ID)
	}

	return s, nil
}

// ---------- Users ----------

// CreateUser creates a user from RegisterRequest (simple, no hashing).
func (s *MemoryStore) CreateUser(req model.RegisterRequest) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return model.User{}, ErrAlreadyExists
	}

	if _, exists := s.usersByEmail[email]; exists {
		return model.User{}, ErrAlreadyExists
	}

	u := model.User{
		ID:        s.nextUserID,
		Name:      strings.TrimSpace(req.Name),
		Email:     email,
		Password:  strings.TrimSpace(req.Password),
		AvatarURL: strings.TrimSpace(req.AvatarURL),
	}

	s.nextUserID++

	s.usersByID[u.ID] = u
	s.usersByEmail[email] = u.ID

	return u, nil
}

func (s *MemoryStore) Authenticate(email, password string) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	email = strings.ToLower(strings.TrimSpace(email))
	id, ok := s.usersByEmail[email]
	if !ok {
		return model.User{}, ErrNotFound
	}

	u := s.usersByID[id]
	if u.Password != password {
		return model.User{}, ErrNotFound
	}

	return u, nil
}

// ---------- Movies ----------

func (s *MemoryStore) ListMovieViewsPage(page, pageSize int) ([]model.MovieView, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.moviesOrdered)
	if total == 0 {
		return []model.MovieView{}, 0
	}

	start := (page - 1) * pageSize
	if start >= total {
		return []model.MovieView{}, total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	out := make([]model.MovieView, 0, end-start)
	for _, id := range s.moviesOrdered[start:end] {
		m := s.moviesByID[id]

		avg := s.GetMovieAverageRating(id)

		out = append(out, model.MovieView{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
			ReleaseDate: m.ReleaseDate.Format(time.RFC3339),
			GenreTag:    m.GenreTag,
			CoverURL:    m.CoverURL,
			Rating:      avg,
		})
	}

	return out, total
}

func (s *MemoryStore) GetMovieViewByID(id int64) (model.MovieView, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	m, ok := s.moviesByID[id]
	if !ok {
		return model.MovieView{}, ErrNotFound
	}

	avg := s.GetMovieAverageRating(id)

	return model.MovieView{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		ReleaseDate: m.ReleaseDate.Format(time.RFC3339),
		GenreTag:    m.GenreTag,
		CoverURL:    m.CoverURL,
		Rating:      avg,
	}, nil
}

// SeedShowtimes generates deterministic showtimes for every seeded movie.
// This avoids inflating seed.json and keeps the dataset stable.
func (s *MemoryStore) SeedShowtimes() {
	s.mu.Lock()
	defer s.mu.Unlock()

	loc, err := time.LoadLocation("America/Guayaquil")
	if err != nil {
		// Fallback: Ecuador is UTC-5
		loc = time.FixedZone("ECT", -5*60*60)
	}

	// Fixed start date for deterministic output (Ecuador local time).
	baseDate := time.Date(2026, 2, 10, 0, 0, 0, 0, loc)

	for _, movieID := range s.moviesOrdered {
		s.showtimesByMovie[movieID] = s.generateShowtimesForMovieLocked(movieID, baseDate)
	}
}

func (s *MemoryStore) generateShowtimesForMovieLocked(movieID int64, baseDate time.Time) []model.Showtime {
	// Two days of showtimes per movie (simple, predictable).
	days := []time.Time{
		baseDate,
		baseDate.AddDate(0, 0, 1),
	}

	regularTimes := [][2]int{{15, 30}, {18, 0}, {20, 45}}
	vipTimes := [][2]int{{17, 0}, {21, 30}}

	out := make([]model.Showtime, 0, len(days)*(len(regularTimes)+len(vipTimes)))

	// Deterministic statuses based on movieID and slot index.
	statusFor := func(slot int) model.ShowtimeStatus {
		switch (int(movieID) + slot) % 3 {
		case 0:
			return model.ShowtimeAvailable
		case 1:
			return model.ShowtimeOver
		default:
			return model.ShowtimeCancelled
		}
	}

	slot := 0
	for _, d := range days {
		// Regular
		for _, hm := range regularTimes {
			start := time.Date(d.Year(), d.Month(), d.Day(), hm[0], hm[1], 0, 0, d.Location())
			out = append(out, model.Showtime{
				ID:        s.nextShowtimeID,
				MovieID:   movieID,
				StartAtEC: start,
				Status:    statusFor(slot),
				IsVIP:     false,
			})
			s.nextShowtimeID++
			slot++
		}
		// VIP
		for _, hm := range vipTimes {
			start := time.Date(d.Year(), d.Month(), d.Day(), hm[0], hm[1], 0, 0, d.Location())
			out = append(out, model.Showtime{
				ID:        s.nextShowtimeID,
				MovieID:   movieID,
				StartAtEC: start,
				Status:    statusFor(slot),
				IsVIP:     true,
			})
			s.nextShowtimeID++
			slot++
		}
	}

	return out
}

// GetMovieShowtimes returns all showtimes for a movie.
func (s *MemoryStore) GetMovieShowtimes(movieID int64) ([]model.Showtime, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.moviesByID[movieID]; !ok {
		return nil, ErrNotFound
	}

	st, ok := s.showtimesByMovie[movieID]
	if !ok {
		return []model.Showtime{}, nil
	}
	// Return a copy to avoid external mutation.
	out := make([]model.Showtime, len(st))
	copy(out, st)
	return out, nil
}
