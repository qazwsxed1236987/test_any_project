// Package tlscert 產生區域網路用的 HTTPS 憑證。
//
// 做法是建立一個「本機憑證中心(CA)」:
//   - ca.crt  安裝到平板一次,平板就信任它簽發的憑證
//   - server.crt  伺服器實際使用,快到期或電腦 IP 改變時自動換新,平板不用重裝
//
// 安裝 CA 代表信任它簽的任何憑證,所以這個 CA 加上「名稱限制」:
// 只能簽發區域網路 IP、localhost 與本機名稱。即使 ca.key 外洩,
// 也無法拿來假冒銀行等外部網站。
package tlscert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	caValidity     = 10 * 365 * 24 * time.Hour
	serverValidity = 397 * 24 * time.Hour // 部分裝置不接受效期太長的伺服器憑證
	renewBefore    = 30 * 24 * time.Hour
	clockSkew      = time.Hour // 平板時間稍慢時也能通過
)

// 名稱限制允許的 IP 範圍:私有網路與本機。
var permittedRanges = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "::1/128", "fc00::/7",
}

var dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Bundle 是伺服器啟動 HTTPS 需要的東西。
type Bundle struct {
	Certificate tls.Certificate
	CAPEM       []byte // CA 憑證(公開資料,可以提供下載)
	CAPath      string
	Fingerprint string // CA 的 SHA-256 指紋,安裝時用來核對
	NewCA       bool   // 這次剛建立 CA,平板需要安裝
}

type keyPair struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// LocalNames 回傳這台電腦應該寫進憑證的名稱與位址。
func LocalNames() (names []string, ips []net.IP) {
	names = []string{"localhost"}
	if host, err := os.Hostname(); err == nil {
		host = strings.ToLower(host)
		if dnsLabel.MatchString(host) { // 中文電腦名稱不能放進憑證
			names = append(names, host, host+".local")
		}
	}
	ips = []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return names, ips
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			ips = append(ips, n.IP)
		}
	}
	return names, ips
}

// Ensure 讀取或建立 dir 裡的憑證,確保涵蓋指定的名稱與位址。
func Ensure(dir string, names []string, ips []net.IP, now time.Time) (Bundle, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Bundle{}, err
	}
	caCertPath, caKeyPath := filepath.Join(dir, "ca.crt"), filepath.Join(dir, "ca.key")
	ca, err := load(caCertPath, caKeyPath)
	newCA := false
	if errors.Is(err, fs.ErrNotExist) {
		// 只有「兩個檔都不存在」才建立新的;只缺一個代表出問題了,
		// 自動重建會讓所有平板失效,交給人決定。
		if exists(caCertPath) || exists(caKeyPath) {
			return Bundle{}, fmt.Errorf("%s 裡的 ca.crt 與 ca.key 不完整;確認沒有備份可用後,刪除整個資料夾再啟動", dir)
		}
		if ca, err = newAuthority(names, now); err == nil {
			err = save(ca, caCertPath, caKeyPath)
			newCA = true
		}
	}
	if err != nil {
		return Bundle{}, fmt.Errorf("本機憑證中心: %w", err)
	}
	if now.After(ca.cert.NotAfter) {
		return Bundle{}, fmt.Errorf("本機 CA 已過期,請刪除 %s 後重新啟動並重新安裝到平板", dir)
	}
	// CA 建立後電腦改名的話,新名稱不在允許範圍內,略過它。
	names = slices.DeleteFunc(slices.Clone(names), func(n string) bool {
		return !slices.Contains(ca.cert.PermittedDNSDomains, n)
	})

	certPath, keyPath := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	server, err := load(certPath, keyPath)
	if err != nil || !usable(server.cert, ca.cert, names, ips, now) {
		if server, err = newServer(ca, names, ips, now); err != nil {
			return Bundle{}, fmt.Errorf("簽發伺服器憑證: %w", err)
		}
		if err := save(server, certPath, keyPath); err != nil {
			return Bundle{}, err
		}
	}

	sum := sha256.Sum256(ca.cert.Raw)
	return Bundle{
		Certificate: tls.Certificate{Certificate: [][]byte{server.cert.Raw}, PrivateKey: server.key},
		CAPEM:       pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.cert.Raw}),
		CAPath:      caCertPath,
		Fingerprint: strings.ReplaceAll(fmt.Sprintf("% X", sum[:]), " ", ":"),
		NewCA:       newCA,
	}, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// usable 檢查現有伺服器憑證能否繼續使用。
func usable(server, ca *x509.Certificate, names []string, ips []net.IP, now time.Time) bool {
	if server.CheckSignatureFrom(ca) != nil || now.Add(renewBefore).After(server.NotAfter) {
		return false
	}
	for _, name := range names {
		if server.VerifyHostname(name) != nil {
			return false
		}
	}
	for _, ip := range ips {
		if !slices.ContainsFunc(server.IPAddresses, ip.Equal) {
			return false
		}
	}
	return true
}

func serialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}

// sign 產生金鑰並用 parent 簽署 template;parent 為 nil 代表自簽。
func sign(template *x509.Certificate, parent *keyPair) (keyPair, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return keyPair{}, err
	}
	if template.SerialNumber, err = serialNumber(); err != nil {
		return keyPair{}, err
	}
	issuer, signer := template, key
	if parent != nil {
		issuer, signer = parent.cert, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, issuer, &key.PublicKey, signer)
	if err != nil {
		return keyPair{}, err
	}
	cert, err := x509.ParseCertificate(der)
	return keyPair{cert: cert, key: key}, err
}

func newAuthority(names []string, now time.Time) (keyPair, error) {
	ranges := make([]*net.IPNet, 0, len(permittedRanges))
	for _, cidr := range permittedRanges {
		_, n, err := net.ParseCIDR(cidr)
		if err != nil {
			return keyPair{}, err
		}
		ranges = append(ranges, n)
	}
	return sign(&x509.Certificate{
		Subject:               pkix.Name{CommonName: "SnackPOS Local CA", Organization: []string{"SnackPOS"}},
		NotBefore:             now.Add(-clockSkew),
		NotAfter:              now.Add(caValidity),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true, // 不能再簽發下層 CA
		KeyUsage:              x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		// 名稱限制
		PermittedDNSDomainsCritical: true,
		PermittedDNSDomains:         names,
		PermittedIPRanges:           ranges,
	}, nil)
}

func newServer(ca keyPair, names []string, ips []net.IP, now time.Time) (keyPair, error) {
	return sign(&x509.Certificate{
		Subject:     pkix.Name{CommonName: "SnackPOS Server"},
		NotBefore:   now.Add(-clockSkew),
		NotAfter:    now.Add(serverValidity),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:    names,
		IPAddresses: ips,
	}, &ca)
}

// save 以 PEM 格式寫入憑證與私鑰。
func save(pair keyPair, certPath, keyPath string) error {
	keyDER, err := x509.MarshalECPrivateKey(pair.key)
	if err != nil {
		return err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.cert.Raw})
	return os.WriteFile(certPath, certPEM, 0o644)
}

func load(certPath, keyPath string) (keyPair, error) {
	loaded, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return keyPair{}, err
	}
	cert, err := x509.ParseCertificate(loaded.Certificate[0])
	if err != nil {
		return keyPair{}, err
	}
	key, ok := loaded.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		return keyPair{}, errors.New("私鑰型別不支援")
	}
	return keyPair{cert: cert, key: key}, nil
}
