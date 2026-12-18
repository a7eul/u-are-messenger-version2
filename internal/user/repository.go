package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const profileColumns = `user_id, COALESCE(username,''), COALESCE(first_name,''), COALESCE(last_name,''), birth_date, COALESCE(avatar_url,''), COALESCE(about,''), COALESCE(theme,'purple'), last_seen`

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
		`SELECT `+profileColumns+` FROM profiles WHERE user_id=$1`, userID).
		Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName, &p.BirthDate,
			&p.AvatarURL, &p.About, &p.Theme, &p.LastSeen)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) SearchUsers(ctx context.Context, query string, excludeUserID int) ([]Profile, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+profileColumns+`
		 FROM profiles
		 WHERE user_id != $2
		   AND (username ILIKE $1 OR first_name ILIKE $1 OR last_name ILIKE $1)
		 LIMIT 10`,
		"%"+query+"%", excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []Profile{}
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName,
			&p.BirthDate, &p.AvatarURL, &p.About, &p.Theme, &p.LastSeen); err != nil {
			return nil, err
		}
		users = append(users, p)
	}
	return users, nil
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (*Profile, error) {
	var p Profile
	err := r.db.QueryRow(ctx,
		`SELECT `+profileColumns+` FROM profiles WHERE username=$1`, username).
		Scan(&p.UserID, &p.Username, &p.FirstName, &p.LastName, &p.BirthDate,
			&p.AvatarURL, &p.About, &p.Theme, &p.LastSeen)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, userID int,
	firstName, lastName, about, theme *string, birthDate *time.Time) error {

	var set []string
	var args []any
	n := 1

	add := func(col string, val any) {
		args = append(args, val)
		set = append(set, fmt.Sprintf("%s = $%d", col, n))
		n++
	}

	if firstName != nil { add("first_name", *firstName) }
	if lastName  != nil { add("last_name",  *lastName) }
	if about     != nil { add("about",      *about) }
	if theme     != nil { add("theme",      *theme) }
	if birthDate != nil { add("birth_date", *birthDate) }

	if len(set) == 0 {
		return nil
	}

	args = append(args, userID)
	query := fmt.Sprintf("UPDATE profiles SET %s WHERE user_id = $%d",
		strings.Join(set, ", "), n)

	_, err := r.db.Exec(ctx, query, args...)
	return err
}

func (r *Repository) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE profiles SET avatar_url = $1 WHERE user_id = $2`,
		avatarURL, userID)
	return err
}