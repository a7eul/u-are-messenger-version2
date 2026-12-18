package auth

import (
	"encoding/json"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"uare-go/internal/user"
)

type Handler struct {
	repo     *Repository
	userRepo *user.Repository
}

func NewHandler(repo *Repository, userRepo *user.Repository) *Handler {
	return &Handler{repo: repo, userRepo: userRepo}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, ErrorResponse{Detail: detail})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, 400, "Неверный формат запроса")
        return
    }
    if req.Username == "" || req.Password == "" || req.FirstName == "" || req.Email == "" || req.BirthDate == "" {
        writeError(w, 400, "Заполните все обязательные поля")
        return
    }
    if len(req.Password) < 6 {
        writeError(w, 400, "Пароль должен содержать минимум 6 символов")
        return
    }
    if _, err := h.repo.FindByUsername(r.Context(), req.Username); err == nil {
        writeError(w, 400, "Username already exists")
        return
    }

    userID, err := h.repo.CreateCredentials(r.Context(), req.Username, req.Password, req.Email)
    if err != nil {
        log.Printf("CreateCredentials error: %v", err)
        writeError(w, 500, "Ошибка создания учётных данных")
        return
    }

    if err := h.userRepo.CreateProfile(r.Context(), userID, req.Username, req.FirstName, req.LastName, req.BirthDate); err != nil {
        log.Printf("CreateProfile error: %v (userID=%d, birthDate=%q)", err, userID, req.BirthDate)

        if derr := h.repo.DeleteUser(r.Context(), userID); derr != nil {
            log.Printf("rollback DeleteUser error: %v", derr)
        }
        writeError(w, 500, "Ошибка создания профиля: "+err.Error())
        return
    }

    writeJSON(w, 200, map[string]interface{}{
        "user_id":           userID,
        "username":          req.Username,
        "first_name":        req.FirstName,
        "last_name":         req.LastName,
        "email":             req.Email,
        "birth_date":        req.BirthDate,
        "avatar_url":        nil,
        "about":             nil,
		
        "is_email_verified": false,
    })
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "Неверный формат запроса")
		return
	}

	creds, err := h.repo.FindByUsername(r.Context(), req.Username)
	if err != nil {
		writeError(w, 400, "Неверный логин или пароль")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash), []byte(req.Password)); err != nil {
		writeError(w, 400, "Неверный логин или пароль")
		return
	}

	token, err := GenerateAccessToken(creds.UserID, creds.Username)
	if err != nil {
		writeError(w, 500, "Ошибка генерации токена")
		return
	}

	writeJSON(w, 200, TokenResponse{
		AccessToken: token,
		TokenType:   "bearer",
	})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
    var userID int
    switch v := r.Context().Value("user_id").(type) {
    case int:
        userID = v
    case int64:
        userID = int(v)
    case float64:
        userID = int(v)
    default:
        writeError(w, http.StatusUnauthorized, "Не удалось определить пользователя")
        return
    }

    log.Printf("[GetMe] userID from context: %d (type: %T)", userID, r.Context().Value("user_id"))

    creds, err := h.repo.FindByID(r.Context(), userID)
    if err != nil {
        log.Printf("[GetMe] FindByID error: %v", err)
        writeError(w, http.StatusNotFound, "Пользователь не найден")
        return
    }

    log.Printf("[GetMe] creds.UserID: %d, creds.Username: %s", creds.UserID, creds.Username)

    profile, err := h.userRepo.GetProfile(r.Context(), userID)
    if err != nil {
        log.Printf("[GetMe] GetProfile error: %v", err)
        writeError(w, http.StatusNotFound, "Профиль не найден")
        return
    }

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":           creds.UserID,
		"username":          creds.Username,
		"first_name":        profile.FirstName,
		"last_name":         profile.LastName,
		"email":             creds.Email,
		"birth_date": func() string {
            if profile.BirthDate != nil {
                return profile.BirthDate.Format("2006-01-02")
            }
            return ""
        }(),
		"avatar_url":        profile.AvatarURL,
		"about":             profile.About,
		"theme":             profile.Theme,
		"is_email_verified": creds.IsEmailVerified,
		"created_at":        creds.CreatedAt,
	})
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var userID int
	switch v := r.Context().Value("user_id").(type) {
	case int:
		userID = v
	case int64:
		userID = int(v)
	case float64:
		userID = int(v)
	default:
		writeError(w, http.StatusUnauthorized, "Не удалось определить пользователя")
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "Неверный формат запроса")
		return
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		writeError(w, 400, "Заполните оба поля")
		return
	}
	if len(req.NewPassword) < 6 {
		writeError(w, 400, "Новый пароль должен содержать минимум 6 символов")
		return
	}
	if req.CurrentPassword == req.NewPassword {
		writeError(w, 400, "Новый пароль не должен совпадать с текущим")
		return
	}

	creds, err := h.repo.FindByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Пользователь не найден")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		writeError(w, http.StatusUnauthorized, "Неверный текущий пароль")
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("bcrypt error: %v", err)
		writeError(w, 500, "Ошибка обработки пароля")
		return
	}

	if err := h.repo.UpdatePasswordHash(r.Context(), userID, string(newHash)); err != nil {
		log.Printf("UpdatePasswordHash error: %v", err)
		writeError(w, 500, "Ошибка сохранения пароля")
		return
	}

	log.Printf("Password changed for user_id=%d", userID)
	writeJSON(w, 200, map[string]string{"detail": "Пароль успешно изменён"})
}