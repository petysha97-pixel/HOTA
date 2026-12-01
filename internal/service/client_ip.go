package service

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
)

// TrustedProxyNetworks принимает только явно заданные IP или CIDR доверенных прокси.
func TrustedProxyNetworks() ([]*net.IPNet, error) {
	var out []*net.IPNet
	value := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS"))
	if value == "" {
		return out, nil
	}
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if ip := net.ParseIP(entry); ip != nil {
			bits := 128
			if ip.To4() != nil {
				ip = ip.To4()
				bits = 32
			}
			out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, network, err := net.ParseCIDR(entry)
		if err != nil {
			return nil, fmt.Errorf("неверный TRUSTED_PROXY_CIDRS")
		}
		ones, _ := network.Mask.Size()
		if ones == 0 {
			return nil, fmt.Errorf("нельзя доверять всему интернету в TRUSTED_PROXY_CIDRS")
		}
		out = append(out, network)
	}
	return out, nil
}

// ClientIP читает X-Forwarded-For только от доверенного прокси и разбирает цепочку справа налево.
func ClientIP(r *http.Request) string {
	remote := remoteIP(r)
	networks, err := TrustedProxyNetworks()
	if err != nil {
		return remote
	}
	trusted := func(value string) bool {
		ip := net.ParseIP(value)
		if ip == nil {
			return false
		}
		for _, network := range networks {
			if network.Contains(ip) {
				return true
			}
		}
		return false
	}
	if !trusted(remote) {
		return remote
	}
	values := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if len(values) > 16 {
		return remote
	}
	current := remote
	for i := len(values) - 1; i >= 0; i-- {
		if !trusted(current) {
			break
		}
		ip := net.ParseIP(strings.TrimSpace(values[i]))
		if ip == nil {
			return remote
		}
		current = ip.String()
	}
	return current
}
