package tlscert

import (
	"bytes"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"crypto/tls"
)

var (
	testNames = []string{"localhost", "shop-pc", "shop-pc.local"}
	testIPs   = []net.IP{net.IPv4(127, 0, 0, 1), net.IPv4(192, 168, 1, 10)}
)

func pool(t *testing.T, caPEM []byte) *x509.CertPool {
	t.Helper()
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(caPEM) {
		t.Fatal("CA PEM 無法讀取")
	}
	return p
}

func verify(t *testing.T, b Bundle, name string, at time.Time) error {
	t.Helper()
	leaf, err := x509.ParseCertificate(b.Certificate.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	_, err = leaf.Verify(x509.VerifyOptions{DNSName: name, Roots: pool(t, b.CAPEM), CurrentTime: at})
	return err
}

func TestEnsureIssuesAndReuses(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	first, err := Ensure(dir, testNames, testIPs, now)
	if err != nil || !first.NewCA {
		t.Fatalf("建立: %v", err)
	}
	for _, name := range []string{"localhost", "shop-pc.local", "192.168.1.10", "127.0.0.1"} {
		if err := verify(t, first, name, now); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if verify(t, first, "192.168.1.99", now) == nil {
		t.Error("沒列入的位址不應通過")
	}

	second, err := Ensure(dir, testNames, testIPs, now.Add(time.Hour))
	if err != nil || second.NewCA || !bytes.Equal(first.Certificate.Certificate[0], second.Certificate.Certificate[0]) {
		t.Errorf("應沿用原憑證: %v", err)
	}

	// 電腦 IP 改變:換伺服器憑證,CA 不變(平板不用重裝)
	moved, err := Ensure(dir, testNames, []net.IP{net.IPv4(10, 0, 0, 5)}, now)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(moved.CAPEM, first.CAPEM) || bytes.Equal(moved.Certificate.Certificate[0], first.Certificate.Certificate[0]) {
		t.Error("應只更換伺服器憑證")
	}
	if err := verify(t, moved, "10.0.0.5", now); err != nil {
		t.Error(err)
	}

	// 快到期自動換新
	later := now.Add(serverValidity - renewBefore + time.Hour)
	renewed, err := Ensure(dir, testNames, []net.IP{net.IPv4(10, 0, 0, 5)}, later)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(renewed.Certificate.Certificate[0], moved.Certificate.Certificate[0]) {
		t.Error("快到期應換新")
	}
	if err := verify(t, renewed, "localhost", later.Add(60*24*time.Hour)); err != nil {
		t.Error(err)
	}
}

// 最重要的安全性質:這個 CA 簽出的外部網站憑證不會被接受。
func TestNameConstraints(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	bundle, err := Ensure(dir, testNames, testIPs, now)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := load(filepath.Join(dir, "ca.crt"), filepath.Join(dir, "ca.key"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		names []string
		ips   []net.IP
		host  string
	}{
		{"外部網域", []string{"bank.example.com"}, nil, "bank.example.com"},
		{"公開 IP", nil, []net.IP{net.IPv4(8, 8, 8, 8)}, "8.8.8.8"},
	}
	for _, c := range cases {
		evil, err := newServer(ca, c.names, c.ips, now)
		if err != nil {
			t.Fatal(err)
		}
		_, err = evil.cert.Verify(x509.VerifyOptions{DNSName: c.host, Roots: pool(t, bundle.CAPEM), CurrentTime: now})
		if err == nil {
			t.Errorf("%s 的憑證不應通過驗證", c.name)
		}
	}
}

func TestIncompleteAuthorityIsNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	first, err := Ensure(dir, testNames, testIPs, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "ca.key")); err != nil {
		t.Fatal(err)
	}
	if _, err := Ensure(dir, testNames, testIPs, time.Now()); err == nil {
		t.Error("CA 不完整時應回傳錯誤")
	}
	if _, err := os.Stat(first.CAPath); err != nil {
		t.Error("ca.crt 不應被刪除")
	}
}

// 實際做一次 TLS 連線。
func TestHandshake(t *testing.T) {
	names, ips := LocalNames()
	bundle, err := Ensure(t.TempDir(), names, ips, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{bundle.Certificate}}
	server.StartTLS()
	defer server.Close()

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool(t, bundle.CAPEM)}}}
	defer client.CloseIdleConnections()
	res, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	untrusting := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool()}}}
	if _, err := untrusting.Get(server.URL); err == nil {
		t.Error("沒安裝 CA 的用戶端應拒絕連線")
	}
}
