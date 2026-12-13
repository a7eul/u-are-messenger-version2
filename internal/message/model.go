package message

import "time"

type ReplyInfo struct {
	SenderName string `json:"sender_name"`
	Content    string `json:"content"`
}

type Message struct {
	MessageID  int        `json:"message_id"`
	ChatID     int        `json:"chat_id"`
	SenderID   int        `json:"sender_id"`
	SenderName string     `json:"sender_name"`
	ReplyToID  *int       `json:"reply_to_id,omitempty"`
	ReplyTo    *ReplyInfo `json:"reply_to,omitempty"`
	Content    string     `json:"content"`
	CreatedAt  time.Time  `json:"created_at"`
	IsDeleted  bool       `json:"is_deleted"`
}