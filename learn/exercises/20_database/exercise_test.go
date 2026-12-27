package ex20

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRecordAndTop(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE sales (name TEXT NOT NULL CHECK (name <> ''), qty INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}

	if err := Record(ctx, db, []Sale{{"rice", 2}, {"tea", 5}, {"soup", 1}, {"rice", 4}}); err != nil {
		t.Fatal(err)
	}
	// 第二筆違反限制,第一筆也不可以留下
	if err := Record(ctx, db, []Sale{{"soup", 100}, {"", 1}}); err == nil {
		t.Error("空品名應回傳錯誤")
	}

	got, err := Top(ctx, db, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Sale{{"rice", 6}, {"tea", 5}}; !slices.Equal(got, want) {
		t.Errorf("Top = %v,預期 %v", got, want)
	}
}
