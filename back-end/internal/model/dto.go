package model

type RegisterRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	UserID    int64  `json:"user_id"`
	UserName  string `json:"user_name"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type AddCommentRequest struct {
	UserID int64  `json:"user_id"`
	Text   string `json:"text"`
}

type RateMovieRequest struct {
	UserID int64 `json:"user_id"`
	Value  int   `json:"value"` // 1..5
}
