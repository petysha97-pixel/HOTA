package service

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// ServerConfig оставляет Go на loopback за HTTPS-прокси; публичный production требует TLS.
func ServerConfig() (addr, cert, key string, err error) {
	addr = strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	cert = os.Getenv("TLS_CERT_FILE")
	key = os.Getenv("TLS_KEY_FILE")
	if (cert == "") != (key == "") {
		return "", "", "", fmt.Errorf("задайте оба TLS_CERT_FILE и TLS_KEY_FILE")
	}
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return "", "", "", fmt.Errorf("неверный HTTP_ADDR")
	}
	if _, e = TrustedProxyNetworks(); e != nil {
		return "", "", "", e
	}
	environment := strings.TrimSpace(os.Getenv("APP_ENV"))
	if environment != "" && environment != "development" && environment != "production" {
		return "", "", "", fmt.Errorf("APP_ENV: development или production")
	}
	if environment == "production" && cert == "" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", "", "", fmt.Errorf("production: HTTP без TLS разрешён только на loopback за HTTPS-прокси")
		}
	}
	return addr, cert, key, nil
}
