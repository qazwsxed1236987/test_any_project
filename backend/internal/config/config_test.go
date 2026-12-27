package config

import (
	"io"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	noEnv := func(string) string { return "" }
	tests := []struct {
		name string
		args []string
		ok   bool
	}{
		{"預設", nil, true},
		{"本機 HTTP", []string{"-addr", "localhost:9000"}, true},
		{"區網 HTTP 被拒絕", []string{"-addr", ":8080"}, false},
		{"指定區網 IP 的 HTTP 被拒絕", []string{"-addr", "192.168.1.5:8080"}, false},
		{"0.0.0.0 被拒絕", []string{"-addr", "0.0.0.0:8080"}, false},
		{"區網 HTTPS", []string{"-addr", ":8080", "-tls"}, true},
		{"明確允許", []string{"-addr", ":8080", "-insecure-http"}, true},
		{"停用備份", []string{"-backup-interval", "0"}, true},
		{"間隔太短", []string{"-backup-interval", "5s"}, false},
		{"多餘參數", []string{"extra"}, false},
	}
	for _, tt := range tests {
		_, err := Load(tt.args, noEnv, io.Discard)
		if (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestDefaultPaths(t *testing.T) {
	cfg, err := Load([]string{"-db", "project/data/demo.db"}, func(string) string { return "" }, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SecretsDir != filepath.Join("project", "data", "secrets") || cfg.BackupDir != filepath.Join("project", "backups") {
		t.Errorf("secrets=%s backups=%s", cfg.SecretsDir, cfg.BackupDir)
	}
	if got := BackupPrefix(cfg.DBPath); got != "demo" {
		t.Errorf("prefix = %s", got)
	}
}
