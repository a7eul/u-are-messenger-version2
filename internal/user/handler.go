package user

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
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

	var firstName, lastName, about, birthDateStr, theme string

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeError(w, 400, "Неверный multipart-запрос")
			return
		}
		firstName = r.FormValue("first_name")
		lastName = r.FormValue("last_name")
		about = r.FormValue("about")
		birthDateStr = r.FormValue("birth_date")
		theme = r.FormValue("theme")

		file, header, err := r.FormFile("avatar")
		if err == nil && file != nil {
			defer file.Close()
			if !strings.HasPrefix(header.Header.Get("Content-Type"), "image/") {
				writeError(w, 400, "Файл не является изображением")
				return
			}
			ext := filepath.Ext(header.Filename)
			if ext == "" {
				ext = ".jpg"
			}
			filename := fmt.Sprintf("%d_%d%s", userID, time.Now().UnixNano(), ext)
			dst := filepath.Join("./uploads", filename)

			if err := os.MkdirAll("./uploads", 0755); err != nil {
				writeError(w, 500, "Ошибка создания папки")
				return
			}
			out, err := os.Create(dst)
			if err != nil {
				writeError(w, 500, "Ошибка сохранения файла")
				return
			}
			defer out.Close()
			if _, err := io.Copy(out, file); err != nil {
				writeError(w, 500, "Ошибка записи файла")
				return
			}

			host := r.Host
			if host == "" {
				host = "localhost:8000"
			}
			avatarURL := fmt.Sprintf("http://%s/uploads/%s", host, filename)
			if err := h.repo.UpdateAvatar(r.Context(), userID, avatarURL); err != nil {
				writeError(w, 500, "Ошибка обновления аватара")
				return
			}
		}
	} else {
		var req struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			About     string `json:"about"`
			BirthDate string `json:"birth_date"`
			Theme     string `json:"theme"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, "Неверный запрос")
			return
		}
		firstName = req.FirstName
		lastName = req.LastName
		about = req.About
		birthDateStr = req.BirthDate
		theme = req.Theme
	}

	var birthDate *time.Time
	if birthDateStr != "" {
		t, err := time.Parse("2006-01-02", birthDateStr)
		if err != nil {
			writeError(w, 400, "Неверный формат даты")
			return
		}
		birthDate = &t
	}

	if err := h.repo.UpdateProfile(r.Context(), userID, firstName, lastName, about, birthDate, theme); err != nil {
		writeError(w, 500, "Ошибка обновления профиля")
		return
	}

	profile, err := h.repo.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "Ошибка получения профиля")
		return
	}
	writeJSON(w, 200, profile)
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)
	profile, err := h.repo.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "Ошибка получения профиля")
		return
	}
	writeJSON(w, 200, profile)
}