package user

import (
	"context"
	"time"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateProfile(ctx context.Context, userID int, username, firstName, lastName, birthDate string) error {
	bd, err := parseBirthDate(birthDate)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx,
		`INSERT INTO profiles (user_id, username, first_name, last_name, birth_date)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID, username, firstName, lastName, bd)
	return err
}

func parseBirthDate(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	months := map[string]string{
		"Январь": "01", "Февраль": "02", "Март": "03", "Апрель": "04",
		"Май": "05", "Июнь": "06", "Июль": "07", "Август": "08",
		"Сентябрь": "09", "Октябрь": "10", "Ноябрь": "11", "Декабрь": "12",
	}

	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("неверный формат даты: %s", s)
	}

	monthNum, ok := months[parts[1]]
	if !ok {
		monthNum = parts[1]
	}

	normalized := fmt.Sprintf("%s-%s-%s", parts[0], monthNum, parts[2])
	return time.Parse("2006-01-02", normalized)
}
func (r *Repository) GetProfile(ctx context.Context, userID int) (*Profile, error) {
	var p Profile
	err := r.db.QueryRow(ctx,
		`SELECT user_id, COALESCE(username,''), COALESCE(first_name,''), COALESCE(last_name,''), birth_date,
		        COALESCE(avatar_url,''), COALESCE(about,''), last_seen
		 FROM profiles WHERE user_id=$1`, userID).
		Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName, &p.BirthDate,
			&p.AvatarURL, &p.About, &p.LastSeen)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) SearchUsers(ctx context.Context, query string) ([]Profile, error) {
	rows, err := r.db.Query(ctx,
		`SELECT user_id, COALESCE(username,''), COALESCE(first_name,''), COALESCE(last_name,''), birth_date,
		        COALESCE(avatar_url,''), COALESCE(about,''), last_seen
		 FROM profiles
		 WHERE username ILIKE $1 OR first_name ILIKE $1 OR last_name ILIKE $1
		 LIMIT 10`,
		"%"+query+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []Profile{}
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName, &p.BirthDate,
			&p.AvatarURL, &p.About, &p.LastSeen); err != nil {
			return nil, err
		}
		users = append(users, p)
	}
	return users, nil
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (*Profile, error) {
	var p Profile
	err := r.db.QueryRow(ctx,
		`SELECT user_id, COALESCE(username,''), COALESCE(first_name,''), COALESCE(last_name,''), birth_date,
		        COALESCE(avatar_url,''), COALESCE(about,''), last_seen
		 FROM profiles WHERE username=$1`, username).
		Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName, &p.BirthDate,
			&p.AvatarURL, &p.About, &p.LastSeen)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, userID int, firstName, lastName, about string, birthDate *time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE profiles
		 SET first_name = $1, last_name = $2, about = $3, birth_date = $4
		 WHERE user_id = $5`,
		firstName, lastName, about, birthDate, userID)
	return err
}

func (r *Repository) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE profiles SET avatar_url = $1 WHERE user_id = $2`,
		avatarURL, userID)
	return err
}