package middleware

import (
    "context"
    "net/http"
    "strings"

    "uare-go/internal/auth"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        header := r.Header.Get("Authorization")
        if header == "" {
            http.Error(w, `{"detail":"Требуется авторизация"}`, 401)
            return
        }

        tokenString := strings.TrimPrefix(header, "Bearer ")
        claims, err := auth.ValidateToken(tokenString)
        if err != nil {
            http.Error(w, `{"detail":"Невалидный токен"}`, 401)
            return
        }

        ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
        ctx = context.WithValue(ctx, "username", claims.Username)
        next(w, r.WithContext(ctx))
    }
}