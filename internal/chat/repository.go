package chat

import (
	"context"

	
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreatePrivateChat(ctx context.Context, userID, otherID int) (int, error) {
	var chatID int
	err := r.db.QueryRow(ctx,
		`INSERT INTO chats (type, created_by) VALUES ('private', $1) RETURNING chat_id`,
		userID).Scan(&chatID)
	if err != nil {
		return 0, err
	}
	_, err = r.db.Exec(ctx,
		`INSERT INTO chat_members (chat_id, user_id) VALUES ($1,$2),($1,$3)`,
		chatID, userID, otherID)
	if err != nil {
		return 0, err
	}
	return chatID, nil
}

func (r *Repository) ListUserChats(ctx context.Context, userID int) ([]Chat, error) {
	rows, err := r.db.Query(ctx,
		`SELECT c.chat_id, c.type, COALESCE(c.title,'')
		 FROM chats c JOIN chat_members m ON c.chat_id = m.chat_id
		 WHERE m.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := []Chat{}
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.ChatID, &c.Type, &c.Title); err != nil {
			return nil, err
		}
		chats = append(chats, c)
	}
	return chats, nil
}

func (r *Repository) GetMembers(ctx context.Context, chatID int) ([]int, error) {
	rows, err := r.db.Query(ctx, `SELECT user_id FROM chat_members WHERE chat_id=$1`, chatID)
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
	return ids, nil
}

func (r *Repository) FindPrivateChat(ctx context.Context, userA, userB int) (int, bool, error) {
	var chatID int
	err := r.db.QueryRow(ctx,
		`SELECT c.chat_id
		 FROM chats c
		 JOIN chat_members m1 ON m1.chat_id = c.chat_id AND m1.user_id = $1
		 JOIN chat_members m2 ON m2.chat_id = c.chat_id AND m2.user_id = $2
		 WHERE c.type = 'private'
		 LIMIT 1`, userA, userB).Scan(&chatID)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return chatID, true, nil
}

func (r *Repository) GetMemberIDs(ctx context.Context, chatID int) ([]int, error) {
	return r.GetMembers(ctx, chatID) 
}