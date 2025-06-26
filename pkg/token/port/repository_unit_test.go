package port

import (
	"testing"
	"time"
)

func TestNewToken(t *testing.T) {
	tok := NewToken("u", "val", "reset", time.Now().Add(time.Hour))
	if tok.UserID != "u" || tok.Token != "val" || tok.Type != "reset" {
		t.Fatalf("unexpected token: %#v", tok)
	}
	if tok.ID == "" || tok.ExpiresAt == 0 {
		t.Fatalf("missing fields: %#v", tok)
	}
}
