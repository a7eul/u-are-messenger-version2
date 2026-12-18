package message

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"uare-go/internal/chat"
	"uare-go/internal/file"
	"uare-go/internal/user"
	"uare-go/internal/ws"
)


type Handler struct {
	repo     *Repository
	userRepo *user.Repository
	chatRepo *chat.Repository
	fileRepo *file.Repository
	hub      *ws.Hub
}

func NewHandler(repo *Repository, userRepo *user.Repository, chatRepo *chat.Repository, fileRepo *file.Repository, hub *ws.Hub) *Handler {
	return &Handler{repo: repo, userRepo: userRepo, chatRepo: chatRepo, fileRepo: fileRepo, hub: hub}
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
		msg.SenderAvatarURL = p.AvatarURL
	}
	if msg.ReplyToID != nil && *msg.ReplyToID != 0 {
		if orig, err := h.repo.GetMessageByID(ctx, *msg.ReplyToID); err == nil {
			origName := ""
			origAvatar := ""
			if p, err := h.userRepo.GetProfile(ctx, orig.SenderID); err == nil {
				origName = strings.TrimSpace(p.FirstName + " " + p.LastName)
				origAvatar = p.AvatarURL
			}
			msg.ReplyTo = &ReplyInfo{
				SenderName:   origName,
				SenderAvatar: origAvatar,
				Content:      orig.Content,
			}
		}
	}
}

func (h *Handler) fillFile(ctx context.Context, msg *Message) {
	fileIDs, err := h.repo.GetFileIDsByMessage(ctx, msg.MessageID)
	if err != nil || len(fileIDs) == 0 {
		return
	}
	f, err := h.fileRepo.GetByID(ctx, fileIDs[0])
	if err != nil {
		return
	}
	msg.FileID = &f.FileID
	msg.FileURL = f.FileURL
	msg.FileName = f.FileName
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
		h.fillFile(r.Context(), &messages[i])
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
		FileID    *int   `json:"file_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Content == "" && req.FileID == nil) {
		writeError(w, 400, "Неверный запрос")
		return
	}

	log.Printf("[CreateMessage] req.FileID=%v req.Content=%q", req.FileID, req.Content)
	msg, err := h.repo.CreateMessage(r.Context(), chatID, userID, req.Content, req.ReplyToID)
	if err != nil {
		writeError(w, 500, "Ошибка отправки сообщения")
		return
	}

	if req.FileID != nil {
		if err := h.repo.LinkFile(r.Context(), msg.MessageID, *req.FileID); err != nil {
			log.Printf("LinkFile error: %v", err)
		} else {
			if f, err := h.fileRepo.GetByID(r.Context(), *req.FileID); err == nil {
				msg.FileID = req.FileID
				msg.FileURL = f.FileURL
				msg.FileName = f.FileName
			}
		}
	}

	h.fillSenderAndReply(r.Context(), msg)
	log.Printf("Message created: id=%d sender=%s file_id=%v", msg.MessageID, msg.SenderName, msg.FileID)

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

func (h *Handler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	path := strings.TrimPrefix(r.URL.Path, "/messages/")
	var messageID int
	if _, err := fmt.Sscanf(path, "%d", &messageID); err != nil {
		writeError(w, 400, "Неверный message_id")
		return
	}

	var chatID int
	if msg, err := h.repo.GetMessageByID(r.Context(), messageID); err == nil {
		chatID = msg.ChatID
		if msg.SenderID != userID {
			writeError(w, 403, "Можно удалять только свои сообщения")
			return
		}
	} else {
		writeError(w, 404, "Сообщение не найдено")
		return
	}

	if err := h.repo.DeleteMessage(r.Context(), messageID, userID); err != nil {
		writeError(w, 500, "Ошибка удаления сообщения")
		return
	}

	log.Printf("Message deleted: id=%d chat=%d by=%d", messageID, chatID, userID)
	writeJSON(w, 200, map[string]string{"detail": "Сообщение удалено"})

	if h.hub != nil {
		memberIDs, _ := h.chatRepo.GetMembers(r.Context(), chatID)
		h.hub.Broadcast(memberIDs, map[string]interface{}{
			"type":       "message_deleted",
			"chat_id":    chatID,
			"message_id": messageID,
		})
	}
}

func (h *Handler) UpdateMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	path := strings.TrimPrefix(r.URL.Path, "/messages/")
	var messageID int
	if _, err := fmt.Sscanf(path, "%d", &messageID); err != nil {
		writeError(w, 400, "Неверный message_id")
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Content == "" {
		writeError(w, 400, "Неверный запрос")
		return
	}

	var chatID int
	if msg, err := h.repo.GetMessageByID(r.Context(), messageID); err == nil {
		chatID = msg.ChatID
		if msg.SenderID != userID {
			writeError(w, 403, "Можно редактировать только свои сообщения")
			return
		}
	} else {
		writeError(w, 404, "Сообщение не найдено")
		return
	}

	if err := h.repo.UpdateMessage(r.Context(), messageID, userID, req.Content); err != nil {
		writeError(w, 500, "Ошибка редактирования")
		return
	}

	log.Printf("Message updated: id=%d chat=%d by=%d", messageID, chatID, userID)
	writeJSON(w, 200, map[string]string{"detail": "Сообщение обновлено"})

	if h.hub != nil {
		memberIDs, _ := h.chatRepo.GetMembers(r.Context(), chatID)
		h.hub.Broadcast(memberIDs, map[string]interface{}{
			"type":       "message_updated",
			"chat_id":    chatID,
			"message_id": messageID,
			"content":    req.Content,
		})
	}
}