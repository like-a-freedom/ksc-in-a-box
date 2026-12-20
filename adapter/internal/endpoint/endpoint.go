// Package endpoint validates destinations without resolving DNS or opening sockets.
package endpoint

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// Origin accepts only HTTPS, an explicit port and an optional trailing slash.
func Origin(value string) (string, error) {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery ||
		u.EscapedPath() != "" && u.EscapedPath() != "/" || strings.Contains(value, "#") {
		return "", errors.New("invalid HTTPS origin")
	}
	if _, _, err := SplitAddress(u.Host); err != nil {
		return "", err
	}
	return "https://" + u.Host, nil
}

// SplitAddress accepts host:port pairs safe to use as both a TCP and URL authority.
func SplitAddress(address string) (string, string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || net.JoinHostPort(host, port) != address {
		return "", "", errors.New("expected host and explicit port")
	}
	if ip, err := netip.ParseAddr(host); err != nil || ip.Zone() != "" {
		for _, r := range host {
			if r != '.' && r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "", "", errors.New("invalid host")
			}
		}
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return "", "", errors.New("port must be between 1 and 65535")
	}
	return host, port, nil
}
