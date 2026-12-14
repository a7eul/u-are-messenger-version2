package message

import "time"

type Message struct {
	MessageID       int        `json:"message_id"`
	ChatID          int        `json:"chat_id"`
	SenderID        int        `json:"sender_id"`
	SenderName      string     `json:"sender_name"`
	SenderAvatarURL string     `json:"sender_avatar_url"`
	ReplyToID       *int       `json:"reply_to_id,omitempty"`
	ReplyTo         *ReplyInfo `json:"reply_to,omitempty"`
	Content         string     `json:"content"`
	FileID          *int       `json:"file_id,omitempty"`
	FileURL         string     `json:"file_url,omitempty"`
	FileName        string     `json:"file_name,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	IsDeleted       bool       `json:"is_deleted"`
}

type ReplyInfo struct {
	SenderName   string `json:"sender_name"`
	SenderAvatar string `json:"sender_avatar"`
	Content      string `json:"content"`
}