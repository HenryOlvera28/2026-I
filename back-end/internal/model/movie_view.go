package model

type MovieView struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ReleaseDate string `json:"release_date"`
	GenreTag    string `json:"genre_tag"`
	CoverURL    string `json:"cover_url"`
	Rating      int64  `json:"rating"`
}
