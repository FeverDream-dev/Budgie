package trust

import (
	"path/filepath"
	"testing"
)

func tempKeysDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

func TestGenerateIdentity(t *testing.T) {
	id, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if id.ID == "" {
		t.Error("ID should not be empty")
	}
	if len(id.PublicKey) == 0 {
		t.Error("PublicKey should not be empty")
	}
	if len(id.PrivateKey) == 0 {
		t.Error("PrivateKey should not be empty")
	}
}

func TestGenerateIdentity_Deterministic(t *testing.T) {
	id1, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id2, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if id1.ID == id2.ID {
		t.Error("two generated identities should have different IDs")
	}
}

func TestLoadOrGenerateIdentity(t *testing.T) {
	dir := tempKeysDir(t)
	keysDir := filepath.Join(dir, "keys")

	id1, err := LoadOrGenerateIdentity(keysDir)
	if err != nil {
		t.Fatal(err)
	}

	id2, err := LoadOrGenerateIdentity(keysDir)
	if err != nil {
		t.Fatal(err)
	}

	if id1.ID != id2.ID {
		t.Error("loaded identity should match generated identity")
	}
}

func TestIdentityPEMRoundTrip(t *testing.T) {
	id, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	pubPEM, privPEM, err := identityToPEM(id)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := identityFromPEM(pubPEM, privPEM)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != id.ID {
		t.Errorf("got ID %q, want %q", loaded.ID, id.ID)
	}
}

func TestGenerateCA(t *testing.T) {
	id, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	ca, err := GenerateCA(id)
	if err != nil {
		t.Fatal(err)
	}
	if ca.CACert == nil {
		t.Error("CA cert should not be nil")
	}
	if !ca.CACert.IsCA {
		t.Error("CA cert should have IsCA=true")
	}
	if ca.CertPEM == "" {
		t.Error("CertPEM should not be empty")
	}
}

func TestIssueNodeCertificate(t *testing.T) {
	caIdentity, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	ca, err := GenerateCA(caIdentity)
	if err != nil {
		t.Fatal(err)
	}

	nodeIdentity, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	nodeCert, err := IssueNodeCertificate(ca, nodeIdentity)
	if err != nil {
		t.Fatal(err)
	}
	if nodeCert.Cert == nil {
		t.Error("node cert should not be nil")
	}
	if nodeCert.Cert.Subject.CommonName != nodeIdentity.ID {
		t.Errorf("cert CN = %q, want %q", nodeCert.Cert.Subject.CommonName, nodeIdentity.ID)
	}
}

func TestBase62Encode(t *testing.T) {
	cases := []struct {
		input []byte
		empty bool
	}{
		{[]byte{0}, false},
		{[]byte{1, 2, 3}, false},
		{[]byte{255, 255, 255}, false},
	}
	for _, c := range cases {
		result := base62Encode(c.input)
		if c.empty && result != "" {
			t.Errorf("expected empty for %v, got %q", c.input, result)
		}
		if !c.empty && result == "" {
			t.Errorf("expected non-empty for %v", c.input)
		}
	}
}

func TestTLSCertificate(t *testing.T) {
	caID, _ := GenerateIdentity()
	ca, _ := GenerateCA(caID)
	nodeID, _ := GenerateIdentity()
	nodeCert, _ := IssueNodeCertificate(ca, nodeID)
	tlsCert := nodeCert.TLSCertificate()
	if len(tlsCert.Certificate) == 0 {
		t.Error("TLS certificate should not be empty")
	}
}
