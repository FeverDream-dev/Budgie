package trust

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

type NodeIdentity struct {
	ID         string
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

type Certificate struct {
	CertPEM      string
	KeyPEM       string
	CAPrivateKey ed25519.PrivateKey
	CACert       *x509.Certificate
	Cert         *x509.Certificate
}

func GenerateIdentity() (*NodeIdentity, error) {
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	hash := sha256.Sum256(pubKey)
	id := base62Encode(hash[:])
	return &NodeIdentity{
		ID:         id,
		PublicKey:  pubKey,
		PrivateKey: privKey,
	}, nil
}

func LoadOrGenerateIdentity(keysDir string) (*NodeIdentity, error) {
	pubPath := filepath.Join(keysDir, "node.pub")
	privPath := filepath.Join(keysDir, "node.key")

	pubData, err := os.ReadFile(pubPath)
	if err == nil {
		privData, err := os.ReadFile(privPath)
		if err == nil {
			return identityFromPEM(pubData, privData)
		}
	}

	identity, err := GenerateIdentity()
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(keysDir, 0700); err != nil {
		return nil, fmt.Errorf("create keys dir: %w", err)
	}

	pubPEM, privPEM, err := identityToPEM(identity)
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(pubPath, pubPEM, 0644); err != nil {
		return nil, fmt.Errorf("write public key: %w", err)
	}
	if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
		return nil, fmt.Errorf("write private key: %w", err)
	}

	return identity, nil
}

func identityToPEM(id *NodeIdentity) (pubPEM, privPEM []byte, err error) {
	pubBytes, err := x509.MarshalPKIXPublicKey(id.PublicKey)
	if err != nil {
		return nil, nil, err
	}
	pubPEM = pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	privBytes, err := x509.MarshalPKCS8PrivateKey(id.PrivateKey)
	if err != nil {
		return nil, nil, err
	}
	privPEM = pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})

	return pubPEM, privPEM, nil
}

func identityFromPEM(pubPEM, privPEM []byte) (*NodeIdentity, error) {
	pubBlock, _ := pem.Decode(pubPEM)
	if pubBlock == nil {
		return nil, fmt.Errorf("decode public key PEM")
	}
	pub, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	ed25519Pub, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an ed25519 public key")
	}

	privBlock, _ := pem.Decode(privPEM)
	if privBlock == nil {
		return nil, fmt.Errorf("decode private key PEM")
	}
	priv, err := x509.ParsePKCS8PrivateKey(privBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	ed25519Priv, ok := priv.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an ed25519 private key")
	}

	hash := sha256.Sum256(ed25519Pub)
	id := base62Encode(hash[:])
	return &NodeIdentity{
		ID:         id,
		PublicKey:  ed25519Pub,
		PrivateKey: ed25519Priv,
	}, nil
}

func GenerateCA(identity *NodeIdentity) (*Certificate, error) {
	caPriv := identity.PrivateKey
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "budgie-cluster-ca"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, caPriv.Public(), caPriv)
	if err != nil {
		return nil, fmt.Errorf("create CA certificate: %w", err)
	}

	caCert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, fmt.Errorf("parse CA certificate: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM, _, err := identityToPEM(identity)
	if err != nil {
		return nil, err
	}

	return &Certificate{
		CertPEM:      string(certPEM),
		KeyPEM:       string(keyPEM),
		CAPrivateKey: caPriv,
		CACert:       caCert,
		Cert:         caCert,
	}, nil
}

func IssueNodeCertificate(ca *Certificate, identity *NodeIdentity) (*Certificate, error) {
	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: identity.ID,
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, ca.CACert, identity.PublicKey, ca.CAPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("create node certificate: %w", err)
	}

	nodeCert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, fmt.Errorf("parse node certificate: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	_, keyPEM, err := identityToPEM(identity)
	if err != nil {
		return nil, err
	}

	return &Certificate{
		CertPEM: string(certPEM),
		KeyPEM:  string(keyPEM),
		CACert:  ca.CACert,
		Cert:    nodeCert,
	}, nil
}

func LoadCA(keysDir string) (*Certificate, error) {
	caCertPath := filepath.Join(keysDir, "ca.crt")
	caKeyPath := filepath.Join(keysDir, "ca.key")

	certPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return nil, fmt.Errorf("read CA cert: %w", err)
	}

	block, _ := pem.Decode(certPEM)
	if block == nil {
		return nil, fmt.Errorf("decode CA cert PEM")
	}
	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse CA cert: %w", err)
	}

	_ = caKeyPath

	return &Certificate{
		CertPEM: string(certPEM),
		KeyPEM:  string(certPEM),
		CACert:  caCert,
		Cert:    caCert,
	}, nil
}

func (c *Certificate) TLSCertificate() tls.Certificate {
	cert, _ := tls.X509KeyPair([]byte(c.CertPEM), []byte(c.KeyPEM))
	return cert
}

func (c *Certificate) CAPEM() string {
	return c.CertPEM
}

func base62Encode(data []byte) string {
	const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var result []byte
	num := new(big.Int).SetBytes(data)
	base := big.NewInt(int64(len(charset)))
	zero := big.NewInt(0)
	mod := new(big.Int)
	for num.Cmp(zero) > 0 {
		num.DivMod(num, base, mod)
		result = append(result, charset[mod.Int64()])
	}
	if len(result) == 0 {
		return "0"
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}
