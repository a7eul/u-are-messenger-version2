package auth

import "time"

type User struct {
    UserID          int       `json:"user_id"`
    Username        string    `json:"username"`
    PasswordHash    string    `json:"-"`
    FirstName       string    `json:"first_name"`
    LastName        string    `json:"last_name"`
    Email           string    `json:"email"`
    BirthDate       time.Time `json:"birth_date"`
    AvatarURL       string    `json:"avatar_url"`
    About           string    `json:"about"`
    IsEmailVerified bool      `json:"is_email_verified"`
    CreatedAt       time.Time `json:"created_at"`
}

type RegisterRequest struct {
    Username  string `json:"username"`
    Password  string `json:"password"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Email     string `json:"email"`
    BirthDate string `json:"birth_date"`
}

type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type TokenResponse struct {
    AccessToken string `json:"access_token"`
    TokenType   string `json:"token_type"`
}

type ErrorResponse struct {
    Detail string `json:"detail"`
}