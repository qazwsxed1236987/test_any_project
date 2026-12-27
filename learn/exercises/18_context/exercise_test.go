package ex18

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWaitDish(t *testing.T) {
	ready := make(chan string, 1)
	ready <- "牛肉麵"
	if got, err := WaitDish(context.Background(), ready); got != "牛肉麵" || err != nil {
		t.Errorf("WaitDish = %q, %v", got, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := WaitDish(ctx, make(chan string)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("逾時應回傳 DeadlineExceeded,得到 %v", err)
	}
}
