package message

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"uare-go/internal/chat"
	"uare-go/internal/user"
	"uare-go/internal/ws"
)

type Handler struct {
	repo     *Repository
	userRepo *user.Repository
	chatRepo *chat.Repository
	hub      *ws.Hub
}

func NewHandler(repo *Repository, userRepo *user.Repository, chatRepo *chat.Repository, hub *ws.Hub) *Handler {
	return &Handler{repo: repo, userRepo: userRepo, chatRepo: chatRepo, hub: hub}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}

func (h *Handler) fillSenderAndReply(ctx context.Context, msg *Message) {
	if p, err := h.userRepo.GetProfile(ctx, msg.SenderID); err == nil {
		msg.SenderName = strings.TrimSpace(p.FirstName + " " + p.LastName)
	}
	if msg.ReplyToID != nil && *msg.ReplyToID != 0 {
		if orig, err := h.repo.GetMessageByID(ctx, *msg.ReplyToID); err == nil {
			origName := ""
			if p, err := h.userRepo.GetProfile(ctx, orig.SenderID); err == nil {
				origName = p.FirstName + " " + p.LastName
			}
			msg.ReplyTo = &ReplyInfo{
				SenderName: origName,
				Content:    orig.Content,
			}
		}
	}
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/chats/")
	path = strings.TrimSuffix(path, "/messages")
	chatID, err := strconv.Atoi(path)
	if err != nil {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 50
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	messages, err := h.repo.GetMessages(r.Context(), chatID, limit, offset)
	if err != nil {
		writeError(w, 500, "Ошибка получения сообщений")
		return
	}

	for i := range messages {
		h.fillSenderAndReply(r.Context(), &messages[i])
	}

	writeJSON(w, 200, messages)
}

func (h *Handler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	path := strings.TrimPrefix(r.URL.Path, "/chats/")
	path = strings.TrimSuffix(path, "/messages")
	chatID, err := strconv.Atoi(path)
	if err != nil {
		writeError(w, 400, "Неверный chat_id")
		return
	}

	var req struct {
		Content   string `json:"content"`
		ReplyToID *int   `json:"reply_to_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Content == "" {
		writeError(w, 400, "Неверный запрос")
		return
	}

	msg, err := h.repo.CreateMessage(r.Context(), chatID, userID, req.Content, req.ReplyToID)
	if err != nil {
		writeError(w, 500, "Ошибка отправки сообщения")
		return
	}

	h.fillSenderAndReply(r.Context(), msg)
	log.Printf("Message created: id=%d sender=%s reply_to=%v", msg.MessageID, msg.SenderName, msg.ReplyToID)

	writeJSON(w, 201, msg)

	if h.hub != nil {
		memberIDs, _ := h.chatRepo.GetMembers(r.Context(), chatID)
		h.hub.Broadcast(memberIDs, map[string]interface{}{
			"type":    "new_message",
			"chat_id": chatID,
			"message": msg,
		})
	}
}