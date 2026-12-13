package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"fmt"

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
	writeJSON(w, status, map[string]string{"detail": detail})
}

func (h *Handler) buildChatItem(ctx context.Context, c Chat, members []int, currentUserID int) ChatItem {
	item := ChatItem{
		ChatID:            c.ChatID,
		Type:              c.Type,
		ParticipantsCount: len(members),
		Title:             c.Title,
	}
	if c.Type == "private" {
		other := 0
		for _, id := range members {
			if id != currentUserID {
				other = id
				break
			}
		}
		if other != 0 {
			if p, err := h.userRepo.GetProfile(ctx, other); err == nil {
				item.OtherUserID = p.UserID
				item.OtherFirstName = p.FirstName
				item.OtherLastName = p.LastName
				item.OtherUsername = p.Username
				if item.Title == "" {
					item.Title = p.FirstName + " " + p.LastName
				}
			}
		}
	}
	return item
}

func (h *Handler) ListChats(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)
	chats, err := h.repo.ListUserChats(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "Ошибка получения чатов")
		return
	}
	items := []ChatItem{}
	for _, c := range chats {
		members, _ := h.repo.GetMembers(r.Context(), c.ChatID)
		items = append(items, h.buildChatItem(r.Context(), c, members, userID))
	}
	writeJSON(w, 200, items)
}

func (h *Handler) CreatePrivateChat(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	var req struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" {
		writeError(w, 400, "Неверный запрос")
		return
	}

	other, err := h.userRepo.FindByUsername(r.Context(), req.Username)
	if err != nil {
		writeError(w, 404, "Пользователь не найден")
		return
	}

	chatID, found, err := h.repo.FindPrivateChat(r.Context(), userID, other.UserID)
	if err != nil {
		writeError(w, 500, "Ошибка поиска чата")
		return
	}
	if !found {
		chatID, err = h.repo.CreatePrivateChat(r.Context(), userID, other.UserID)
		if err != nil {
			writeError(w, 500, "Ошибка создания чата")
			return
		}
	}

	writeJSON(w, 200, ChatItem{
		ChatID:            chatID,
		Title:             other.FirstName + " " + other.LastName,
		Type:              "private",
		ParticipantsCount: 2,
		OtherUserID:       other.UserID,
		OtherFirstName:    other.FirstName,
		OtherLastName:     other.LastName,
		OtherUsername:     other.Username,
	})
}

// GetParticipants — GET /chats/{id}/participants
func (h *Handler) GetParticipants(w http.ResponseWriter, r *http.Request) {
	chatID, ok := chatIDFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	memberIDs, err := h.repo.GetMembers(r.Context(), chatID)
	if err != nil {
		writeError(w, 500, "Ошибка получения участников")
		return
	}

	type Participant struct {
		UserID    int    `json:"user_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Username  string `json:"username"`
		BirthDate string `json:"birth_date"`
		About     string `json:"about"`
		AvatarURL string `json:"avatar_url"`
	}

	list := []Participant{}
	for _, id := range memberIDs {
		p, err := h.userRepo.GetProfile(r.Context(), id)
		if err != nil {
			continue
		}
		list = append(list, Participant{
			UserID:    p.UserID,
			FirstName: p.FirstName,
			LastName:  p.LastName,
			Username:  p.Username,
			BirthDate: p.BirthDate.Format("2006-01-02"),
			About:     p.About,
			AvatarURL: p.AvatarURL,
		})
	}
	writeJSON(w, 200, list)
}

func chatIDFromPath(path string) (int, bool) {
	trimmed := strings.TrimPrefix(path, "/chats/")
	trimmed = strings.TrimSuffix(trimmed, "/participants")
	trimmed = strings.TrimSuffix(trimmed, "/messages")
	var id int
	if _, err := fmt.Sscanf(trimmed, "%d", &id); err != nil {
		return 0, false
	}
	return id, true
}