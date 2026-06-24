package dtls

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"strings"

	"github.com/pion/dtls/v2/pkg/crypto/selfsign"
)

// genCert sinh chứng chỉ tự ký (IMS DC không dùng CA).
func genCert() (tls.Certificate, error) { return selfsign.GenerateSelfSigned() }

// FingerprintSHA256 -> giá trị cho a=fingerprint:sha-256 (SHA-256 trên DER, hex HOA, ':').
func FingerprintSHA256(cert tls.Certificate) string {
	sum := sha256.Sum256(cert.Certificate[0])
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// makeVerifier: kiểm fingerprint đối phương thay cho CA (nối Nhóm 1 <-> Nhóm 2).
func makeVerifier(peerName, expected string) func([][]byte, [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		if len(rawCerts) == 0 {
			return fmt.Errorf("[%s] đối phương không gửi certificate", peerName)
		}
		sum := sha256.Sum256(rawCerts[0])
		got := make([]string, len(sum))
		for i, b := range sum {
			got[i] = fmt.Sprintf("%02X", b)
		}
		if actual := strings.Join(got, ":"); actual != expected {
			return fmt.Errorf("[%s] fingerprint không khớp (SDP=%s… DTLS=%s…)",
				peerName, expected[:8], actual[:8])
		}
		return nil
	}
}