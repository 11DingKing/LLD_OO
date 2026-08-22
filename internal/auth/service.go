package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"golang.org/x/crypto/bcrypt"
	"time"
)

var ErrUnauthorized = errors.New("unauthorized")

type Service struct {
	store *db.Store
	ttl   time.Duration
}

func New(store *db.Store, ttl time.Duration) *Service { return &Service{store: store, ttl: ttl} }
func (s *Service) Login(ctx context.Context, username, password string) (model.Session, error) {
	var id int64
	var hash, role string
	var active bool
	if err := s.store.DB.QueryRowContext(ctx, `SELECT id,password_hash,role,active FROM operators WHERE username=?`, username).Scan(&id, &hash, &role, &active); err != nil {
		return model.Session{}, ErrUnauthorized
	}
	if !active || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return model.Session{}, ErrUnauthorized
	}
	var raw [18]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return model.Session{}, fmt.Errorf("session entropy: %w", err)
	}
	token := hex.EncodeToString(raw[:])
	expires := time.Now().Add(s.ttl)
	_, err := s.store.DB.ExecContext(ctx, `INSERT INTO sessions(id,operator_id,expires_at) VALUES(?,?,?)`, token, id, expires.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return model.Session{}, fmt.Errorf("create session: %w", err)
	}
	return model.Session{ID: token, OperatorID: id, Role: model.Role(role), ExpiresAt: expires}, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (model.Operator, error) {
	var op model.Operator
	var expires string
	var revoked, active int
	err := s.store.DB.QueryRowContext(ctx, `SELECT o.id,o.username,o.role,o.active,se.expires_at,se.revoked FROM sessions se JOIN operators o ON o.id=se.operator_id WHERE se.id=?`, token).Scan(&op.ID, &op.Username, &op.Role, &active, &expires, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Operator{}, ErrUnauthorized
	}
	if err != nil {
		return model.Operator{}, fmt.Errorf("authenticate: %w", err)
	}
	deadline, err := time.Parse(time.RFC3339Nano, expires)
	if err != nil || revoked != 0 || active == 0 || time.Now().After(deadline) {
		return model.Operator{}, ErrUnauthorized
	}
	op.Active = true
	return op, nil
}
func (s *Service) Revoke(ctx context.Context, token string) error {
	_, err := s.store.DB.ExecContext(ctx, `UPDATE sessions SET revoked=1 WHERE id=?`, token)
	return err
}
