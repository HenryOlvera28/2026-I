package model

// Favorite represents a movie favorited by a user.
type Favorite struct {
	UserID  int64 `json:"user_id" gorm:"column:user_id;type:bigint;index;not null"`
	MovieID int64 `json:"movie_id" gorm:"column:movie_id;type:bigint;index;not null"`
}
