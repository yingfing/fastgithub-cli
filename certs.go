package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// CertAuthority 自签 CA + 按域名动态签发叶子证书（仿 fastgithub 的 MITM 证书体系）
type CertAuthority struct {
	ca     tls.Certificate
	caCert *x509.Certificate
	caKey  *ecdsa.PrivateKey

	mu    sync.Mutex
	leafs map[string]tls.Certificate
}

func LoadOrGenCA(cfg *Config) (*CertAuthority, error) {
	os.MkdirAll(filepath.Dir(cfg.CAFile), 0755)
	caKey, err := loadOrCreateKey(cfg.CAKeyFile)
	if err != nil {
		return nil, err
	}
	caCert, err := loadOrCreateCert(cfg.CAFile, caKey)
	if err != nil {
		return nil, err
	}
	ca := tls.Certificate{Certificate: [][]byte{caCert.Raw}, PrivateKey: caKey}
	return &CertAuthority{ca: ca, caCert: caCert, caKey: caKey, leafs: map[string]tls.Certificate{}}, nil
}

func loadOrCreateKey(path string) (*ecdsa.PrivateKey, error) {
	if data, err := os.ReadFile(path); err == nil {
		block, _ := pem.Decode(data)
		if block != nil {
			return x509.ParseECPrivateKey(block.Bytes)
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, _ := x509.MarshalECPrivateKey(key)
	os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0600)
	return key, nil
}

func loadOrCreateCert(path string, key *ecdsa.PrivateKey) (*x509.Certificate, error) {
	if data, err := os.ReadFile(path); err == nil {
		block, _ := pem.Decode(data)
		if block != nil {
			return x509.ParseCertificate(block.Bytes)
		}
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "gofastgithub CA", Organization: []string{"gofastgithub"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644)
	return x509.ParseCertificate(der)
}

// LeafFor 返回指定域名的叶子证书（缓存 + 动态签发）
func (a *CertAuthority) LeafFor(host string) (*tls.Certificate, error) {
	a.mu.Lock()
	leaf, ok := a.leafs[host]
	a.mu.Unlock()
	if ok {
		return &leaf, nil
	}

	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: host},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{host},
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, a.caCert, &leafKey.PublicKey, a.caKey)
	if err != nil {
		return nil, err
	}
	leaf = tls.Certificate{Certificate: [][]byte{der, a.caCert.Raw}, PrivateKey: leafKey}
	a.mu.Lock()
	a.leafs[host] = leaf
	a.mu.Unlock()
	return &leaf, nil
}

// TLSConfig 用于 MITM 服务端握手
func (a *CertAuthority) TLSConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			host := TrimPort(hello.ServerName)
			if host == "" {
				return nil, fmt.Errorf("无 SNI")
			}
			return a.LeafFor(host)
		},
	}
}
