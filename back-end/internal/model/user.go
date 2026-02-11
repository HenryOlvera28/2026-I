package model

// User represents a dummy user entity.
// Password is stored in plain text ONLY for the purpose of this challenge.
type User struct {
	ID        int64  `json:"id" gorm:"column:id;type:bigint;primaryKey;not null"`
	Name      string `json:"name" gorm:"column:name;type:varchar(80);not null"`
	Email     string `json:"email" gorm:"column:email;type:varchar(160);uniqueIndex;not null"`
	Password  string `json:"password" gorm:"column:password;type:varchar(160);not null"`
	AvatarURL string `json:"avatar_url,omitempty" gorm:"column:avatar_url;type:text"`
}
