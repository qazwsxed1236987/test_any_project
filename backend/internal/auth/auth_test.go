package auth

import (
	"strings"
	"testing"
	"time"
)

func TestPasswordHash(t *testing.T) {
	h := Hasher{Iterations: 1000}
	a, err := h.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := h.Hash("correct horse")
	if a == b {
		t.Error("相同密碼的雜湊應因鹽不同而不同")
	}
	if strings.Contains(a, "correct") {
		t.Error("雜湊中不可出現原始密碼")
	}
	if !VerifyPassword(a, "correct horse") || VerifyPassword(a, "correct horsf") || VerifyPassword(a, "") {
		t.Error("驗證結果錯誤")
	}
	for _, bad := range []string{"", "abc", "md5$1$a$b", "pbkdf2-sha256$0$YQ$YQ", "pbkdf2-sha256$1000$!!$YQ", "pbkdf2-sha256$1000$YQ$"} {
		if VerifyPassword(bad, "x") {
			t.Errorf("格式錯誤的雜湊 %q 不可通過", bad)
		}
	}
}

func TestDefaultIterationsRoundTrip(t *testing.T) {
	encoded, err := Hasher{Iterations: DefaultIterations}.Hash("production strength")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "pbkdf2-sha256$600000$") || !VerifyPassword(encoded, "production strength") {
		t.Errorf("預設強度雜湊錯誤: %s", encoded)
	}
}

func TestTokens(t *testing.T) {
	a, b := NewToken(), NewToken()
	if a == b || len(a) < 26 {
		t.Errorf("權杖不夠隨機: %s %s", a, b)
	}
	if HashToken(a) == a || len(HashToken(a)) != 64 {
		t.Error("權杖雜湊錯誤")
	}
	code := NewSetupCode()
	if len(code) != 9 || code[4] != '-' || NormalizeCode(strings.ToLower(code)) != NormalizeCode(code) {
		t.Errorf("設定代碼格式錯誤: %s", code)
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(2, time.Minute)
	now := time.Unix(1000, 0)
	if !l.Take("a", now) || !l.Take("a", now) || l.Take("a", now) {
		t.Error("額度應為 2 次")
	}
	if !l.Take("b", now) {
		t.Error("不同對象分開計算")
	}
	if !l.Take("a", now.Add(time.Minute)) {
		t.Error("時間到應重新計算")
	}
	l.Reset("b")
	if !l.Take("b", now) || !l.Take("b", now) {
		t.Error("Reset 後額度應恢復")
	}
}
