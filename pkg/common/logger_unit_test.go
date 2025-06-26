package platform

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func TestLoggers(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	sl := &StdLogger{}
	sl.Info("info")
	sl.Error("err")

	dl := NewDefaultLogger()
	dl.Info("info")
	dl.Error("err")
}
