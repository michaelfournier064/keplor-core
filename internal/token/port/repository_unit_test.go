package port

import "testing"

func TestExpiresAtTime(t *testing.T) {
	tok := Token{ExpiresAt: 1000}
	if tok.ExpiresAtTime().UnixMilli() != 1000 {
		t.Fatalf("wrong time")
	}
}
