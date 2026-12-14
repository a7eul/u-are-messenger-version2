package chat

import (
	"context"
	"fmt"
	"strings"
	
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
		`SELECT c.chat_id, c.type, COALESCE(c.title,''), COALESCE(c.avatar_url,'')
		 FROM chats c JOIN chat_members m ON c.chat_id = m.chat_id
		 WHERE m.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := []Chat{}
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.ChatID, &c.Type, &c.Title, &c.AvatarURL); err != nil {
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

func (r *Repository) CreateGroup(ctx context.Context, creatorID int, title string, memberIDs []int) (int, error) {
	var chatID int
	err := r.db.QueryRow(ctx,
		`INSERT INTO chats (type, title, created_by) VALUES ('group', $1, $2) RETURNING chat_id`,
		title, creatorID).Scan(&chatID)
	if err != nil {
		return 0, err
	}

	if len(memberIDs) > 0 {
		sb := strings.Builder{}
		sb.WriteString("INSERT INTO chat_members (chat_id, user_id) VALUES ")
		args := []interface{}{}
		for i, uid := range memberIDs {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(fmt.Sprintf("($%d, $%d)", i*2+1, i*2+2))
			args = append(args, chatID, uid)
		}
		_, err = r.db.Exec(ctx, sb.String(), args...)
		if err != nil {
			return 0, err
		}
	}

	return chatID, nil
}

func (r *Repository) UpdateAvatar(ctx context.Context, chatID int, avatarURL string) error {
	_, err := r.db.Exec(ctx, `UPDATE chats SET avatar_url = $1 WHERE chat_id = $2`, avatarURL, chatID)
	return err
}

func (r *Repository) UpdateGroup(ctx context.Context, chatID int, title string, avatarURL string) error {
	if title != "" && avatarURL != "" {
		_, err := r.db.Exec(ctx, `UPDATE chats SET title = $1, avatar_url = $2 WHERE chat_id = $3 AND type = 'group'`, title, avatarURL, chatID)
		return err
	}
	if title != "" {
		_, err := r.db.Exec(ctx, `UPDATE chats SET title = $1 WHERE chat_id = $2 AND type = 'group'`, title, chatID)
		return err
	}
	if avatarURL != "" {
		_, err := r.db.Exec(ctx, `UPDATE chats SET avatar_url = $1 WHERE chat_id = $2 AND type = 'group'`, avatarURL, chatID)
		return err
	}
	return nil
}

func (r *Repository) AddMember(ctx context.Context, chatID, userID int) error {
	_, err := r.db.Exec(ctx, `INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, chatID, userID)
	return err
}

func (r *Repository) RemoveMember(ctx context.Context, chatID, userID int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM chat_members WHERE chat_id = $1 AND user_id = $2`, chatID, userID)
	return err
}

func (r *Repository) IsMember(ctx context.Context, chatID, userID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM chat_members WHERE chat_id = $1 AND user_id = $2)`, chatID, userID).Scan(&exists)
	return exists, err
}

func (r *Repository) GetCreator(ctx context.Context, chatID int) (int, error) {
	var creatorID int
	err := r.db.QueryRow(ctx, `SELECT created_by FROM chats WHERE chat_id = $1`, chatID).Scan(&creatorID)
	return creatorID, err
}

func (r *Repository) DeleteChat(ctx context.Context, chatID int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM chats WHERE chat_id = $1`, chatID)
	return err
}

func (r *Repository) GetMemberCount(ctx context.Context, chatID int) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM chat_members WHERE chat_id = $1`, chatID).Scan(&count)
	return count, err
}