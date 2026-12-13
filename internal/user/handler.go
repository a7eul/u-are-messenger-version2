package user

import (
	"encoding/json"
	"net/http"
	"strings"
	"fmt"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}

func (h *Handler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		writeError(w, 400, "Параметр query обязателен")
		return
	}

	users, err := h.repo.SearchUsers(r.Context(), query)
	if err != nil {
		writeError(w, 500, "Ошибка поиска")
		return
	}

	writeJSON(w, 200, users)
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	if path == "" {
		writeError(w, 400, "ID пользователя обязателен")
		return
	}

	var userID int
	if _, err := fmt.Sscanf(path, "%d", &userID); err != nil {
		writeError(w, 400, "Неверный ID")
		return
	}

	profile, err := h.repo.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, 404, "Пользователь не найден")
		return
	}

	writeJSON(w, 200, profile)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		About     string `json:"about"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "Неверный формат запроса")
		return
	}

	if err := h.repo.UpdateProfile(r.Context(), userID, req.FirstName, req.LastName, req.About); err != nil {
		writeError(w, 500, "Ошибка обновления профиля")
		return
	}

	writeJSON(w, 200, map[string]string{"detail": "Профиль обновлён"})
}