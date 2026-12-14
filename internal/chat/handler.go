package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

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
		AvatarURL:         c.AvatarURL,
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
				item.OtherAvatarURL = p.AvatarURL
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

	otherAvatar := ""
	if p, err := h.userRepo.GetProfile(r.Context(), other.UserID); err == nil {
		otherAvatar = p.AvatarURL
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
		OtherAvatarURL:    otherAvatar,
	})
}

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

func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		writeError(w, 400, "Неверный multipart-запрос")
		return
	}

	title := r.FormValue("title")
	if title == "" {
		writeError(w, 400, "Название группы обязательно")
		return
	}

	userIDStrs := r.Form["user_ids"]
	memberIDs := []int{userID}
	for _, s := range userIDStrs {
		var id int
		if _, err := fmt.Sscanf(s, "%d", &id); err == nil {
			if id != userID {
				memberIDs = append(memberIDs, id)
			}
		}
	}

	if len(memberIDs) < 2 {
		writeError(w, 400, "Добавьте хотя бы одного участника")
		return
	}

	chatID, err := h.repo.CreateGroup(r.Context(), userID, title, memberIDs)
	if err != nil {
		writeError(w, 500, "Ошибка создания группы")
		return
	}

	avatarURL := ""
	avatarFile, header, err := r.FormFile("avatar")
	if err == nil {
		defer avatarFile.Close()
		ext := ".jpg"
		if e := filepath.Ext(header.Filename); e != "" {
			ext = e
		}
		filename := fmt.Sprintf("group_%d_%d%s", chatID, time.Now().UnixNano(), ext)
		dst := filepath.Join("./uploads", filename)
		if out, cerr := os.Create(dst); cerr == nil {
			defer out.Close()
			if _, cerr := io.Copy(out, avatarFile); cerr == nil {
				host := r.Host
				if host == "" {
					host = "localhost:8000"
				}
				avatarURL = fmt.Sprintf("http://%s/uploads/%s", host, filename)
				h.repo.UpdateAvatar(r.Context(), chatID, avatarURL)
			}
		}
	}

	members, _ := h.repo.GetMembers(r.Context(), chatID)
	item := h.buildChatItem(r.Context(), Chat{ChatID: chatID, Type: "group", Title: title, AvatarURL: avatarURL}, members, userID)
	writeJSON(w, 201, item)
}

func (h *Handler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	chatID, ok := chatIDFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	isMember, err := h.repo.IsMember(r.Context(), chatID, userID)
	if err != nil || !isMember {
		writeError(w, 403, "Вы не участник группы")
		return
	}

	creatorID, err := h.repo.GetCreator(r.Context(), chatID)
	if err != nil || creatorID != userID {
		writeError(w, 403, "Только создатель может редактировать группу")
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		writeError(w, 400, "Неверный multipart-запрос")
		return
	}

	title := r.FormValue("title")
	avatarURL := ""

	avatarFile, header, err := r.FormFile("avatar")
	if err == nil {
		defer avatarFile.Close()
		ext := ".jpg"
		if e := filepath.Ext(header.Filename); e != "" {
			ext = e
		}
		filename := fmt.Sprintf("group_%d_%d%s", chatID, time.Now().UnixNano(), ext)
		dst := filepath.Join("./uploads", filename)
		if out, cerr := os.Create(dst); cerr == nil {
			defer out.Close()
			if _, cerr := io.Copy(out, avatarFile); cerr == nil {
				host := r.Host
				if host == "" {
					host = "localhost:8000"
				}
				avatarURL = fmt.Sprintf("http://%s/uploads/%s", host, filename)
			}
		}
	}

	if err := h.repo.UpdateGroup(r.Context(), chatID, title, avatarURL); err != nil {
		writeError(w, 500, "Ошибка обновления группы")
		return
	}

	members, _ := h.repo.GetMembers(r.Context(), chatID)
	var chat Chat
	chat.ChatID = chatID
	chat.Type = "group"
	chat.Title = title
	chat.AvatarURL = avatarURL
	item := h.buildChatItem(r.Context(), chat, members, userID)
	writeJSON(w, 200, item)
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	chatID, ok := chatIDFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	isMember, err := h.repo.IsMember(r.Context(), chatID, userID)
	if err != nil || !isMember {
		writeError(w, 403, "Вы не участник группы")
		return
	}

	var req struct {
		UserID int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 {
		writeError(w, 400, "Неверный запрос")
		return
	}

	if err := h.repo.AddMember(r.Context(), chatID, req.UserID); err != nil {
		writeError(w, 500, "Ошибка добавления участника")
		return
	}

	members, _ := h.repo.GetMembers(r.Context(), chatID)
	var chat Chat
	chat.ChatID = chatID
	chat.Type = "group"
	item := h.buildChatItem(r.Context(), chat, members, userID)
	writeJSON(w, 200, item)
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	chatID, ok := chatIDFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	isMember, err := h.repo.IsMember(r.Context(), chatID, userID)
	if err != nil || !isMember {
		writeError(w, 403, "Вы не участник группы")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/chats/")
	path = strings.TrimSuffix(path, "/members")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, 400, "Неверный user_id")
		return
	}

	var targetUserID int
	if _, err := fmt.Sscanf(parts[1], "%d", &targetUserID); err != nil {
		writeError(w, 400, "Неверный user_id")
		return
	}

	creatorID, _ := h.repo.GetCreator(r.Context(), chatID)
	if creatorID != userID && targetUserID != userID {
		writeError(w, 403, "Только создатель может удалять участников")
		return
	}

	if err := h.repo.RemoveMember(r.Context(), chatID, targetUserID); err != nil {
		writeError(w, 500, "Ошибка удаления участника")
		return
	}

	count, _ := h.repo.GetMemberCount(r.Context(), chatID)
	if count == 0 {
		h.repo.DeleteChat(r.Context(), chatID)
		writeJSON(w, 200, map[string]string{"detail": "Группа удалена"})
		return
	}

	members, _ := h.repo.GetMembers(r.Context(), chatID)
	var chat Chat
	chat.ChatID = chatID
	chat.Type = "group"
	item := h.buildChatItem(r.Context(), chat, members, userID)
	writeJSON(w, 200, item)
}

func (h *Handler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	chatID, ok := chatIDFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	isMember, err := h.repo.IsMember(r.Context(), chatID, userID)
	if err != nil || !isMember {
		writeError(w, 404, "Чат не найден")
		return
	}

	if err := h.repo.RemoveMember(r.Context(), chatID, userID); err != nil {
		writeError(w, 500, "Ошибка удаления чата")
		return
	}

	count, _ := h.repo.GetMemberCount(r.Context(), chatID)
	if count == 0 {
		h.repo.DeleteChat(r.Context(), chatID)
	}

	writeJSON(w, 200, map[string]string{"detail": "Чат удалён"})
}