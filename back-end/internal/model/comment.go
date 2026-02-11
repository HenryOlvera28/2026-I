package model

import "time"

// Comment represents a user comment on a movie.
type Comment struct {
	ID          int64     `json:"id" gorm:"column:id;type:bigint;primaryKey;not null"`
	MovieID     int64     `json:"movie_id" gorm:"column:movie_id;type:bigint;index;not null"`
	UserID      int64     `json:"user_id" gorm:"column:user_id;type:bigint;index;not null"`
	Text        string    `json:"text" gorm:"column:text;type:varchar(1200);not null"`
	PublishedAt time.Time `json:"published_at" gorm:"column:published_at;type:timestamptz;not null"`
}
