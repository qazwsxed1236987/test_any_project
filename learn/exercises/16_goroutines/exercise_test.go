package ex16

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestCookAll(t *testing.T) {
	dishes := []string{"a", "b", "c", "d"}
	// 每個廚師都要等到「所有廚師都開工」才能完成:依序執行的寫法會逾時。
	var started sync.WaitGroup
	started.Add(len(dishes))
	allStarted := make(chan struct{})
	go func() {
		started.Wait()
		close(allStarted)
	}()
	cook := func(d string) string {
		started.Done()
		select {
		case <-allStarted:
			return d + "!"
		case <-time.After(time.Second):
			return "沒有同時執行"
		}
	}
	got := CookAll(dishes, cook)
	if want := []string{"a!", "b!", "c!", "d!"}; !slices.Equal(got, want) {
		t.Errorf("CookAll = %q,預期 %q", got, want)
	}
}
