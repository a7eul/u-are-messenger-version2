package user

import "time"

type Profile struct {
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	BirthDate time.Time `json:"birth_date"`
	AvatarURL string    `json:"avatar_url"`
	About     string    `json:"about"`
	LastSeen  time.Time `json:"last_seen"`
}