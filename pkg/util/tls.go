package util

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
)

func LoadTLSConfig(clientCertPEMFile, clientCertKeyPEMFile, trustedCAFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(clientCertPEMFile, clientCertKeyPEMFile)
	if err != nil {
		return nil, err
	}

	caCertPool := x509.NewCertPool()
	caPEMBytes, err := os.ReadFile(trustedCAFile)
	if err != nil {
		return nil, err
	}
	caCertPool.AppendCertsFromPEM(caPEMBytes)

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caCertPool,
	}, nil
}

func GetPeerCertificateCNAME(r *http.Request) string {
	if r.TLS != nil && r.TLS.PeerCertificates != nil && len(r.TLS.PeerCertificates) > 0 {
		leafCert := r.TLS.PeerCertificates[0]
		return leafCert.Subject.CommonName
	}

	return ""
}
