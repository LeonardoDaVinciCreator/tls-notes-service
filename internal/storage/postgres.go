package storage

import (
	"auth-service/internal/domain"
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/lib/pq"

)

func InitPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		phone TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		is_verified BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL
	);
	
		CREATE TABLE IF NOT EXISTS images (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		content_type TEXT NOT NULL,
		data BYTEA NOT NULL,
		created_at TIMESTAMPTZ NOT NULL
	);

		CREATE TABLE IF NOT EXISTS user_sync (
		user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		git_url TEXT NOT NULL DEFAULT '',
		git_token_enc TEXT NOT NULL DEFAULT '',
		yadisk_token_enc TEXT NOT NULL DEFAULT '',
		yadisk_folder TEXT NOT NULL DEFAULT 'VaultNotes'
	);

	CREATE TABLE IF NOT EXISTS notes (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL
	);
	`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, err
	}
	return db, nil
}

type PostgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepo(db *sql.DB) *PostgresUserRepo {
	return &PostgresUserRepo{db: db}
}

func (r *PostgresUserRepo) Save(ctx context.Context, user *domain.User) error {
	if r.ExistsVerified(ctx, user.Email, user.Phone) {
		return domain.ErrUserAlreadyExists
	}

	_, _ = r.db.ExecContext(ctx, `DELETE FROM users WHERE is_verified = FALSE AND (email = $1 OR phone = $2)`, user.Email, user.Phone)

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, phone, password_hash, is_verified, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		user.ID, user.Email, user.Phone, user.PasswordHash, user.IsVerified, user.CreatedAt,
	)
	return err
}

func (r *PostgresUserRepo) ExistsVerified(ctx context.Context, email, phone string) bool {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE is_verified = TRUE AND (email = $1 OR phone = $2))`,
		email, phone,
	).Scan(&exists)
	return err == nil && exists
}

func (r *PostgresUserRepo) GetByIdentifier(ctx context.Context, identifier string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, phone, password_hash, is_verified, created_at FROM users WHERE email = $1 OR phone = $1`,
		identifier,
	).Scan(&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	return u, err
}

func (r *PostgresUserRepo) GetByEmailAndPhone(ctx context.Context, email, phone string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, phone, password_hash, is_verified, created_at FROM users WHERE email = $1 AND phone = $2`,
		email, phone,
	).Scan(&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	return u, err
}

func (r *PostgresUserRepo) MarkVerified(ctx context.Context, userID string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET is_verified = TRUE WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

type PostgresNoteRepo struct {
	db *sql.DB
}

func NewPostgresNoteRepo(db *sql.DB) *PostgresNoteRepo {
	return &PostgresNoteRepo{db: db}
}

func (r *PostgresNoteRepo) Create(ctx context.Context, note *domain.Note) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notes (id, user_id, title, content, created_at) VALUES ($1, $2, $3, $4, $5)`,
		note.ID, note.UserID, note.Title, note.Content, note.CreatedAt,
	)
	return err
}

func (r *PostgresNoteRepo) GetByUserID(ctx context.Context, userID string) ([]*domain.Note, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, title, content, created_at FROM notes WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []*domain.Note{}
	for rows.Next() {
		n := &domain.Note{}
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

func (r *PostgresNoteRepo) Delete(ctx context.Context, noteID, userID string) error {
	var ownerID string
	err := r.db.QueryRowContext(ctx, `SELECT user_id FROM notes WHERE id = $1`, noteID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNoteNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return domain.ErrNoteForbidden
	}

	_, err = r.db.ExecContext(ctx, `DELETE FROM notes WHERE id = $1 AND user_id = $2`, noteID, userID)
	return err
}
