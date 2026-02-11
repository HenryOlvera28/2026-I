package model

// MovieShowtimesResponse is the response for movie showtimes grouped by date.
// Time values are formatted as "HH:MM" strings.
type MovieShowtimesResponse struct {
	MovieID   int64              `json:"movie_id"`
	Showtimes []MovieShowtimeDay `json:"showtimes"`
}

type MovieShowtimeDay struct {
	Date    string              `json:"date"` // "YYYY-MM-DD" (Ecuador local date)
	Regular []MovieShowtimeItem `json:"regular"`
	VIP     []MovieShowtimeItem `json:"vip"`
}

type MovieShowtimeItem struct {
	Time   string         `json:"time"` // "HH:MM"
	Status ShowtimeStatus `json:"type"` // available|over|cancelled  (lo dejé como "type" para que calce con tu README)
}
