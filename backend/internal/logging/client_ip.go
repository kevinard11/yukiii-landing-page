package logging

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
)

// parseTrustedProxies mengurai trusted proxies untuk pencatatan dan pengiriman log.
func parseTrustedProxies(value string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0)
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			address, addressErr := netip.ParseAddr(item)
			if addressErr != nil {
				return nil, fmt.Errorf("alamat trusted proxy %q tidak valid: %w", item, err)
			}
			bits := 128
			if address.Is4() {
				bits = 32
			}
			prefix = netip.PrefixFrom(address, bits)
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}

// resolveClientIP menentukan client ip untuk pencatatan dan pengiriman log.
func resolveClientIP(remoteAddress string, headers map[string][]string, trusted []netip.Prefix) string {
	remoteIP, ok := parseAddress(remoteAddress)
	if !ok {
		return "unknown"
	}
	if !isTrustedProxy(remoteIP, trusted) {
		return remoteIP.String()
	}

	forwarded := firstHeader(headers, "X-Forwarded-For")
	if forwarded != "" {
		chain := strings.Split(forwarded, ",")
		ips := make([]netip.Addr, 0, len(chain))
		for _, value := range chain {
			address, parsed := parseAddress(strings.TrimSpace(value))
			if !parsed {
				return remoteIP.String()
			}
			ips = append(ips, address)
		}
		client := remoteIP
		for i := len(ips) - 1; i >= 0 && isTrustedProxy(client, trusted); i-- {
			client = ips[i]
		}
		return client.String()
	}

	if realIP, ok := parseAddress(firstHeader(headers, "X-Real-IP")); ok {
		return realIP.String()
	}
	return remoteIP.String()
}

// parseAddress mengurai address untuk pencatatan dan pengiriman log.
func parseAddress(value string) (netip.Addr, bool) {
	value = strings.TrimSpace(value)
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	address, err := netip.ParseAddr(strings.Trim(value, "[]"))
	if err != nil {
		return netip.Addr{}, false
	}
	return address.Unmap(), true
}

// isTrustedProxy memeriksa trusted proxy untuk pencatatan dan pengiriman log.
func isTrustedProxy(address netip.Addr, proxies []netip.Prefix) bool {
	for _, proxy := range proxies {
		if proxy.Contains(address) {
			return true
		}
	}
	return false
}

// firstHeader Mengambil nilai pertama dari header request yang tersedia.
func firstHeader(headers map[string][]string, name string) string {
	for key, values := range headers {
		if strings.EqualFold(key, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}

// safeRequestPath Membersihkan path request sebelum dimasukkan ke pesan log.
func safeRequestPath(path string) string {
	if path == "" {
		return "/"
	}
	parsed, err := url.PathUnescape(path)
	if err == nil {
		path = parsed
	}
	if parts := strings.Split(strings.Trim(path, "/"), "/"); len(parts) == 2 && parts[0] == "sessions" {
		path = "/sessions/{session_id}"
	}
	path = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, path)
	if len(path) > 512 {
		path = path[:512] + "..."
	}
	return path
}
