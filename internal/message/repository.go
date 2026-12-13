package message

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateMessage(ctx context.Context, chatID, senderID int, content string, replyToID *int) (*Message, error) {
	var msg Message
	var scannedReplyTo *int
	err := r.db.QueryRow(ctx,
		`INSERT INTO messages (chat_id, sender_id, content, reply_to_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING message_id, chat_id, sender_id, reply_to_id, content, created_at, is_deleted`,
		chatID, senderID, content, replyToID).
		Scan(&msg.MessageID, &msg.ChatID, &msg.SenderID, &scannedReplyTo, &msg.Content, &msg.CreatedAt, &msg.IsDeleted)
	if err != nil {
		return nil, err
	}
	msg.ReplyToID = scannedReplyTo
	return &msg, nil
}

func (r *Repository) GetMessages(ctx context.Context, chatID int, limit, offset int) ([]Message, error) {
	rows, err := r.db.Query(ctx,
		`SELECT message_id, chat_id, sender_id, COALESCE(reply_to_id, 0), content, created_at, is_deleted
		 FROM messages
		 WHERE chat_id = $1 AND is_deleted = false
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		chatID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		var replyToID int
		if err := rows.Scan(&msg.MessageID, &msg.ChatID, &msg.SenderID, &replyToID, &msg.Content, &msg.CreatedAt, &msg.IsDeleted); err != nil {
			return nil, err
		}
		if replyToID != 0 {
			msg.ReplyToID = &replyToID
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

func (r *Repository) GetSenderName(ctx context.Context, userID int) (string, error) {
	var name string
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(first_name || ' ' || last_name, username) FROM user_db.profiles WHERE user_id = $1`,
		userID).Scan(&name)
	return name, err
}

func (r *Repository) GetMessageByID(ctx context.Context, messageID int) (*Message, error) {
	var msg Message
	var replyToID *int
	err := r.db.QueryRow(ctx,
		`SELECT message_id, chat_id, sender_id, reply_to_id, content, created_at, is_deleted
		 FROM messages WHERE message_id = $1`, messageID).
		Scan(&msg.MessageID, &msg.ChatID, &msg.SenderID, &replyToID, &msg.Content, &msg.CreatedAt, &msg.IsDeleted)
	if err != nil {
		return nil, err
	}
	msg.ReplyToID = replyToID
	return &msg, nil
}