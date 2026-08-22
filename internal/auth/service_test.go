package auth

import (
	"context"
	"github.com/11DingKing/LLD_OO/internal/db"
	"path/filepath"
	"testing"
	"time"
)

func TestLoginAuthenticateAndRevoke(t *testing.T) {
	s, err := db.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := New(s, time.Hour)
	session, err := a.Login(context.Background(), "dispatcher", "dispatcher")
	if err != nil {
		t.Fatal(err)
	}
	op, err := a.Authenticate(context.Background(), session.ID)
	if err != nil || op.Role != "dispatcher" {
		t.Fatalf("auth=%+v err=%v", op, err)
	}
	if err := a.Revoke(context.Background(), session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(context.Background(), session.ID); err == nil {
		t.Fatal("revoked session accepted")
	}
}
