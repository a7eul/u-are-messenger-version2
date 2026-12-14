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

func (r *Repository) LinkFile(ctx context.Context, messageID, fileID int) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO message_files (message_id, file_id) VALUES ($1, $2)`,
		messageID, fileID)
	return err
}

func (r *Repository) GetFileIDsByMessage(ctx context.Context, messageID int) ([]int, error) {
	rows, err := r.db.Query(ctx,
		`SELECT file_id FROM message_files WHERE message_id = $1`,
		messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *Repository) GetMessages(ctx context.Context, chatID, limit, offset int) ([]Message, error) {
	rows, err := r.db.Query(ctx,
		`SELECT message_id, chat_id, sender_id, reply_to_id, content, created_at, is_deleted
		 FROM messages
		 WHERE chat_id = $1 AND is_deleted = false
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		chatID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.MessageID, &msg.ChatID, &msg.SenderID, &msg.ReplyToID, &msg.Content, &msg.CreatedAt, &msg.IsDeleted); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

func (r *Repository) GetMessageByID(ctx context.Context, messageID int) (*Message, error) {
	var msg Message
	err := r.db.QueryRow(ctx,
		`SELECT message_id, chat_id, sender_id, reply_to_id, content, created_at, is_deleted
		 FROM messages
		 WHERE message_id = $1`,
		messageID).
		Scan(&msg.MessageID, &msg.ChatID, &msg.SenderID, &msg.ReplyToID, &msg.Content, &msg.CreatedAt, &msg.IsDeleted)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *Repository) DeleteMessage(ctx context.Context, messageID, userID int) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM messages WHERE message_id = $1 AND sender_id = $2`,
		messageID, userID)
	return err
}

func (r *Repository) UpdateMessage(ctx context.Context, messageID, userID int, newContent string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE messages SET content = $1 WHERE message_id = $2 AND sender_id = $3`,
		newContent, messageID, userID)
	return err
}