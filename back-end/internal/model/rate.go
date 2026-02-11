package model

import "time"

// Rate represents a user rating for a movie.
type Rate struct {
	UserID  int64     `json:"user_id" gorm:"column:user_id;type:bigint;index;not null"`
	MovieID int64     `json:"movie_id" gorm:"column:movie_id;type:bigint;index;not null"`
	Value   int       `json:"value" gorm:"column:value;type:int;not null"` // 1..5
	RatedAt time.Time `json:"rated_at" gorm:"column:rated_at;type:timestamptz;not null"`
}
