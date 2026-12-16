package clickhouse

import (
	"crypto/tls"
	"testing"
)

func TestTLSConfigVerifiesCertificate(t *testing.T) {
	c := tlsConfig()
	if c.InsecureSkipVerify {
		t.Error("TLS must verify the server certificate")
	}
	if c.MinVersion < tls.VersionTLS12 {
		t.Errorf("MinVersion = %#x, want at least TLS 1.2", c.MinVersion)
	}
}
