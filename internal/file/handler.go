package file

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

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "Только POST")
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		fmt.Printf("[upload] ParseMultipartForm error: %v\n", err)
		writeError(w, 400, "multipart не разобран")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		fmt.Printf("[upload] FormFile error: %v\n", err)
		writeError(w, 400, "поле file не найдено")
		return
	}
	defer file.Close()

	fmt.Printf("[upload] got file: name=%s size=%d mime=%s\n", header.Filename, header.Size, header.Header.Get("Content-Type"))

	ext := filepath.Ext(header.Filename)
	storedName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join("./uploads/files", storedName)

	if err := os.MkdirAll("./uploads/files", 0755); err != nil {
		writeError(w, 500, "mkdir error")
		return
	}

	out, err := os.Create(dst)
	if err != nil {
		writeError(w, 500, "create error")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		writeError(w, 500, "copy error")
		return
	}

	host := r.Host
	if host == "" {
		host = "localhost:8000"
	}
	fileURL := fmt.Sprintf("http://%s/uploads/files/%s", host, storedName)

	f, err := h.repo.Save(r.Context(), fileURL, header.Filename, header.Size, header.Header.Get("Content-Type"))
	if err != nil {
		fmt.Printf("[upload] Save DB error: %v\n", err)
		writeError(w, 500, "db save error")
		return
	}

	fmt.Printf("[upload] OK file_id=%d url=%s\n", f.FileID, f.FileURL)
	writeJSON(w, 201, f)
}

func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/files/")
	var id int
	if _, err := fmt.Sscanf(path, "%d", &id); err != nil {
		writeError(w, 400, "не числовой id")
		return
	}
	f, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, 404, "файл не найден")
		return
	}
	http.Redirect(w, r, f.FileURL, http.StatusFound)
}


