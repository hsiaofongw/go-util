package util

import (
	"crypto/tls"
	"crypto/x509"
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
