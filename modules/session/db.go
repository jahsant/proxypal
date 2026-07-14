package session

import (
	"time"
)

type row struct {
	ID        string
	AdminID   string
	ExpiresAt int64
}

func (s *Service) insertRow(id, adminID, ipHash, userAgent string, expiresAt time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (id, admin_id, ip_hash, user_agent, expires_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, adminID, ipHash, userAgent, expiresAt.Unix(), time.Now().Unix(),
	)
	return err
}

func (s *Service) getRow(sessionID string) (*row, error) {
	r := s.db.QueryRow(
		`SELECT id, admin_id, expires_at FROM sessions WHERE id = ?`, sessionID,
	)
	var out row
	err := r.Scan(&out.ID, &out.AdminID, &out.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Service) deleteRow(id string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}