package user

import "time"

type Profile struct {
	UserID    int       `json:"user_id" db:"user_id"`
	Username  string    `json:"username" db:"username"`
	FirstName string    `json:"first_name" db:"first_name"`
	LastName  string    `json:"last_name" db:"last_name"`
	BirthDate *time.Time `json:"birth_date" db:"birth_date"`
	AvatarURL string    `json:"avatar_url" db:"avatar_url"`
	About     string    `json:"about" db:"about"`
	Theme     string    `json:"theme" db:"theme"`
	LastSeen  time.Time `json:"last_seen" db:"last_seen"`
}