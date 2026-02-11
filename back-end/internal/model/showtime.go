package model

import "time"

// Showtime represents a single schedule item for a movie.
type Showtime struct {
	ID        int64          `json:"id" gorm:"column:id;type:bigint;primaryKey;not null"`
	MovieID   int64          `json:"movie_id" gorm:"column:movie_id;type:bigint;index;not null"`
	StartAtEC time.Time      `json:"start_at_ec" gorm:"column:start_at_ec;type:timestamptz;not null"`
	Status    ShowtimeStatus `json:"status" gorm:"column:status;type:varchar(16);not null"` // available|over|cancelled
	IsVIP     bool           `json:"is_vip" gorm:"column:is_vip;type:boolean;not null;default:false"`
}
