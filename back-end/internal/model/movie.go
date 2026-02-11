package model

import "time"

// Movie represents a movie entity.
type Movie struct {
	ID          int64     `json:"id" gorm:"column:id;type:bigint;primaryKey;not null"`
	Name        string    `json:"name" gorm:"column:name;type:varchar(120);not null"`
	Description string    `json:"description" gorm:"column:description;type:varchar(1200);not null"`
	ReleaseDate time.Time `json:"release_date" gorm:"column:release_date;type:timestamptz;not null"`
	GenreTag    string    `json:"genre_tag" gorm:"column:genre_tag;type:varchar(48);not null"`
	CoverURL    string    `json:"cover_url" gorm:"column:cover_url;type:text;not null"`
}
