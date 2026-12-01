package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

var ErrSessionNotFound = errors.New("сессия не найдена")

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func newSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (r *SessionRepository) Create(userID int64) (string, time.Time, error) {
	id, err := newSessionID()
	if err != nil {
		return "", time.Time{}, err
	}
	expires := time.Now().Add(24 * time.Hour)
	_, err = r.db.Exec(
		`INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`,
		id, userID, expires.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return "", time.Time{}, err
	}
	return id, expires, nil
}

func (r *SessionRepository) GetUserID(id string) (int64, error) {
	var userID int64
	var expiresStr string
	err := r.db.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE session_id = ?`, id,
	).Scan(&userID, &expiresStr)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrSessionNotFound
	}
	if err != nil {
		return 0, err
	}

	expires, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil {
		return 0, err
	}
	if time.Now().After(expires) {
		r.Delete(id)
		return 0, ErrSessionNotFound
	}
	return userID, nil
}

func (r *SessionRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE session_id = ?`, id)
	return err
}
