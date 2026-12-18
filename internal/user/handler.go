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
	var currentID int
	switch v := r.Context().Value("user_id").(type) {
	case int:
		currentID = v
	case int64:
		currentID = int(v)
	case float64:
		currentID = int(v)
	default:
		writeError(w, http.StatusUnauthorized, "Не удалось определить пользователя")
		return
	}

	q := r.URL.Query()
	query := q.Get("q")
	if query == "" {
		query = q.Get("query")
	}
	if query == "" {
		query = q.Get("search")
	}
	if query == "" {
		writeJSON(w, http.StatusOK, []Profile{})
		return
	}

	users, err := h.repo.SearchUsers(r.Context(), query, currentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка поиска: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, users)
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
	userID, err := currentUserID(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	var firstName, lastName, about, theme *string
	var birthDate *time.Time

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeError(w, 400, "Неверный multipart-запрос")
			return
		}
		if r.Form.Has("first_name") { v := r.FormValue("first_name"); firstName = &v }
		if r.Form.Has("last_name")  { v := r.FormValue("last_name");  lastName  = &v }
		if r.Form.Has("about")      { v := r.FormValue("about");      about     = &v }
		if r.Form.Has("theme")      { v := r.FormValue("theme");      theme     = &v }
		if r.Form.Has("birth_date") {
			if t, err := time.Parse("2006-01-02", r.FormValue("birth_date")); err == nil {
				birthDate = &t
			}
		}

		file, header, err := r.FormFile("avatar")
		if err == nil && file != nil {
			defer file.Close()
			if !strings.HasPrefix(header.Header.Get("Content-Type"), "image/") {
				writeError(w, 400, "Файл не является изображением")
				return
			}
			ext := filepath.Ext(header.Filename)
			if ext == "" { ext = ".jpg" }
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
			if host == "" { host = "localhost:8000" }
			avatarURL := fmt.Sprintf("http://%s/uploads/%s", host, filename)
			if err := h.repo.UpdateAvatar(r.Context(), userID, avatarURL); err != nil {
				writeError(w, 500, "Ошибка обновления аватара")
				return
			}
		}
	} else {
		var req struct {
			FirstName *string `json:"first_name"`
			LastName  *string `json:"last_name"`
			About     *string `json:"about"`
			BirthDate *string `json:"birth_date"`
			Theme     *string `json:"theme"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, "Неверный запрос")
			return
		}
		firstName, lastName, about, theme = req.FirstName, req.LastName, req.About, req.Theme
		if req.BirthDate != nil && *req.BirthDate != "" {
			if t, err := time.Parse("2006-01-02", *req.BirthDate); err == nil {
				birthDate = &t
			}
		}
	}

	if err := h.repo.UpdateProfile(r.Context(), userID,
		firstName, lastName, about, theme, birthDate); err != nil {
		writeError(w, 500, "Ошибка обновления профиля: "+err.Error())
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
	userID, err := currentUserID(r)
	if err != nil {
	    writeError(w, http.StatusUnauthorized, err.Error())
	    return
	}
	profile, err := h.repo.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "Ошибка получения профиля")
		return
	}
	writeJSON(w, 200, profile)
}

func currentUserID(r *http.Request) (int, error) {
	switch v := r.Context().Value("user_id").(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case uint:
		return int(v), nil
	case float64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("нет user_id в контексте")
	}
}